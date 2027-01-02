# ADR-20261225 — Entrega segura de prompts iniciais no terminal

- **Estado:** aceito para a implementação local; release ainda não homologada.
- **Contexto:** o prompt inicial podia reaparecer após reload, ficar sem confirmação e ser reenviado por outra aba. Uma falha ao limpar uma linha interceptada também podia liberar o controle sem preservar o bloqueio do PTY.

## Decisão

- Cada prompt inicial usa seu `initialPromptId` como ID do frame `input`.
- O navegador grava apenas o estado (`pending`, `acknowledged` ou `discarded`) por agente e ID em `localStorage`. O texto do prompt não é duplicado no recibo.
- A superfície só remove o prompt após `input_ack`. Uma rejeição ou perda de confirmação preserva o texto para revisão e não o reenvia automaticamente. A pessoa pode reinseri-lo no terminal ou descartá-lo explicitamente.
- O broker conserva bloqueios de linhas Mission por agente, runtime e motivo. Uma falha de limpeza mantém Ctrl+U/Ctrl+C como caminhos de recuperação; a troca de runtime elimina o bloqueio antigo.
- Trocas de runtime são serializadas por agente, para que uma conexão lenta não segure notificações de outros agentes.

## Alternativas consideradas

- Remover o texto assim que `WebSocket.send` retorna: rejeitado porque o retorno não confirma a gravação no PTY.
- Reenviar automaticamente após reload ou timeout: rejeitado porque a primeira gravação pode ter ocorrido sem ACK, duplicando a instrução.
- Persistir o texto da solicitação no recibo: rejeitado porque o layout já mantém o conteúdo enquanto aguarda ACK e o recibo não precisa copiá-lo.
- Manter um mutex global para todos os agentes: rejeitado porque um observador lento atrasaria trocas independentes.

## Consequências e limites

- A proteção de replay automático usa o ID durável no servidor e se aplica entre navegadores e reinicializações quando o recibo do Nexus está disponível. Em estado ambíguo, o produto mostra recuperação e exige ação explícita. Um reenvio manual é uma nova decisão, com novo ID.
- `localStorage` indisponível reduz a persistência local do estado de recuperação; não remove a proteção do servidor para IDs já reservados.
- O bloqueio de linha só se libera após Ctrl+U, Ctrl+C ou troca de runtime. A sequência de limpeza específica de cada provider precisa permanecer coberta pelos contratos do provider.
- A retenção de WorkPlan criado antes de uma admissão cancelada permanece **DEFERRED** até que auditoria de histórico/retention prove que exclusão é segura. Não se remove dado potencialmente auditável por suposição.

## Correções da revisão independente (2026-12-25)

- Se a pessoa reinserir um prompt recuperável e começar a usá-lo no terminal, o recibo inicial passa a `discarded` e o layout local remove o pedido de inicialização. Isso impede que a mesma solicitação volte após reload. O texto já inserido continua no PTY e é enviado pela interação manual, sem o ID de entrega automática.
- Uma queda da conexão enquanto o recibo está `pending` mostra a recuperação na página atual. Se a conexão permanecer aberta sem confirmação, um timeout de 10 segundos mostra a mesma recuperação. Nenhum desses caminhos repete o envio.
- O servidor agora reserva IDs de entrada no SQLite por `(agent_id, input_id)` antes de escrever no PTY. Guarda somente SHA-256 do payload, estado e timestamps; não guarda o texto. Uma repetição já confirmada recebe `input_ack` sem nova escrita. Uma tentativa pendente não recebe resultado: o cliente apresenta `unconfirmed` após timeout e exige revisão manual. Só um payload diferente sob um ID existente recebe `input_rejected`, pois esse payload não foi escrito.
- O registro é durável entre navegadores e reinicializações do Nexus. Uma falha ao atualizar o estado depois de uma escrita mantém a reserva `pending`, bloqueando replay automático; o ACK só é enviado após a atualização durável.
- IDs de entrada do celular têm um namespace aleatório criptográfico por instância da conexão, além do contador local. Isso impede reutilizar o primeiro ID (`in-1`) após reload/remount e obter confirmação falsa de uma entrada anterior.
- Falha de persistência do ACK depois da escrita no PTY não envia `input_rejected`: isso seria uma afirmação falsa de que nada foi enviado. O servidor registra o problema e deixa o cliente terminar como `unconfirmed`; o conteúdo fica para decisão explícita.
- O digest SHA-256 é dado sensível, embora não seja o texto original. Com cópia do banco, prompts curtos/previsíveis podem ser testados por dicionário offline. Remover esse risco exigiria um segredo estável fora do mesmo banco para HMAC; a instalação atual não possui contrato de chave adequado, então a limitação foi documentada em vez de adicionar um segredo improvisado.
- Nenhum anúncio novo foi adicionado ao catálogo: isso corrige a confiabilidade interna do envio inicial e reutiliza a superfície de recuperação já existente, sem criar uma nova funcionalidade ou jornada.

## Evidência

- Unitários: `PhoneTerminalScreen.test.tsx`, `agentTerminalModel.test.ts`, `WorkspaceLayoutService.test.ts`, `terminalKeys.test.ts`, `internal/nexus/store/terminal_input_receipts_test.go` e `internal/control/web/handler_terminal_input_test.go`.
- Go com race: guard persistente, falha de limpeza e transferência de lease, ordem do runtime change e isolamento do lock por agente.
- E2E: terminal desktop valida `input_ack`, layout remoto desatualizado após reload, rejeição seguida de reinserção, queda antes do ACK, timeout sem ACK e nenhum reenvio durante runtime rebind. PWA valida a presença do chunk diretamente em CacheStorage, sem aceitar uma resposta vinda apenas do cache HTTP.

## Correção posterior — confirmação do lease pelo SessionHost

- A revisão de código descobriu que o servidor tratava uma escrita local no socket como prova de que o host aceitou `lease_acquire`. Uma resposta real `lease_stale` era filtrada pelo leitor do terminal; o navegador podia receber `CONTROL` embora o host recusasse a aquisição.
- O servidor agora associa cada comando ao `CorrelationID` da resposta IPC e aguarda o resultado no leitor único do attached stream. Rejeição explícita não é repetida; ausência de resposta recebe tentativas idempotentes limitadas. O papel `CONTROL` só é enviado após resposta `OK`; falha deixa a conexão em `VIEW_ONLY`.
- O hook de promoção é instalado antes de a conexão poder virar writer, mas aguarda o pump de leitura ficar pronto antes de pedir o lease. Assim, a correção não abre uma janela em que promoção local precede o lease do host.
- Cobertura: `TestAttachedTerminalControlWaitsForHostLeaseResponse`, `TestAttachedTerminalControlRejectsHostLeaseRejection`, `TestAttachedTerminalControlDoesNotTreatWriteAsHostAcknowledgement` e `TestTerminalHubDoesNotGrantControlWhenHostRejectsLease`. Os testes focados passaram após essa alteração; a suíte completa do pacote `control/web` ainda será repetida no snapshot final.

## Revisão pós-correção do Nexus Claude — ciclo de vida e backpressure

- A admissão de Mission continua após uma desconexão WebSocket comum, pois o prompt já pode ter sido limpo. A operação mantém o prazo máximo de admissão; cancelamento explícito e revogação de sessão continuam cancelando o contexto. O bloqueio do broker é liberado quando a admissão termina.
- Um `input_ack` confirmado depois de `CANCELLED` grava o recibo do envio inicial, mas não fecha nem apaga o prompt recuperável na interface desktop. A pessoa ainda precisa escolher reinserção ou descarte.
- O leitor do attached stream agora encaminha saída terminal para uma fila limitada de 128 frames e um writer separado. Respostas RPC continuam sendo despachadas enquanto a WebSocket está lenta. Se a fila enche, o stream fecha e a reconexão pode recuperar a saída do histórico limitado do host; no EOF normal, a fila é drenada antes do fechamento.
- A marca de observer do host permanece após `lease_acquire` e `lease_release`. Uma conexão que começou como somente leitura não pode adquirir implicitamente o writer depois de liberar uma promoção explícita.
- O parser do host se ressincroniza quando texto digitado começa com o prefixo de RPC e um request válido vem em seguida; o texto literal anterior continua sendo encaminhado ao PTY.
- Falha de dial ao runtime agora retorna `ErrPromptNotSent`, liberando com segurança a reserva de request id. Erros depois de conectar continuam classificados como ambíguos por `ErrPromptSubmit`.
- `input_ack` significa que Nexus aceitou ou consumiu de forma definitiva o frame no pipeline. Não afirma processamento pelo provider/PTy. O recibo durável continua sem expiração automática: apagar IDs antigos pode permitir replay de um request id; retenção requer contrato de prazo e evidência de crescimento do armazenamento.
- Parecer completo pós-correção, prompt e saída literal: `.omx/artifacts/claude-terminal-postfix-review-20261225T173304Z.md`.
- A validação final desta rodada está em `DEV/VERIFY.md` e `DEV/validation/FINAL_REVIEW_2026-12-25.md`.

## Correções da revisão final adversarial do Nexus Claude (2026-12-25)

- `CmdInput` genérico agora responde `LEASE_NOT_HELD` quando outra conexão possui o writer e propaga falha da escrita em todos os pedidos aceitos. Respostas de atenção usam `CmdRespondToAttention`, validado e iniciado pelo serviço de atenção do Nexus; a operação chega ao PTY sem tomar o lease interativo e também informa falha de escrita. Isso evita consumir a revisão de atenção como “enviada” quando nada chegou ao processo.
- O broker mantém geração, estado mais recente e uma operação de cancelamento da admissão. Uma conexão autorizada que reconecta recebe o estado atual; pode solicitar cancelamento explícito sem assumir o lease. O desfecho e o ACK de entrada são publicados às conexões presentes, preservando o prompt quando o cancelamento é confirmado.
- No parser do host, Ctrl+C e Ctrl+U descarregam imediatamente texto que parecia um prefixo RPC; esses bytes crus não fazem parte de JSON válido. O Enter continua usando a regra de entrada literal.
- O Lead interativo para de processar os segmentos restantes do mesmo frame após a primeira falha de encaminhamento, incluindo limpeza de linha antes de delegação. Isso mantém o contrato de não enviar um Enter posterior depois de um segmento rejeitado.
- Evidência estática, prompt e saída integral da revisão estão em `.omx/artifacts/claude-terminal-final-review-20261225T185452Z.md`. Claude não executou testes; validação automatizada é registrada separadamente em `DEV/VERIFY.md`.

## Correções da revisão Nexus Claude — transporte, lease e resultado de input

- `input_ack` agora significa que o SessionHost aceitou os bytes no pipeline de input. Não confirma que o provider PTY os processou nem que um agente executou a instrução; o scrubber pode reter uma sequência parcial.
- Cancelamento de Mission não confirmado e qualquer rejeição após uma parte do input já entregue deixam o resultado sem desfecho. Uma rejeição sem bytes aceitos apaga somente a reserva pendente do recibo para permitir nova tentativa com o mesmo ID; estados ambíguos e confirmados continuam bloqueando replay.
- A limpeza de linha de Mission e o fallback ao Lead usam `CmdInput` correlacionado com `RequireLease`; prompt e Enter vão no mesmo request. Ações de input param no primeiro segmento rejeitado, sem enviar um Enter posterior.
- Escritas brutas têm deadline de dois segundos e `stop()` fecha o cliente IPC para interromper uma escrita presa. O parser Web libera falso JSON de resposta quando ele diverge do envelope depois de um intervalo ocioso.
- O broker serializa verificação e escrita de status de lease pelo mutex da WebSocket. Releases sem epoch confirmado são omitidos. O host mantém o modo observer por conexão, bloqueia lease implícito de observer e descarta requests Nexus malformados em vez de tratá-los como bytes de PTY.
- A `{` literal já era liberada pelo timeout de 100 ms do parser do host e pelo teste `TestAttachedStreamFlushesLiteralBraceAfterShortIdle`; Claude não viu essa cobertura, então a correção existente foi mantida.
- O parecer completo e o prompt estão em `.omx/artifacts/claude-terminal-lease-audit-20261225T1306.md`. Claude fez leitura estática apenas; a validação automatizada é registrada separadamente em `DEV/VERIFY.md`.
