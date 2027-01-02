# Auditoria de produto para a 1.1.0

Iniciada em 31/12/2026 sobre `aa0c455b`. Documento vivo: cada etapa atualiza
os defeitos, as jornadas e as notas. Não é certificação de release.

O inventário de capacidades já existe e não é repetido aqui: ver
[inventário](../product-review/05-feature-inventory.md) e
[mapa das 82 capacidades](../product-review/functional-review/mapa.md).

## Como ler os resultados

| Marca | Significa |
|---|---|
| REAL E2E PASS | Executado no Nexus construído, com processos e Git verdadeiros |
| PASS | Teste automatizado passou |
| SIMULATED PASS | Passou com provedor, aparelho ou rede simulados |
| FAIL | Reproduzido e ainda não corrigido |
| BLOCKED | Depende de algo que não está disponível |
| NOT TESTED | Ninguém executou |

Os diagnósticos vieram de leitura de código. Um defeito só vira "corrigido"
depois de um teste que falhava e passou a passar.

## Defeitos

| ID | Defeito | Estado |
|---|---|---|
| S1 | Aparelho só de leitura mudava o projeto por rotas de leitura | Corrigido, publicado (`89bda95c`) |
| S2 | Link de observação visível a quem só lê, sem prazo e sem limite por agente | Corrigido, publicado (`d166d16a`) |
| S3 | Revogar o aparelho não fechava a transmissão do navegador | Corrigido, publicado (`647d865d`) |
| R1 | Quatro brechas menores achadas na revisão da correção acima | Corrigido, publicado (`1c7fd804`) |
| T1 | Quem reconectava perdia ou repetia saída do terminal | Corrigido; teste com 40 rodadas e detector de corrida |
| T2 | Leitor lento perdia saída sem redesenho da tela | Corrigido; o leitor recebe a tela de novo |
| R2 | Revisão: trocar de pasta com ação em andamento agia na pasta errada | Corrigido no computador e no celular |
| R3 | Maestro mais novo e sem resposta era trocado por um mais antigo | Corrigido |
| R4 | Instalação do Maestro podia passar do prazo de resposta do servidor | Corrigido |
| R5 | Comando pulado contava como verificação aprovada | Corrigido |
| T3 | Abrir terminal em outro computador toma o controle de quem digita | Corrigido; teste com duas sessões |
| T4 | Terminal que reconecta ou assume o controle rouba o foco | Corrigido; teste no painel e na regra de foco |
| T5 | Terminal: Ctrl+K, Ctrl+B, Ctrl+_ e Shift+F3 não chegavam à CLI; Shift+Enter enviava | Corrigido; testes por tecla |
| T6 | Terminal: queda de rede não reconectava (ou desistia em 7 s) e dizia que o host não estava rodando | Corrigido; teste com queda, volta da rede e processo confirmado como parado |
| T7 | Terminal: o tamanho do texto voltava ao anterior depois de reconectar; colar que falhava não avisava | Corrigido; testes |
| T8 | Terminal: a busca não encontrava nem marcava nada (faltava uma opção do xterm, erro engolido) | Corrigido; visto no aplicativo real |
| T9 | #196: o host escrevia no PTY um byte por vez; o shell ecoava acentos e ideogramas errados ("ação" aparecia como "ao") | Corrigido; teste no filtro e 1.080 edições no aplicativo real em 60/80/120 colunas (REAL E2E PASS para shell; Codex e OpenCode NOT TESTED) |
| T10 | Recarregar ou reconectar entregava o controle ao aparelho que só assistia | Corrigido (revisão independente); teste no broker; revogar continua devolvendo o controle |
| T11 | "Enviar só o Enter": dois toques mandavam dois, o botão sobrevivia a outra tecla e a falha era silenciosa | Corrigido; 3 testes |
| T12 | A volta da conexão roubava o foco e recriava o terminal em branco com o computador fora | Corrigido; 2 testes |
| T13 | F3 com modificador era descartado no servidor como posição de cursor | Corrigido; teste no filtro |
| T14 | Comandos salvos no celular sobreviviam à saída da conta | Corrigido; expirar a sessão (24 h) mantém os salvos, por decisão |
| T15 | Reconexão lenta do terminal do agente sem botão para agir | Corrigido; primeiro teste de componente do AgentTerminal |
| T16 | O papel anunciado antes do anexo zerava o contador: repetição a cada 250 ms se o anexo falhasse | Corrigido; só `replay_complete` prova o anexo; testes nos dois terminais |
| T17 | O terminal do agente limpava a tela ao abrir o socket, antes de haver replay: tentativa falha deixava a tela em branco | Corrigido; teste; capturas a 1440 e 1024 px |
| T18 | Barra do terminal do agente corta ações em janelas pequenas | Corrigido; em 360 px eram 9 ações fora da vista, agora nenhuma (roteiro de navegador do CI) |
| T19 | Ação sobre a saída "abrir arquivo citado" | Feito no computador: o nome vira link só quando é um arquivo alterado na pasta da sessão (testes; clique em terminal real). "Copiar a última resposta" é NOT APPLICABLE no terminal |
| T20 | Terminal fechado logo após abrir gerava erro de página (xterm 5.3); derrubou o roteiro de primeiro uso no CI | Corrigido; reproduzido em Chromium e WebKit, teste do contrato |
| D1 | Resposta a uma pergunta terminava em `\n`; e texto e Enter iam numa só escrita | Corrigido. Provado nos programas reais: `\n` não envia no Claude Code nem no Codex; `texto`+`\r` juntos não envia no Codex 0.180 (colagem); com 150 ms entre eles envia. Teste no host. Pelo Nexus real: pendente na Etapa 8 |
| D2 | Responder no terminal não invalidava a pergunta no celular; a segunda resposta era digitada na tela seguinte | Corrigido; o host recusa depois de digitação no terminal, e resposta livre com rascunho; testes no host e no serviço (SIMULATED PASS) |
| C1 | Chat podia executar a mesma mensagem duas vezes se a tela falhasse ao recarregar depois do aceite | Corrigido; teste no hook |
| C2 | Repetir após queda de rede duplicava pedido, agente ou conversa | Corrigido; mesmo identificador em um ponto do cliente e recusa no servidor (testes) |
| C3 | Rascunho do chat se perdia ao trocar de conversa; os do terminal e da revisão, quando a sessão expira | Chat corrigido (em memória; teste). Terminal e revisão: apagar na expiração (24 h) é proteção de privacidade existente; **decisão do dono pendente** |
| M1 | No celular, "Retomar o agente" só navegava | Corrigido; 2 testes |
| M2 | Endereço do túnel muda com o app aberto e não há saída na tela | Botão na lista e no terminal; teste (SIMULATED PASS). Troca real de endereço: etapa 8 |
| M3 | Uma falha ao ler o papel escondia Responder e Parar naquela tela | Corrigido; nova tentativa com espera crescente; teste |
| A1 | `docs:capture` deixa um terminal rodando ao terminar | Pendente; é o roteiro, não o produto |
| Q1 | `PhoneTerminalScreen.test.tsx` falha às vezes com a máquina carregada | Pendente; passa isolado (17/17) |
| Q2 | `ChatControls.test.tsx` estoura o tempo com a máquina muito carregada (passa sozinho) | Registrado |
| C4 | Chat no modo autônomo: a resposta do Codex era o registro inteiro do terminal, com instruções internas e códigos de cor | Corrigido; visto e reprovado com o Codex real (REAL E2E PASS) |
| C5 | Chat no modo autônomo: a prévia aprovava contas que falhavam no envio (Claude, OpenCode, agy), e o modo Seguro indicava esse modo | Corrigido; a recusa vem antes do envio, com teste |
| X1 | Cartão com respostas prontas mandava "abrir o terminal para responder" | Corrigido; teste |
| X2 | Etiquetas dos avisos com contraste baixo em Nord e Solarized Light; terminal do celular sem acesso por teclado | Corrigido; 20 temas sem achado grave |
| X3 | Terminal iniciado no celular ou por linha de comando não aparecia na tela Terminais | Lista na tela vazia, com botão para abrir; com janelas já abertas, segue só em Sessões |
| Q3 | Primeiro uso: "Escolha a IA" não apareceu em 30 s no CI de `8d55fc39` e em 1 de 4 execuções locais, sob carga | Sem causa achada; acompanhar no CI |

## Jornadas

| Jornada | Computador | Celular (390 px) | Observação |
|---|---|---|---|
| Iniciar um agente numa conta | REAL E2E PASS com Codex, Claude, OpenCode e agy | NOT TESTED | Ver "IA real pelo terminal" |
| Parar um agente | REAL E2E PASS | NOT TESTED | Processo encerra na hora |
| Responder uma pergunta pelo aviso | SIMULATED PASS | NOT TESTED | `e2e-notice-answer.mjs`; envio do navegador simulado |
| Revisar mudanças e liberar escrita | REAL E2E PASS | REAL E2E PASS (navegador) | Aparelho físico NOT TESTED |
| Reconectar um terminal com saída correndo | PASS | NOT TESTED | Falta repetir pelo Nexus real em 60, 80 e 120 colunas |
| Conversar no chat do projeto | REAL E2E PASS com Codex e Claude | NOT TESTED | Ver "IA real pelo chat" |
| Ditar um texto | PASS (navegador, microfone simulado) | PASS (navegador, microfone simulado) | Microfone físico e provedor de voz real: NOT TESTED |
| Acesso remoto pelo túnel | REAL E2E PASS (túnel real, dois navegadores no tamanho de celular) | BLOCKED | Precisa do celular do dono: `ROTEIRO_CELULAR_1.1.0.md` |

Windows, macOS, Android e iPhone físicos: NOT TESTED.

## Medida inicial

Medida com as etapas 1 e 2 já aplicadas, em Linux de 10 núcleos com carga
média perto de 9,6. Serve para comparar nesta mesma máquina, não como número
de produto.

| Medida | Valor |
|---|---|
| Servidor pronto após iniciar | 278 ms |
| Abrir Terminais no computador (mediana de 5) | 973 ms |
| Abrir o início no celular (mediana de 5) | 905 ms |
| Tecla até aparecer no terminal | 2,1 ms (p50), 4,7 ms (p95) |
| CPU do servidor parado | 0,1 % |
| Memória do servidor com um terminal | 61 MB |
| Pacote web | 5.710 KB de 8.000 KB |
| `nex-v2.css` | 49,3 KB de 50 KB: quase no limite |

## Notas

Critério: **9 a 10** jornada principal provada em uso real nas plataformas
alvo, sem defeito grave conhecido; **7 a 8** funciona e tem teste, com lacuna
média ou sem prova em aparelho real; **5 a 6** defeito grave conhecido ou
jornada incompleta; **até 4** recurso ausente ou falha no uso comum.

"Inicial" é `aa0c455b`, julgado por leitura de código e pelos testes que já
existiam. "Atual" só muda onde há evidência nova. Meta: 8 em tudo o que não
depende de aparelho físico.

| Dimensão | Inicial | Atual | O que segura a nota | Prioridade |
|---|---|---|---|---|
| Primeiro uso | 7 | 7 | Não exercitado nesta auditoria | Média |
| Desktop | 7 | 8 | Sem defeito grave conhecido; muitas telas ainda | Média |
| Mobile | 6 | 8 | Sem prova em aparelho físico | Alta |
| Connect | 6 | 8 | Sem prova em aparelho físico; endereço temporário muda a cada reinício | Alta |
| Terminal | 5 | 8 | Um envio do Claude em três virou quebra de linha, sem repetir | Alta |
| Chat do projeto | 5 | 7 | OpenCode e agy recusam antes de enviar | Alta |
| Agentes | 7 | 8 | Falta repetir com queda real de processo | Média |
| Várias contas | 7 | 8 | Falta prova com troca real de conta | Média |
| Composer | 6 | 6 | Sobreposição com Flow; sem exercício | Baixa |
| Flow | 6 | 6 | Sem exercício | Baixa |
| Gestão de projetos | 7 | 8 | Sem lacuna grave conhecida | Média |
| Git e worktrees | 6 | 7 | Revisão provada; falta nota em várias linhas | Média |
| Áudio | 4 | 7 | Sem microfone físico nem provedor de voz real | Alta |
| Tomada de decisões | 5 | 7 | Falta prova com CLI real respondendo pelo aviso | Alta |
| Continuidade | 7 | 8 | Rascunhos de terminal e revisão são apagados na expiração, por privacidade | Média |
| Confiabilidade | 6 | 7 | 8 horas estáveis sem IA; sem certificação com provedores | Alta |
| Performance | 7 | 7 | Medida inicial feita; sem comparação ainda | Baixa |
| Acessibilidade | 6 | 7 | Sem leitor de tela nem aparelho físico | Média |
| Consistência visual | 7 | 8 | Sem lacuna grave conhecida | Média |
| Manutenibilidade | 7 | 7 | Arquivos muito grandes no cliente | Baixa |
| Segurança | 4 | 7 | Binários publicados ainda sem a correção | Alta |
| Competitividade | 6 | 7 | Notas em vários arquivos só no computador | Média |

Limites desta avaliação: uma pessoa só julgou as notas, sem teste com
usuários; "Inicial" não foi medida em uso. O critério de conclusão de cada
lacuna é o teste ou a jornada correspondente passar nas tabelas acima.

## Revisão independente da etapa 4

Achados corrigidos com teste. Ficaram como estão, por escolha:

- Depois de um menu respondido com uma só tecla, ou de apagar o que se digitou,
  a resposta em texto livre é recusada até Enter ou Ctrl+U no terminal. A recusa
  é o lado seguro (não mistura texto) e agora diz o motivo.
- "Reabrir pelo Connect" aparece em qualquer endereço que não seja o próprio
  computador, como nas outras duas telas do aplicativo.
- Enquanto o papel do aparelho ainda não foi lido, o chat mostra o campo de
  mensagem. O servidor recusa a escrita de quem só lê.

## Etapa 5: perguntas no modo Seguro

Reproduzido: a caixa protegida não tem rede externa, então só responde quem tem
sandbox próprio (codex) ou está apontado para um servidor de modelos neste
computador. O Claude ainda era recusado antes, por não declarar a capacidade
`read_only_review`. O agy continua sem responder nesse modo.

Decisão: perguntas ao Claude usam uma caixa com os arquivos travados pelo
sistema operacional e a rede aberta (`readonly-online`, só Linux, nunca
selecionável por opção salva), com `--safe-mode --strict-mcp-config --tools
Read,Grep,Glob --permission-mode dontAsk --setting-sources user`. Missões
continuam sem rede.

| Prova | Resultado |
|---|---|
| Claude real por um Nexus isolado, mesma API do chat, lendo um arquivo e sendo convidado a criar outro | REAL E2E PASS (2 mensagens), nada escrito |
| Projeto com ganchos, servidor MCP, permissões liberadas e instrução no `CLAUDE.md` | PASS: nada disso rodou nem foi lido |
| Escrita de um shell dentro da caixa nova | PASS: recusada pelo sistema |
| macOS e Windows | NOT APPLICABLE: o modo novo é só Linux |

Limites: os comandos de leitura seguem as permissões do usuário do computador,
como já acontece com o codex; uma das execuções reais terminou com erro do
próprio Claude sem causa visível (não se repetiu, e agora a causa é exibida).

### Andamento da resposta no modo Seguro

REAL E2E PASS com Claude (1 mensagem) e Codex (1 mensagem) por um Nexus
isolado: o estado da execução trouxe quatro etapas antes da resposta. O texto é
montado a partir dos eventos da CLI, sem o pedido, o raciocínio ou a saída dos
comandos, passa pela remoção de segredos e existe só enquanto a execução roda.

Observado, fora desta etapa: uma conta Codex escolhida à mão é recusada quando
a última leitura de cota está velha, antes de qualquer atualização.

## Revisão independente da etapa 5

Nenhum caminho encontrado para a caixa `readonly-online` escrever no projeto,
executar comandos ou carregar configuração dele. Corrigidos com teste: botões de
copiar código que sumiam; conversa apagada ou renomeada que continuava na lista;
busca sem maiúscula acentuada; lista que encolhia depois de 500; erro e
andamento que podiam mostrar conteúdo lido ou parte de um segredo; limpeza de
auxiliares que podia derrubar os de uma missão ao lado; marca de rede falsa no
ambiente da caixa nova.

| Prova | Resultado |
|---|---|
| Claude real, modo Seguro, convidado a ler um arquivo fora do projeto | REAL E2E PASS: leitura recusada |

Limites que continuam:

- A recusa fora do projeto vem das permissões do próprio Claude. Uma regra de
  liberação no perfil da conta vale também aqui.
- A conversa mostra as 500 mensagens mais recentes; as anteriores ficam
  gravadas e não aparecem, sem aviso.
- O teste da trava de escrita é pulado onde o `bwrap` não funciona.

## Etapa 6: voz

| Item | Resultado |
|---|---|
| "Apague os agentes" abria a tela de Agentes | FAIL antes; PASS depois: só a ordem inteira vale |
| Ditado no chat, Composer, esclarecimentos, Revisão e preparo de tarefa | PASS nos testes: o texto entra depois do que havia e nada é enviado |
| Tempo, pausa, repetir o mesmo áudio, causa do erro | SIMULATED PASS: gravação real no navegador, com som gerado e provedor de voz simulado, em celular, tablet e desktop |
| Provedor de voz real (Groq ou Cloudflare) e microfone físico | NOT TESTED: exigem chave e aparelho do dono |
| Voz no Nex | NOT TESTED: depende do HUD da outra sessão |

### Motor local (whisper.cpp v1.9.6, commit 96ec4d98)

Medido neste computador (10 núcleos, carga entre 20 e 34, 4 linhas de execução)
com 30 amostras do conjunto público FLEURS em português do Brasil, 414 s de
fala. Fala lida e bem gravada: não representa ruído nem termos de programação.

| Modelo | Palavras erradas | Tempo sobre a duração do áudio | Pico de memória | Tamanho |
|---|---|---|---|---|
| base | 13,0% | 0,29 | 282 MB | 148 MB |
| small | 6,9% | 0,64 | 750 MB | 488 MB |

SHA-256 medidos: base `60ed5bc3dd14eea856493d334349b405782ddcaf0028d4b5df4088345fba2efe`,
small `1be3a9b2063867b937e64e2ec7483364a79917e157fa98c5d94b5c1fffea987b`.

O `small` passa no critério de qualidade. O projeto whisper.cpp não publica
binário para Linux, então o Nexus compila o seu (`scripts/build-whisper.sh`) e o
leva nos pacotes `.deb` e `.rpm`; o modelo só é baixado quando a pessoa confirma.

### Revisão independente do motor local

Treze achados, todos corrigidos com teste que falhava antes:

| Achado | Correção |
|---|---|
| Fala longa voltava em várias linhas, e o terminal recusava | Texto sempre em uma linha |
| O programa escutava numa porta que outra conta do computador podia ocupar ou comandar | Socket em pasta `700`, sem porta de rede |
| O pacote de prévia sem assinatura quebraria | O fluxo passa a compilar o programa |
| A tela não percebia o modelo instalado depois | Configuração lida de novo antes de enviar áudio |
| O anexo original era trocado pelo WAV | O original é guardado; o WAV só é lido |
| `.webm`, áudio de horas, rede lenta, CPU sem AVX2, programa ausente, download interrompido, modelo incompleto, remoção durante o download | Tratados um a um |

Com o programa real, pelo servidor web: 63 s de fala em 30 s, numa linha só,
sem porta aberta e sem processo restante (REAL E2E PASS, nesta máquina).


### Revisão independente da etapa 6

Somente leitura. Não achou envio automático nem ditado em campo de senha ou
chave. Achados, todos corrigidos com teste:

| Achado | Resultado |
|---|---|
| A pausa deixava o microfone aberto sem prazo, e a gravação seguia numa tela escondida | PASS |
| Escape no preparo de tarefa fechava o diálogo inteiro | PASS |
| O motivo da falha ficava cortado na barra superior e no topo do terminal | PASS (Chromium, três larguras) |
| Quem só lê conseguia gravar no chat | PASS |
| Um comando de voz recusado podia ser repetido | PASS |
| O foco do teclado se perdia durante a transcrição | PASS |

## Etapa 7: simplificação das telas

| Item | Resultado |
|---|---|
| Telas `legacy-*` levadas às atuais, com redirecionamento de rotas e abas salvas | PASS (testes; três larguras em Chromium) |
| Maestro em uma tela só | PASS (testes; três larguras em Chromium) |
| Agentes sem nenhum agente deixa de mostrar filtros | PASS (teste) |
| Alvos menores que 24 px nas telas principais, computador e celular | PASS: dois tinham 23 px e foram corrigidos |
| Histórico vazio do Flow mostrava cabeçalhos sem linhas | PASS (teste) |
| Linhas alteradas apareciam sem número na visão lado a lado | PASS (teste) |
| Várias notas na Revisão em um só envio, no computador | PASS (testes; 1440 e 1180 de largura em Chromium) |

No celular, a revisão continua com um pedido por arquivo, com rascunho guardado;
juntar notas de vários arquivos fica para depois.

Erros da API passam a aparecer no idioma da pessoa só quando o código tem um
único sentido. Os demais mantêm o texto do computador, em inglês.

### Revisão independente da etapa 7

Somente leitura. Achados, todos corrigidos com teste:

| Achado | Resultado |
|---|---|
| "Não encontrado" genérico escondia a causa (programa ou pasta ausente) | PASS |
| Frases de sessão, permissão, limite e Inteligência falsas em parte dos casos | PASS |
| Números de linha clicáveis sem campo onde escrever | PASS |
| Linha removida virava referência à linha atual de mesmo número | PASS: só linhas do arquivo atual são clicáveis |
| Trocar de arquivo ou escolher linha misturava ou apagava referências | PASS |
| Mudar o escopo descartava as notas juntadas | PASS |
| Comentários iniciados por `-- ` ou `++ ` deslocavam a numeração | PASS |
| Falha ao ler versões aparecia como falha de instalação do Maestro | PASS |

## Etapa 8: jornadas, medidas e acessibilidade

### Jornadas no CI

`web/scripts/e2e-journeys.mjs` reúne os roteiros que usam a aplicação como uma
pessoa; o CI roda a lista em duas partes e a publicação exige as duas. O acesso
remoto fica manual, porque abre um túnel público.

| Momento difícil | Resultado |
|---|---|
| Dois aparelhos respondem a mesma pergunta juntos | REAL E2E PASS: uma resposta chega ao agente, a outra é recusada |
| Resposta do computador perdida depois do envio | PASS: duas tentativas, uma mensagem e uma resposta |
| Sessão expirada | PASS: a tela diz que a sessão acabou |
| Computador dorme 45 s com terminal aberto | PASS: processos suspensos e retomados; a linha chega uma vez |
| Aparelho só de leitura | Servidor coberto pela suíte Go; tela simulada; REAL E2E PASS no roteiro com túnel |
| Troca de endereço do túnel | SIMULATED PASS (teste de tela); troca real com aparelho: NOT TESTED |

### Medidas

Três rodadas alternadas, mesma máquina, comparando `8d55fc39` (medida inicial)
com o código atual. Diferenças dentro do ruído; nada foi otimizado.

| Medida | Inicial | Atual |
|---|---|---|
| Servidor pronto | 265 a 281 ms | 272 a 299 ms |
| Abrir Terminais | 988 a 1026 ms | 1027 a 1039 ms |
| Abrir o início no celular | 994 a 1026 ms | 1000 a 1029 ms |
| Tecla até o terminal (p95) | 3,1 a 3,4 ms | 2,9 a 3,4 ms |
| CPU do servidor parado | até 0,07 % | até 0,07 % |
| Memória do servidor | 55 a 66 MB | 62 a 67 MB |
| Pacote web no programa | 5.576 KB | 5.595 KB |

### Acessibilidade

`web/scripts/e2e-accessibility.mjs` percorre nove telas nos 20 temas, em
computador e celular, com axe, movimento reduzido e zoom de 200%. Depois das
correções X2 não há achado grave ou crítico, movimento contínuo nem rolagem
lateral. Leitor de tela e aparelho físico: NOT TESTED.

### IA real pelo chat

| Conta | Modo Seguro | Modo autônomo |
|---|---|---|
| Codex | responde (etapa 5) | REAL E2E PASS, resposta limpa |
| Claude | responde (etapa 5) | recusa antes de enviar |
| OpenCode, agy | recusam antes de enviar | recusam antes de enviar |

OpenCode e agy só funcionam pelo terminal; no chat, apenas com um modelo
servido neste computador.

### IA real pelo terminal (01/01/2027)

Nexus isolado, projeto descartável, uma conta de cada provedor, uma mensagem
curta digitada no terminal da web.

| Provedor | Resultado |
|---|---|
| Codex 0.180 | REAL E2E PASS; o Nexus avisou "Tarefa concluída" |
| agy 1.6.7 | REAL E2E PASS |
| OpenCode 2.4.6 | Quebrava ao abrir com outro OpenCode rodando no computador; corrigido com teste e depois REAL E2E PASS, com o outro ainda aberto |
| Claude 2.1.358 | REAL E2E PASS em 2 de 3 tentativas depois de confiar na pasta; em uma, o Enter virou quebra de linha |

O caso do Claude não se repetiu em duas execuções com os bytes registrados: a
tela manda `\r`. Fica registrado, sem correção.

### Missão autônoma com IA real (01/01/2027)

`scripts/certify-live-mission.sh`, com Codex: os agentes criaram o arquivo e o
`npm test` passou, mas a missão parou em `BLOCKED_NEEDS_USER` nas duas
tentativas. **FAIL**: o passo de arquitetura adiantava o trabalho e o de
implementação, sem o que mudar, pedia a pessoa. Corrigido com teste que
reproduz o caso; **a missão real não foi repetida**, porque o Codex chegou ao
limite de 10 mensagens. Com agy ela é recusada antes de chamar o provedor: o
isolamento de escrita sem rede não é verificado para ele (NOT APPLICABLE).

### Teste de 8 horas

O roteiro de certificação faz chamadas reais no início e no fim. Sem mensagens
disponíveis, ele roda aqui **sem essas chamadas**: estabilidade do servidor,
uma reinicialização no meio e amostras de memória. Não vale como certificação
com provedores.

Resultado em 02/01/2027, no binário do commit `c3128ffd`:

| Medida | Resultado |
|---|---|
| Duração e reinicialização no meio | 8 horas, PASS |
| Amostras (uma por minuto) | 483 |
| Memória do servidor (RSS) | 26 a 57 MB; 28 MB na última amostra |
| Arquivos abertos | 10 a 12 |
| `panic` ou `fatal error` no registro | nenhum |

O código mudou depois desse commit. Pelo plano, o teste precisa ser repetido
no commit que receber a tag.

## Versão instalada e verificação no commit `7602d91b`

| Verificação | Resultado |
|---|---|
| CI, homologação Windows, fumaça Linux e proveniência do NEX | PASS |
| CodeQL | PASS; quatro alertas de caminho dispensados como falso positivo, com a justificativa no próprio alerta |
| Instalação local, serviço e HUD | REAL E2E PASS |
| Desktop e Nex em um GNOME isolado | REAL E2E PASS |
| Importação do Herdr e do Orca: prévia com os estados reais deste computador, montados só para leitura | REAL E2E PASS: pastas listadas nas duas ferramentas e arquivos sem alteração |
| Importação com os estados reais: listar conversas e trazer | NOT TESTED; coberto com dados inventados em `e2e-tool-import.mjs` |

### Túnel real com dois aparelhos (01/01/2027)

`web/scripts/e2e-remote-access.mjs`, com Quick Tunnel: pareamento de controle e
de leitura, app instalável na origem pública, leitor sem formulários e recusado
ao mudar algo, registro e revogação, e a saída pelo Connect quando o endereço
morre com o app aberto. REAL E2E PASS. Dois defeitos achados nesta rodada e
corrigidos com teste: o leitor via o formulário de novo projeto, e a tela de
projetos não oferecia o Connect.

### Telas novas e jornadas no commit `3112896f` (01/01/2027)

Capturas em celular, tablet e computador das telas novas, abertas uma a uma.
Defeitos achados nelas e corrigidos com teste: provedor "undefined" e códigos
internos no painel de direção; saúde da sessão em inglês; pasta do desafio fora
da tela no celular; "0 participante"; segunda opinião ausente no celular e
sugerindo quem já ia receber o pedido; papel do agente com nomes diferentes;
avisos na tela só em português.

| Verificação | Resultado |
|---|---|
| Testes do web | 2496 de 2496 |
| Jornadas no navegador | 21 de 21 roteiros; jornadas de trabalho 31 de 31 |
| Toque no celular (p95, 30 agentes) | 72 a 80 ms com a máquina livre; passa de 100 ms com carga acima de 60 |
| OpenCode real no terminal (#196) | PASS: 540 edições em três larguras, sem mensagem ao provedor |

## Triagem das issues abertas (01/01/2027)

Leitura da descrição e do último comentário. Nada foi comentado nem fechado no
GitHub: isso é decisão do dono.

| Issue | Assunto | Situação para a 1.1.0 |
|---|---|---|
| #196 | Terminal corrompido ao editar | Causa corrigida (T9) e provada com shell e Codex. Candidata a fechar |
| #216 | Gate ConPTY no Windows | Fora: a 1.1.0 é só Linux |
| #115 | Homologação em aparelho real | Bloqueia: depende do celular, do HUD e dos pacotes instalados |
| #96 | Regras de proteção no GitHub | Precisa de administrador do repositório |
| #74 | Autorização dos autores externos | Autorização confirmada; falta conferir dependências e atualizar a matriz legal |
| #100 | Central de atenção para todos os provedores | Parcial: uma regra de "Precisa de você"; `agy` e Codex (pedido de aprovação, prova real em 01/01/2027) relatam estado; os demais provedores não foram provados |
| #78 | Terminais e reconexão | Corrigido no Linux (T1 a T14); Windows e macOS não testados |
| #77 | Primeiro uso em um fluxo | Coberto pelas jornadas de primeiro uso; conferir e fechar |
| #102 | Composer, Flow e tours | Sem mudança nesta versão; certificação visual pendente |
| #83 | Navegador com MCP e assumir o controle | REAL E2E PASS com Codex e OpenCode reais (01/01/2027): abrir, inspecionar, pedir a pessoa, devolver e responder com o título. Controle exclusivo e revogação: testes automatizados, sem prova com dois clientes reais |
| #27 | Contrato completo do Agent Workspace | Sem frase ausente; ver `CONTRACT_1.1.0.md` |
| #232, #176 | Fronteira Nexus × Maestro | Depois de migrada, a memória local não decide; demais itens adiados |
| #235, #237 a #242 | Extração para o IAPro SDK | Fora da 1.1.0 |
| #244, #245 | SDK e Git Manager | Fora da 1.1.0 |
| #246 | Nexus Connect persistente | Depende do repositório do SDK; fora da 1.1.0 |
