# Changelog

## 1.1.0 — 2027-01-02

Reúne o que mudou desde a `1.0.1`. Publicada só para Linux amd64. Por decisão
do owner, sai sem certificação com provedores reais de IA e com itens do NEX e
do contrato Agent Workspace sem prova
([o que ficou sem prova](docs/release-approvals/WAIVERS-V1.1.0-20270102.md)).

### Novidades

- **Trazer do Herdr e do Orca:** em Projetos, uma janela mostra as pastas e as
  conversas de Claude e Codex dessas ferramentas e continua as que você marcar
  em terminais do Nexus. Nada muda na outra ferramenta, e uma conversa aberta
  em outro lugar não é trazida. Só no próprio computador; conversas, só no Linux.

- **Arquivo citado no terminal:** no computador, clicar no nome de um arquivo
  alterado na saída abre a Revisão dele, na pasta daquele terminal.

- **Conta Codex Pro volta a ser escolhida:** a ordem das contas contava cada
  sessão aberta igual em qualquer plano, e uma conta Pro com algumas sessões
  paradas nunca era usada. Agora as sessões pesam conforme o plano (Pro aceita
  5 ou 20 vezes mais). Conta livre continua entrando primeiro.

- **Primeiro uso:** guia em três passos, instalação do Claude ou do Codex pelo
  instalador oficial e menu mais curto. "Abrir IA no terminal" virou a ação
  principal do projeto.
- **Chat do projeto:** conversas salvas com escolha de conta e modelo, resposta
  ao vivo, cancelamento, custo por resposta e envio de imagens, documentos,
  código e áudio.
- **Celular:** telas refeitas, terminal com teclas de atalho, aviso quando um
  agente pergunta algo e lista dos agentes de todos os projetos.
- **Contas e cotas:** histórico de uso, previsão da cota, ordem de entrada das
  contas e troca de conta antes do limite, quando você autoriza.
- **Manager:** painel separado para gerir contas, custos e renovações da equipe.
- **Git:** preparar arquivos e fazer commit pelo app, com comparação lado a lado.
- **Revisão:** janela ao lado do terminal (e tela própria no celular) com as
  mudanças, os testes que o Flow executou e as provas. Começa só para leitura e
  sugere enviar o ajuste ao agente que rodou por último naquela pasta.
- **Segunda opinião:** na Revisão, outro agente lê as mudanças e responde, sem
  alterar nada. A conversa fica no Chat. Existe também no celular.
- **Desafio paralelo:** a mesma especificação vai para um agente por conta, cada
  um na sua cópia do projeto, com os resultados lado a lado. Vem desligado; o
  interruptor "Parallel Challenge" liga.
- **Compartilhar para acompanhar:** link só de leitura, com prazo, que mostra o
  estado dos agentes e o custo registrado, sem contas, caminhos nem terminal.
- **Saúde da sessão:** o painel do agente diz o que dá para verificar (processo,
  terminal, registro) e deixa "desconhecido" o que não dá.
- **Maestro:** instalação e atualização pela própria tela de Configurações.
- **Ditado neste computador (Linux, `.deb` e `.rpm`):** baixando o modelo em
  Configurações > Voz, o áudio é transcrito no próprio computador e não vai a
  nenhum serviço. São 488 MB de download e cerca de 750 MB de memória durante o
  uso; precisa de processador com AVX2.
- **Nex:** virou um companheiro no Desktop. Tem corpo novo em 3D, expressões e
  gestos; reage aos agentes, conversa e passeia de vez em quando. O aviso abre a
  sessão que espera resposta e não tira o foco do que você digita. Conversa,
  passeio e horário de silêncio têm ajuste. O widget antigo da página foi
  removido. No Windows e no macOS, o visual ainda não foi verificado.
- **Acesso remoto:** o computador fica acordado enquanto o acesso está ligado.
- **Instalação:** instalador do Windows em três idiomas, pacote RPM e instalação
  por `curl` no Linux.
- **Maestro no chat (experimental):** preparo opcional da mensagem. Só aparece
  com `NEXUS_EXPERIMENTAL_HARNESSES=1`.

### Correções

- **Missão autônoma:** parava pedindo a pessoa quando o passo de arquitetura já
  deixava o trabalho pronto e o de implementação não tinha o que mudar.

- **Inglês e espanhol:** o navegador do Nexus, o terminal do projeto, a barra de
  estado e alguns campos ainda mostravam texto fixo em português ou inglês; o
  aviso de agente sem mensagem também aparecia em inglês.

- **Terminal do agente em janela pequena:** a barra usa mais linhas em vez de
  esconder ações, como **Assumir controle**, à direita.

- **OpenCode 2 no terminal:** cada terminal usa um servidor próprio. Antes, com
  outro OpenCode já aberto no computador, o agente quebrava ao iniciar ou podia
  responder com o ambiente de outra conta.

- **Celular quando o endereço muda:** a tela de projetos que não carregam
  também oferece **Reabrir pelo Connect**.
- **Aparelho só leitura:** a tela de projetos explica a permissão em vez de
  mostrar formulários que o computador recusaria.

- **Estado dos agentes:** trabalhando, concluído, erro e parado só aparecem
  quando o próprio CLI relata. Sem relatório, a sessão aparece como "Ativo", e
  não há aviso de tarefa concluída. Nas versões testadas, Codex e Claude no
  terminal não relatam e aparecem como "Ativo".
- **Terminal:** reconectar não perde nem repete saída; um aparelho lento recebe a
  tela de novo em vez de ficar com buracos; abrir um terminal em outro aparelho
  não toma o teclado de quem está digitando ("Assumir controle" continua lá).
- **Terminal:** Ctrl+K, Ctrl+B, Ctrl+_ e F3 com modificador chegam à CLI, e
  Shift+Enter abre linha nova. Dentro do terminal, a busca de comandos é
  Ctrl+Shift+P e a barra de projetos é Ctrl+Shift+B.
- **Terminal:** depois de uma queda de rede ou de o computador dormir, o terminal
  volta sozinho e só diz que o processo parou quando o Nexus confirma.
- **Terminal:** a busca no histórico marca o que encontra (antes não fazia nada) e
  existe também no terminal do agente; colar que falha agora avisa.
- **Celular:** comandos salvos e recentes nos comandos rápidos, e "Enviar só o
  Enter" quando o texto chegou mas o Enter não foi confirmado.
- **Terminal:** acentos, emojis e ideogramas não se corrompem mais na tela ao
  digitar ou colar (o programa recebia meio caractere por vez) (#196).
- **Terminal:** recarregar a página ou perder a rede não passa mais o controle
  para o aparelho que só estava assistindo.
- **Terminal:** na volta da conexão, o foco fica onde você está, a última saída
  permanece na tela e, quando a tentativa demora, há "Tentar agora" e
  "Iniciar / Recuperar Agente". F3 com Shift, Alt ou Ctrl chega ao programa.
- **Celular:** "Enviar só o Enter" manda um Enter, uma única vez, e sair da
  conta apaga os comandos guardados.
- **Celular:** "Organizar teclas" coloca na frente as teclas que você usa.
- **Pedidos e respostas:** o texto enviado pelo Nexus agora é confirmado no
  agente. O Enter vai separado do texto (o Codex o tratava como parte de uma
  colagem) e a resposta a uma pergunta usa a mesma tecla.
- **Atenção:** se a pergunta já foi respondida no terminal, a resposta enviada
  pelo celular é recusada em vez de ser digitada por cima.
- **Chat:** uma mensagem aceita pelo computador não é mais oferecida para
  reenvio quando só a atualização da tela falha (evita executar duas vezes).
- **Chat:** o que foi digitado e não enviado volta ao reabrir a conversa.
- **Celular:** "Retomar o agente" retoma de verdade e abre o terminal novo.
- **Celular:** uma falha ao ler a permissão não esconde mais Responder e Parar
  até a tela ser recarregada.
- **Celular:** no acesso remoto, a lista desatualizada e o terminal tentando
  reconectar oferecem "Reabrir pelo Connect".
- **Terminal:** fechar um terminal logo depois de abrir não gera mais erro na
  página.
- **Atenção:** "Precisa de você" tem um critério só, no servidor, para telas,
  avisos e HUD: uma pergunta ativa, legível e ainda sem resposta.
- **Celular:** agente que perdeu o processo aparece em "Desconectados" por um
  dia, em vez de sumir; o ponto do topo fica neutro quando nada foi verificado.
- **Rede:** repetir um pedido a um agente, a criação de agente ou de conversa
  depois de perder a resposta não duplica a ação.
- **Chat:** reabre na conversa que estava na tela, em cada projeto.
- **Claude no modo Seguro do chat:** perguntas passam a ser respondidas no
  Linux, com ferramentas só de leitura, sem ganchos nem servidores MCP do
  projeto e com os arquivos travados pelo sistema. Quando uma CLI não responde
  nesse modo (agy, por exemplo), a tela diz isso antes do envio, e uma falha
  traz o que a CLI respondeu.
- **"database is locked":** gravar ao mesmo tempo que outro processo do Nexus
  deixou de falhar na hora; a gravação espera a vez.
- **Andamento no modo Seguro:** enquanto a resposta não chega, o chat mostra o
  que a CLI está lendo e executando.
- **Modelos sugeridos:** o campo de modelo do chat sugere os que a conta lista
  (Codex) e os apelidos do Claude; outro nome continua podendo ser digitado.
- **Busca dentro das conversas:** a busca do chat encontra palavras escritas
  nas mensagens, mostra o trecho, e há um botão para as conversas mais antigas.
- **Ditado nos campos:** com a voz ligada, o chat, o Composer, os
  esclarecimentos, a Revisão, o preparo de tarefa e o chat do Nex ganham um
  microfone. Mostra o tempo, pausa, tenta de novo com o mesmo áudio e diz por
  que falhou. O texto fica no campo para revisar; nada é enviado sozinho.
- **Paleta de comandos:** abre também Novo Agente, Chat, Revisão (no
  computador) e cada seção de Configurações; um só comando abre os Projetos.
- **Textos mais claros:** as telas dizem "agente", "processo" e "terminal" no
  lugar de "runtime" e "enforcement".
- **Maestro:** uma tela só. A versão, a instalação e a atualização saem do
  diálogo "Controle do Maestro" e passam para a tela do Maestro.
- **Sessões:** o menu de cada linha troca de conta e continua em outra IA, e a
  tela lista o que foi aberto fora de um agente.
- **Telas antigas:** saem Runtime Control, Providers e Events; os endereços e as
  abas salvas abrem Sessões ou Contas. Apagar registros de execuções encerradas
  deixa de existir na web.
- **Comando de voz:** só a ordem inteira abre uma tela; "apague os agentes"
  não abre mais Agentes.
- **Copiar código:** cada bloco de código de uma resposta tem seu botão, sem a
  quebra de linha final, que executaria o comando ao colar no terminal.
- **Conta do chat:** a conta mostrada antes do envio leva em conta o
  provedor citado na mensagem e é conferida de novo depois de cada resposta.
- **Chat em dois aparelhos:** a conversa aberta mostra o que outro aparelho
  escreveu e acompanha a resposta que ele pediu; conversa antiga aberta por um
  link não some a cada atualização da lista.
- **Repetição e avisos:** um envio já entregue é avisado em vez de sumir; a
  mensagem não entregue continua na conversa; pergunta respondida deixa de
  contar no título, no radar e no Nex; "Retomar" não puxa de volta quem saiu.
- **Respostas a perguntas:** o eco do que foi digitado no terminal não volta
  como pergunta nova; uma tecla que abre outro diálogo não confirma o segundo;
  dois envios simultâneos não se misturam.
- **Somente leitura:** o chat mostra as conversas com um aviso, sem campo de
  mensagem ativo nem opções de criar, renomear ou apagar.
- **Contas:** a troca automática mantém o aviso de retomada não verificada, e
  "perto do limite" é o mesmo em todo lugar (menos de 25% restantes).
- **Desktop:** a janela entra de novo sozinha quando a sessão vence ou o serviço
  reinicia, em vez de parar em "Sessão Expirada ou Não Autenticada".
- O Flow recusa uma composição do Maestro feita para outro prompt e guarda a
  escolha de agentes.
- No celular, o terminal não perde nem repete letras.
- Avisos na tela, papéis dos agentes e o painel de direção saem no idioma
  escolhido, sem códigos internos.
- No Linux, a janela do Desktop maximiza até o tamanho da tela, e o menu lateral
  responde ao toque quando vira gaveta.
- Adicionar uma pasta que já é projeto abre o projeto.
- No macOS e no Windows, um agente em execução não aparece mais como encerrado.
- No Windows, a troca automática de conta não é mais cancelada quando outro
  programa segura um arquivo por um instante.

### Segurança

- **Pastas do sistema no Windows:** `C:\Windows`, `Program Files` e `ProgramData`
  não podem mais ser adicionadas como projeto, como já acontecia com as pastas
  do sistema no Linux e no macOS.
- **Aparelhos só de leitura:** as rotas que mudam alguma coisa passam a aceitar
  apenas o método próprio, a lista de links de observação fica restrita a quem
  controla o computador e a transmissão do navegador fecha quando o acesso é
  revogado. Se você pareou um aparelho só de leitura em que não confia, atualize
  e revise os links de observação do projeto.
- Links de observação novos expiram em no máximo 7 dias; um link restrito a um
  agente exige esse agente. Links antigos sem prazo continuam até serem revogados.
- O leitor pode encerrar ou renovar a própria sessão, sem ganhar prazo, e não
  força novas sondagens da máquina. Requisições e mensagens do terminal
  têm tamanho máximo.
- Nome de conta ou de runtime não sai mais da própria pasta. Antes, remover uma
  conta chamada `..` apagava as contas de todos os provedores.
- A configuração automática do Nex não revela mais se um arquivo existe no
  computador.
- Revisão completa dos alertas do CodeQL:
  [registro](docs/validation/CODEQL_REVIEW_2026-12-31.md).

## IAPro-SDK convergence — 2026-12-03 (source, NO_GO)

- Consume the SDK for HUD read-model DTOs and primary selection, quota view formatting/scoring (`CompactGroupSummary`, bars, labels, group sorting), capacity fingerprints/timing contracts and collection cadence, the measured-percent status rule, the Claude usage parser, message-only classification with reset-window parsing, flag alias normalization and the browser helper path.
- Remove superseded local implementations: `internal/runtime/executable.go` (LookPath/ResolveCommand/npm shim/PATHEXT), the local flag normalizer, the classifier regexes and reset parsers, and the local `DetermineCollectionInterval`. The host keeps `EnvSet` deduplication, `EnhancedPATH` home priority, quota `AUTH_REQUIRED` policy and the cost ledger.
- Replace eight ad-hoc `bufio.Scanner` JSONL readers in the Codex adapter with one helper over the SDK's bounded framer (4 MB per event, 128 MB per stream, sticky errors).
- Remove dead code: Codex spec stub, unused launch-refresh wrapper, `websocketio`, `plangraph`, `fakeagent`, unused provider interfaces, runtime wrapper, `Spec.NormalizeFlags`, unused installation constants and `appendHomeToolPaths` (+457/−1857 lines).
- Extend the SDK in [IAPro-Community/IAPro-SDK#38](https://github.com/IAPro-Community/IAPro-SDK/pull/38) (`f914630`, `09f043a`): npm `.cmd` shim resolution, provider quota/rate-limit diagnostics and reset windows, `NormalizePreservingRepeatedArgs`, `capacity.DetermineCollectionInterval`, `quota.HasMeasuredPercent` and `runtime.EnhancedPATHForHomes`.
- Nexus consumes the shared contracts through the published pin `v0.0.0-20261203141325-09f043af536e` (SDK PR #38); the interim local `replace` was removed and the third-party notice table matches the pin. See [convergence plan](DEV/plans/2026-12-02-iapro-sdk-convergence.md).
- Align the Claude parser with the shared contract: an out-of-range utilization is unknown evidence instead of a clamped 0/100 value.
- Keep the browser MCP broker discoverable: each Nexus web server owns its own endpoint record, so a second instance can no longer erase the pointer of an instance that is still serving. Agents keep access to the internal browser.
- `nexus usage --refresh --json` now reports the quota evidence it just probed (`LIVE`) instead of the cache copy, which was downgraded to `CACHED` on read and made the live provider gate impossible to satisfy.
- The stable provider soak now requires the providers Nexus actually supports (`codex agy claude`); the discontinued `gemini` CLI and the local, quota-less `opencode` profile were removed from the list.
- Run the release gates on GitHub-hosted runners (the repository had no self-hosted runner registered, so every exact-SHA CI run stayed queued) and bound the race suite, which exceeded the Go default timeout in `internal/nexus`. A shared action provisions the GTK 3 and GTK 4 development packages the tagged build and the Wails v3 desktop build need.
- Keep the privileged pipeline unreachable from untrusted pull requests: the guardrail now asserts the separation property instead of the runner substrate.
- Recapture the visual evidence at the candidate SHA: the usage surface was missing from the manifest after the accounts relabel.
- Site hero QA now also runs on WebKit (the Safari engine) besides Chrome and Firefox.
- No user-visible feature, default or public JSON shape changed. Release remains **NO_GO** until the exact-SHA evidence, NEX acceptance and legal gates close.

## IAPro-SDK consumer follow-up — 2026-11-25

- Require explicit `nexus config fallback enable` authorization before the CLI switches to another account for a busy supervised profile. New and legacy configurations default to disabled; `nexus config fallback disable` revokes authorization.
- Permit opted-in switching only before dispatch for a busy profile; MissionRunner and CLI execution never replay a provider operation after dispatch without evidence that output and external effects are absent.
- Keep strict recent quota eligibility even when account switching is enabled.

## IAPro-SDK consumer slice — 2026-11-24 (source, NO_GO)

- Pin Nexus to immutable IAPro-SDK pseudo-version `v0.0.0-20261125013959-aa2c954657a2` with `go.sum` checksums.
- Share neutral account, provider, failure, usage and capability model contracts; share routing reason values and the coordination request envelope/ID/equality/clone helpers.
- Consume shared quota-group contracts, scoring, expiry and eligibility from the SDK. Automatic selection now requires recent LIVE/CACHED quota evidence; UNKNOWN, ERROR, ESTIMATED and UNSUPPORTED evidence is rejected, while explicit user binding/selection paths retain their disclosed policy.
- Use the SDK's bounded Codex JSON-RPC transport for quota-only app-server reads, retaining Nexus profile isolation and account attribution checks.
- Keep Nexus-only Codex/AGY classifier compatibility and all product-owned quota, provider runtime, routing, handoff, MissionRunner, capacity scheduling, cost ledger, AI Control, HUD, storage, budgets, credentials, Maestro and Wails behavior in the Nexus host.
- No user-visible feature or optional default was enabled. Integration matrix and rollback: [IAPro-SDK integration audit](DEV/SPECS/IAPRO_SDK_INTEGRATION.md).
- SDK exact-SHA CI is green; Nexus local/full platform and exact-SHA CI, independent review, legal provenance review, and provider homologation remain outstanding. This source adendum does not certify or publish a release.

## 1.0.0-beta.11 — melhorias de descoberta e tours — 2026-10-27 (source, não homologado)

Estas alterações foram integradas à `release/v1.0.0`, mas não representam uma
nova tag, instalador certificado ou prova de aprovação dos testes.

- Composer e Flow têm tours contextuais e ajuda por componente que reutilizam
  Radix UI e `ProductTour`, sem criar outro motor de execução ou notificação.
- Menu global **Novidades do Nexus** usa um catálogo versionado por
  funcionalidade e componente com badges, dispensa e estado local de leitura.
- Ao selecionar uma novidade global, o Nexus abre sua área e tenta destacar
  o componente certo, respeitando o projeto e a visibilidade do painel; um
  pedido sem alvo expira em 30 segundos sem causar efeitos colaterais.
- Tours e anúncios agora procuram controles **dentro da instância correta**
  do workspace, evitando selecionar elementos de outros projetos em abas
  ou painéis divididos.
- Novos testes de contrato verificam catálogo, i18n, versões, foco contextual,
  expiração e escopo de seletores.
- `AGENTS.md`, PR template e documentação exigem registrar novidades
  de recursos públicos na mesma entrega, sem anunciar funções incompletas.
- A migração do spotlight próprio para **Driver.js 1.10.x** permanece em
  [#103](https://github.com/IAPro-Community/nexus/issues/103): não houve
  instalação nem alteração manual do lockfile nesta revisão.
- Matriz de homologação e limitações: [Product Discovery](DEV/validation/PRODUCT_DISCOVERY_2026-10-27.md).
  Nenhuma build, CI, teste de navegador ou plataforma foi certificada por este adendo.

**Estado:** código integrado, homologação **NO_GO** até validação no SHA instalado.

## 1.0.0-beta.10 — adendo de source — 2026-10-22 (não homologado)

Esta atualização documenta a reconciliação de 27 commits entre
`622aa933` e `e98c711` na `release/v1.0.0`, sem criar outra beta ou tag.

### Código integrado

- Scroll interno dos painéis Web, preservando o layout nativo do Desktop.
- Entrega correta de JS/CSS no attach do Desktop antes do fallback SPA.
- Entrada do terminal Web/Windows por bytes diretos no stream anexado,
  sem envelopar cada tecla como `CmdInput` RPC.
- `STICKY_LEAD` com exceção restrita de `DELEGATE` explícito e read-only
  em `OFF`, sem autorizar Mission automática (TTY e Lead interativo Web).
- `ContinuityController` acionado por quota observada, preferência por
  outra conta do mesmo provider, exclusão de capacidade upstream compartilhada,
  hop limit, eventos de substituição e reattach do Lead.
- `ExecutionTarget`, `CapacityDomain`, `ModelCatalog` e preferências de
  especialistas sem converter preferências em `PIN` ou inventar modelos.

### Documentação e validação

- Guias de terminal, continuidade, routing, Desktop e eventos atualizados.
- Matriz funcional regenerada com **36** recursos rastreáveis no source.
- Referência de código: `e98c711e86ffd578111cfca454513722198bacbe`.
- [Homologação Windows exact-SHA #39870167188](https://github.com/IAPro-Community/nexus/actions/runs/39870167188): **FAIL** em `format:check` (`GuardianMascot.test.tsx`); `docs-verify` passou no run anterior.
- Correção de estilo registrada posteriormente no commit `43c48376`;
  sem afirmar resultado de nova CI para o HEAD dos documentos.
- Registro de evidência e gates: [reconciliação beta.10](DEV/validation/current/BETA10_GAP_CLOSURE_20261022.md).

**Decisão:** código presente, sem certificação nativa same-SHA; release ainda
**NO-GO**. Não distribuir como stable v1 por este adendo.


## 1.0.0 — 2026-09-23 — Nexus v1

> Esta seção descreve o **source final candidato**. A tag/release pública só pode
> ser criada depois da certificação estável do mesmo SHA.

### Adicionado

- Fluxo canônico Composer → PromptArtifact → WorkPlan → Flow → Execution Preview
  → GO explícito → MissionRunner, sem side effects durante preview.
- Agent Modes persistentes e taxonomia canônica do AgentMatcher para
  desenvolvimento, investigação, arquitetura, segurança, QA e revisão.
- Skills v1 com catálogo/provenance e integração opcional com Maestro.
- Cost Intelligence observacional, budgets e detecção de anomalia sem converter
  custo desconhecido em zero.
- Coordenação tipada entre Agents com `NEED_INFO`, `ARTIFACT_REQUEST`,
  `REVIEW_REQUEST` e `DELEGATE`.
- Resolução de coordenação por memory/receipts/artifacts antes de materializar
  child work.
- Child packages duráveis com lineage, capabilities para o scheduler e
  WorkReceipt de resposta.
- Continuação segura da package de origem sob a mesma identidade persistente de
  Agent, condicionada a prova positiva de replay safety.
- Limites de fan-out e payload para coordenação gerada por provider.
- Documentação v1 em PT-BR, incluindo diagramas canônicos versionados em
  `docs/assets/diagrams/`.

### Alterado

- A matriz estável da v1 foi fechada em **Linux amd64**; Windows/macOS permanecem
  implementados no source, porém deferidos e não publicados como suporte certificado.
- O CI/release foi simplificado para não depender de minutos pagos e para produzir,
  validar e assinar somente os artifacts suportados da v1.
- `WorkPlan` permanece a fonte de verdade; Flow é explicitamente sua projeção,
  não um segundo planner.
- AgentMatcher escolhe **quem**; ResourceScheduler escolhe **com qual recurso**.
- Preferência de provider em coordenação permanece preferência e não herda
  autoridade MANUAL/PIN do trabalho de origem.
- Mission/coordenação passaram a ser documentadas separando
  **implementação no source candidato** de **certificação de release**.
- Capacity continua no caminho canônico de quota/observação, sem segundo poller.
- O gate de frontend voltou a usar verificação Prettier real em todo o
  repositório.

### Segurança e confiabilidade

- Replay de coordenação falha fechado quando workspace/fingerprint não comprova
  ausência de mutação ou quando o contrato autoriza side effects externos.
- Dispatch externo com resultado desconhecido continua sem reexecução cega.
- UNKNOWN permanece UNKNOWN em quota, custo, suporte e evidência.
- Push/deploy continuam condicionados a autorização explícita.


## 1.0.0-beta.7 — 2026-10-08 — Windows validation continuation

Windows AMD64 automated gates passed locally on source SHA `d840797bbd975a5c7edc54ebe23f3dfef56ff947`. This is a local technical PASS; official publication remains NO-GO until exact-SHA native CI, signing/trust-root and remaining manual release gates close.

### Adicionado

- Suporte a ConPTY e transporte terminal desacoplado no Windows.
- Internacionalização nativa da CLI e seleção dinâmica de localidade, incluindo pt-BR.
- Oito suítes browser E2E aprovadas em Windows AMD64, mais as tarefas de acessibilidade e visual.

### Corrigido

- Conformidade estática do host ao processar entrada de terminal e compatibilidade do terminal tracing no Windows.
- Testes de terminal tracing para permissões NTFS e escape de HTML/JSON.
- Teste de cabeçalho de uso da CLI para saída localizada, incluindo Uso:.
- Flakiness de testes Go sob carga Windows e escopo correto das funções de uninstall NSIS.
- Contrato estático de release atualizado para a função un namespaced do uninstaller NSIS.

### Validação Windows

- Go fmt, vet, govulncheck, golangci-lint e suíte completa sem cache: PASS no SHA 52f35c04181b85379219ab55fc3192c63a5440a8.
- Bun frozen-lockfile e quality:full: PASS, 82 arquivos e 487 testes unitários.
- Oito suítes Playwright browser E2E: PASS.
- `bun install --cwd web --frozen-lockfile` e `bun run --cwd web quality:full`: PASS (Bun 1.3.9, Node 22.14.0, 82 arquivos/487 testes).
- Go formatting, vet, golangci-lint, govulncheck, suíte `go test -count=1 ./...`, regressões control/runtime e Agent Interop: PASS.
- Builds CLI/Desktop/HUD e smokes nativos isolados Desktop/WebView2 e HUD: PASS; `nexus version --json` reporta 1.0.0-beta.7 e commit d840797b.
- Binários e ZIPs locais, com checksums: `DEV/validation/local-beta/1.0.0-beta.7/d840797bbd975a5c7edc54ebe23f3dfef56ff947/windows-AMD64/distribution-artifacts/CHECKSUMS.md`.
- Todos os executáveis são `NotSigned`; o host não tem `signtool.exe`, certificado/secrets Authenticode nem NSIS. A chave pública de update está versionada; os secrets para assinar manifestos não estão configurados localmente.

### Estado da publicação

O remoto confirmou `origin/release/v1.0.0` em `52f35c04181b85379219ab55fc3192c63a5440a8` antes desta continuidade; o candidato local `d840797b` é descendente do SHA KIVER `d14154d2`. A tag Beta 7 não existe no remoto. O estado atual de GitHub Actions e do inventário de Releases não foi consultado. O smoke do instalador exato não foi executado porque `makensis.exe` não está disponível. Não criar tag nem publicar enquanto esses gates permanecerem abertos.
## 1.0.0-beta.6 — 2026-09-29 — Usage/Capacity V2 and single release line

- Composer Interview Engine: added per-dimension clarity/ambiguity, information-gain question priority, bounded QUICK/STANDARD/DEEP profiles and a single pressure-test pass for hidden trade-offs. Repository/memory-inferred facts are no longer surfaced by the web workspace as open questions.
- Usage semantics: introduced provider-boundary `UsageObservation`, explicit `USED_PERCENT` / `REMAINING_PERCENT` semantics and independent `SUBSCRIPTION` / `API` resource channels without changing existing `UsageSnapshot` consumers.
- Codex/AGY: percentage inversion/preservation now goes through one normalization function; Codex `0% used` is contract-tested as `100% remaining`, while AGY remaining percentages remain remaining percentages.
- Multi-account routing: when every usable profile only has `ESTIMATED` quota evidence, Nexus ranks the measured estimates instead of discarding them and falling back to unrelated LRU. `LIVE/CACHED` evidence still outranks any estimate.
- Capacity API: `quota_remaining` is again literal remaining capacity of the best usable pool (0..1). Multi-pool breadth remains an internal scheduler signal and is no longer encoded into the public quota field.
- Provider compatibility: scheduler regressions cover Codex, AGY, Claude, OpenCode, Cursor and Gemini generically; AGY independent pool semantics remain covered separately.
- Release engineering: `release/v1.0.0` is the only active release line. Release publication now fails closed unless the candidate SHA is exactly the canonical branch HEAD; CI no longer treats arbitrary `release/**` branches as active release targets.
- Distribution remains a single rolling prerelease entry (`channel-beta`); historical beta branches/tags are evidence only and cannot authorize a new publication.

## 1.0.0-beta.5 — 2026-09-28 — terminal paste & mouse isolation

- Terminal paste atomic: preserved bracketed paste mode (`\x1b[?2004h`) in `TerminalOutputScrubber` so multiline text pasted into AGY and other provider TUIs enters atomically as a single block instead of submitting line-by-line with premature execution.
- Terminal mouse tracking isolation: hardened `KeyboardModeReset` and `terminalKeyboardModeReset` across all TTY control and runtime recovery paths to explicitly disable normal (`?1000`), button-event (`?1002`), any-event (`?1003`), SGR extended (`?1006`), and urxvt (`?1015`) mouse tracking modes upon session exit, interrupt, or error.
- Web terminal input sanitization: filtered raw and ESC-prefixed SGR mouse reports (`\x1b[<...M` and `[<...M`) in xterm.js forwarder and embedded metadata stripper.
- LineShadow promotion cleanup: ensured delimiter stripping in `flushPasteBuf` does not leave residual leading spaces from replaced escape bytes.

## 1.0.0-beta.4 — 2026-09-27 — unified beta hardening

- Release engineering: a single canonical branch, `release/v1.0.0-beta`, now carries future 1.0 beta iterations. Beta 1/2/3 remain historical checkpoints rather than parallel release lines.
- Distribution: prerelease publishing targets one rolling public entry, **Nexus 1.0 Beta** (`channel-beta`); the exact internal SemVer and source SHA remain in the signed update manifest.
- Native shell: Desktop and HUD are ported to Wails v3.0.0-beta.25 without importing stale Mission/ExecutionRole/OpenCode code from the old migration branch.
- Windows lifecycle: the browser helper is copied instead of hard-linked to the running executable, so cleanup can remove `ai-browser.exe` while the test/runtime process remains alive.
- Windows tests: symlink-sensitive tests detect actual OS capability instead of failing merely because Developer Mode/admin privilege is unavailable.
- Conversation tests: provider history fixtures isolate HOME/USERPROFILE/APPDATA/LOCALAPPDATA/XDG paths so real Codex history cannot contaminate synthetic test data.
- Web tests: the process-wide Nexus singleton/SQLite store is closed before temporary data removal; optional hosts-file mutation can be disabled on locked-down runners.
- OpenCode enforcement: effective-permission introspection is accepted as valid read-only evidence without fabricating a nonexistent `edit` tool event.
- CI/homologation: Wails v3 native builds, exact framework evidence, release-branch push coverage and version-aware local evidence paths are wired into the beta gates.

**Certification state:** source remediation/integration in progress; native same-SHA Linux/Windows/macOS evidence remains required before publishing Beta 4.

## 1.0.0-beta.3 — 2026-09-25 — V1 functional closure

### Agent Interop e execução

- ExecutionRole consolidado para Build, Investigate, Review, Verify, Architect e Security.
- OpenCode Agent Projection com renderer version-aware, ownership fail-closed e receipts duráveis.
- Discovery nativo sem LLM e activation probe explícito com confirmação de custo/quota.
- Enforcement read-only certificado separadamente: Nexus exige prova do toolset/permission efetivo do OpenCode ou rejeição explícita de write/edit/patch, sempre com canário ausente antes de persistir `ENFORCED`.
- Troca de role no terminal tenta projection OpenCode automaticamente sem chamada ao modelo; fallback
  permanece Nexus overlay quando native projection não é possível.
- Controle **Certify** exige confirmação e executa activation + enforcement somente para roles
  read-only/verify-only.
- Command Palette expõe as roles do terminal ativo e `Ctrl/Cmd+Shift+A` foca o selector sem
  capturar `Shift+Tab` do TUI hospedado.
- Providers sem adapter nativo continuam usando o mesmo ExecutionRole por Nexus overlay; a beta.3
  só anuncia OpenCode como native projection.
- Custom execution targets para Docker/VPN Workspace, Docker Compose, WSL, SSH e wrappers, mantendo
  provider lógico separado do target.
- Custom target não exige provider instalado no host e suporta `{cwd}`, `{target_cwd}`,
  `{provider}`, `{profile}`, `{profile_home}` e `{args}`.

### Voz e acessibilidade

- Nexus Voice Accessibility integrado à V1.
- Groq / Whisper Large V3 Turbo como STT primário e Cloudflare Workers AI / Whisper como fallback.
- Entrada de voz global e no terminal; transcrição entra no PTY sem Enter automático.
- Settings com providers reordenáveis, secrets mantidos no backend e fallback tipado.
- Browser capture por MediaRecorder; fallback Linux por PipeWire/ALSA quando disponível; integração
  WebView2 no Windows e WKWebView/macOS preparada para permissão nativa.

### UX e confiabilidade

- Mount only the active product surface; inactive ones unmount while TerminalsHost stays alive
  (no PTY recreation, no history loss).
- Flow drafts persist across surface switches; stale refreshes are dropped by a latest-wins guard.
- BLOCKED_NEEDS_USER resolves through the run intervention instead of a misleading Resume/Return.
- Flow Run UX hierarchy with progressive disclosure, localized in pt-BR/en/es.

### Estado de release

- `1.0.0-beta.3` é o source candidato da V1.
- Implementação não substitui homologação exact-SHA. CI remoto segue indisponível enquanto a conta
  GitHub Actions estiver bloqueada por créditos; homologação local/native continua obrigatória.

## 1.0.0-beta.2 — 2026-09-19 — Runtime attach reliability

- Preserve the authoritative supervised-host PID, generation, and binary
  identity during launcher registration so Codex and AGY sessions attach
  reliably after startup.
- Restart the matching Web process after local installation and recover stale
  hosts left by older binaries.

## 1.0.0-beta.1 — 2026-09-15 — Community Preview

Primeira versão pública candidata do IAPro Nexus: workstation local para
coding agents (CLI, Web e Desktop). Isto **não** é um 1.0.0 estável.

### Added

- Composer e Flow como caminho de planejamento na Web (brief, skills, Turn into Flow).
- Superfície de uso com paridade CLI (`login`, `logout`, `use`, `register`, `explain`).
- Telemetria autenticada (`/api/v1/telemetry/stats`, `/api/v1/telemetry/history`).
- Conductor na CLI (`nexus conductor policy`, `nexus conductor dispatch`).
- Pacotes zero-toolchain: binários, DEB, RPM, NSIS com alias `ai.exe`.
- Builds Desktop Wails para Linux, Windows e macOS no CI.

### Changed

- Caminho Web de `auto_plan` foi aposentado: o planejamento passa por Composer → Flow.
- Rotas HTTP `/api/v1/missions/*` e `/api/v1/conductor/*` não fazem parte desta beta; o Conductor permanece na CLI.
- Module path canônico: `github.com/IAPro-Community/nexus`.

### Fixed

- Attach de contexto no Composer rejeita symlink fora do projeto, limita leitura e recusa sessão `FINALIZED`.
- Helper de teste Windows para readiness de terminal sem timeout de PowerShell.
- Filtro de terminal remove rajadas de navegação CSI sem ESC (`[B[A…`) sem engolir o literal `[A`.
- URLs de instalação apontam para `IAPro-Community/nexus`.

### Limits

- Community Preview: Authenticode e notarização Apple não estão nesta versão.
- Updater assinado exige environment GitHub `beta-signing` e secrets `NEXUS_UPDATE_*`.
- Install zero-toolchain precisa de GitHub Release publicado e repositório público (ou `GH_TOKEN`).
- Mission autenticada multi-provider permanece evidência local, não gate desta tag.

O SHA de freeze e a evidência de CI same-SHA ficam em
[`DEV/validation/current/RELEASE_STATUS.md`](DEV/validation/current/RELEASE_STATUS.md).

## Aditamento Windows — 2026-10-07 — worktree local

- Corrigido invalid origin no WebView Wails: somente o Host exato wails.localhost passa quando uma origem desktop é reconhecida; hosts lookalike continuam bloqueados.
- Corrigido o layout do Project Hub: erros ocupam toda a largura do formulário e o botão Adicionar Projeto mantém o rótulo em uma linha.
- Acrescentados testes de segurança de origem e regressão visual E2E no viewport Windows 775x483.
- Os gates Go e Web locais passaram. As oito suítes E2E passaram no worktree Windows isolado com as mesmas alterações.
- O Desktop foi recompilado para validação, mas o reteste automatizado encerrou com código 0 antes de oito segundos; o binário de baseline repetiu o resultado. Exigir smoke nativo interativo na próxima certificação exact-SHA.
- Os novos executáveis e checksums são somente evidência local: NotSigned, sem trust root, sem commit e sem publicação.
