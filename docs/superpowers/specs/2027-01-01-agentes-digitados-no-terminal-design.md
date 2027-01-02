# Agentes digitados em um terminal do Nexus

Situação: aprovado pelo dono em 01/01/2027.

Pedido do dono em 01/01/2027: chamar `claude` dentro de um terminal do Nexus deve
criar o vínculo sozinho. Decisão dele no mesmo dia: **manter o login de hoje e
oferecer a troca**. A importação de outras ferramentas terá um desenho próprio.

## Hoje

- O vínculo só existe com `nexus claude`: o comando registra uma sessão própria,
  com o rótulo `nexus.opened_in` apontando para o terminal do projeto.
- Com `claude` puro, o terminal continua sendo só um shell. Os detectores de
  atenção ignoram shells (`isShellProvider`), exceto questionários do AGY.
- Claude e Codex sabem informar "trabalhando", "esperando você" e "terminei" por
  um sinal próprio do terminal (OSC 7501). Ao menos o Claude pergunta antes se o
  terminal entende o sinal. O Nexus responde nas sessões dele, mas não em shells
  (`answerStatusProbe`).
- Já há leitura segura da conversa de um processo no Linux
  (`driver/session_proof_linux.go`), para Claude e Codex.
- O histórico do Claude é ligado entre as contas do Nexus e a pasta do
  computador. O do Codex é copiado para a conta ao retomar por ID.

## Objetivos

1. Digitar `claude` ou `codex` num terminal de projeto basta para o Nexus
   mostrar o agente, o projeto e o estado, e avisar quando ele precisa da pessoa.
2. O comando, o login, as opções e os arquivos de configuração ficam intactos.
3. Um clique continua a mesma conversa com uma conta do Nexus, no mesmo terminal.

## O que seria um fracasso

- Trocar de conta sem a pessoa pedir.
- O agente deixar de abrir, ou abrir mais devagar, por causa do Nexus.
- Aviso de agente aberto fora do Nexus.
- Dois processos escrevendo na mesma conversa.

## Caminhos considerados

| Caminho | A favor | Contra |
| --- | --- | --- |
| **Olhar o processo do terminal e ouvir o sinal do próprio agente** (escolhido) | Não altera nada da pessoa; aproveita o que já existe | Depende do sistema operacional; começa pelo Linux |
| Instalar ganchos na configuração do agente | Estado detalhado | Escreve na configuração pessoal e vale também fora do Nexus |
| Pôr um `claude` do Nexus na frente do verdadeiro | Controle total | É a opção recusada: se o Nexus falhar, o comando falha |

O dono escolheu o comportamento. O mecanismo é escolha técnica deste desenho.

## Desenho

### 1. Reconhecer

- O `SessionHost` de um shell com projeto verifica o grupo de processos em
  primeiro plano do terminal. Reconhece `claude` e `codex` interativos pelo
  executável, inclusive quando iniciados por `node`.
- Verifica em dois momentos: quando chega a pergunta do OSC 7501 e a cada 2 s.
  A leitura é só de `/proc` e não entra no caminho da digitação.
- O agente é identificado por PID e horário de início, para não confundir um
  processo novo com um antigo.
- Do ambiente do processo são lidas apenas `HOME`, `CLAUDE_CONFIG_DIR` e
  `CODEX_HOME`, para saber de qual pasta vem o login. Nada disso é gravado,
  registrado em log ou enviado à tela.
- `nexus claude` continua como hoje e não é contado duas vezes.

### 2. Guardar

`RuntimeSession` do terminal ganha um campo opcional `foreground_agent`:
`provider_id`, `provider_session_id` (quando provado), `started_at` e
`login` (`computer` ou `nexus`). Não é criada uma segunda sessão nem um agente
permanente. O campo e a atenção pendente são limpos quando o agente termina, e o
terminal volta a ser um shell comum.

### 3. Estado e avisos

- Com um agente reconhecido em primeiro plano, o host responde à pergunta do
  OSC 7501 e aceita apenas sinais desse agente. Sem agente, não responde.
- A tela, o Nex e o push usam a regra única `NeedsYou()`, sem regra paralela.
- O nome nos avisos passa a ser o do agente ("Claude em Loja"), não "shell".
- Não há adivinhação pelo texto da tela para estes agentes. Uma versão que não
  emite o sinal aparece com o nome do agente e sem estado.

### 4. Mostrar e oferecer

No cabeçalho do terminal e na linha dele em Sessões:

    Loja · Terminal 2    Claude · login deste computador    [Usar conta do Nexus]

Sem janela automática e sem repetir convite. O botão não aparece se o agente já
usa uma conta do Nexus ou se não há conta conectada daquele serviço.

### 5. Trocar

O botão abre uma confirmação com a conta sugerida (a seleção atual do Nexus), a
lista das outras e o comando que será executado. Ao confirmar:

1. Confere que a conversa está provada, que o agente está entre respostas e que
   não há texto não enviado. Se não, explica o motivo e não muda nada.
2. Confere que a conta escolhida está conectada e consegue abrir a conversa. O
   preparo do histórico usa o mesmo código de `nexus claude` e `nexus codex`.
3. Pede ao agente para encerrar (SIGTERM) e espera até 10 s. Nunca força. Se ele
   não sair, a troca é cancelada e ele segue aberto.
4. Com o shell de volta ao primeiro plano, digita no mesmo terminal
   `nexus claude:<conta> --resume <id>` (ou o equivalente do Codex).

- O modo de permissão e o modelo da chamada original são mantidos e aparecem na
  confirmação. O texto inicial da chamada nunca é reenviado.
- Conta e ID são validados antes de ir para o terminal.
- Se o comando novo falhar, o terminal mostra o erro e a tela oferece o comando
  para voltar ao login de antes. A conversa continua salva.
- Se a conta do Nexus for a mesma do computador, a lista diz isso.
- A rota exige sessão autenticada, CSRF e vínculo do terminal com o projeto,
  como as demais ações de terminal. A troca nunca é automática.

## Limites da primeira versão

- **Só Linux.** macOS e Windows continuam como hoje, e a documentação diz isso.
- **Só Claude e Codex**, os dois cuja conversa o Nexus consegue provar.
- Não reconhece agentes dentro de `tmux`, `ssh` ou contêiner aberto no terminal.
- Chamadas sem interação (`claude -p`, `codex exec`) são ignoradas.
- Terminais já abertos na atualização só ganham isto ao serem reabertos, porque
  o processo que os mantém é o da versão antiga.

## Fora deste trabalho

Importação do Herdr, Orca e outros; troca automática ao atingir o limite;
agentes abertos fora do Nexus.

## Verificação

- **Testes antes do código:** reconhecimento (direto, via `node`, sem interação,
  `nexus claude`, PID reutilizado); resposta ao sinal só com agente em primeiro
  plano; sinal de outro programa ignorado; limpeza ao sair; aviso com o nome
  certo; agente externo silencioso; valores de ambiente fora de logs e da API.
- **Troca:** agente ocupado, texto pendente, conversa não provada, conta
  desconectada, agente que não encerra, comando novo que falha.
- **Roteiro de navegador** com agentes simulados, teclado, celular e os três
  idiomas. Capturas em celular, tablet e desktop.
- **Uso real** com Claude e Codex em dados temporários, sem tocar nas sessões
  abertas do dono.
- Atualizar `featureAnnouncements.ts`, `docs/product/terminals.md` e
  `docs/product/remote-access.md`. Rodar `make quality` e `make web-verify`.

## Etapas

1. Reconhecer, guardar e limpar.
2. Estado e avisos.
3. Tela.
4. Troca de conta.

Cada etapa é um commit próprio e utilizável. Até a etapa 3, não há botão de troca.
