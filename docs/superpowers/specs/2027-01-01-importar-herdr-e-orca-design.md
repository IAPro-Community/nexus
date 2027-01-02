# Trazer pastas e conversas do Herdr e do Orca

Situação: aprovado pelo dono em 01/01/2027.

Pedido do dono em 01/01/2027: importar de outras ferramentas, com Herdr e Orca
primeiro. Decisões dele: cópia única com prévia, sem senhas nem logins, e
**pastas e conversas** (não só pastas, nem abas e divisões de tela).

## Hoje

- O Herdr guarda os espaços em `herdr-core/default/docs.json`. Cada espaço tem
  nome, pasta e abas. Não guarda qual conversa estava em cada aba.
- O Orca guarda os repositórios em `profiles/*/profile-state.db` (SQLite), nos
  domínios `repos` e `folderWorkspaces`. O mesmo banco tem configurações e
  sessões, que não interessam. O comando `orca-ide repo list` só responde com o
  Orca aberto.
- Medido na máquina do dono: 8 pastas no Herdr e 11 no Orca; só 3 ainda não são
  projetos. 18 dos 24 terminais vivos do Herdr já rodam agentes pelo `nexus`. O
  ganho está em ver e continuar conversas, mais do que nas pastas.
- O Nexus já lista conversas antigas por pasta (`internal/conversation`), mas só
  na interface de terminal. A lista completa levou de 11 a 16 s com a máquina
  carregada.
- `claude.OpenConversations` diz quais conversas do Claude estão abertas, mas só
  nas contas do Nexus; não olha o login do computador.
- A troca de conta do agente digitado já sabe se uma conta pode continuar uma
  conversa (`carriesConversation`) e já monta o comando.

## Objetivos

1. Ver numa tela só as pastas do Herdr e do Orca e as conversas de cada uma.
2. Marcar o que interessa e continuar as conversas em terminais do Nexus.
3. Não alterar nada no Herdr nem no Orca.

## O que seria um fracasso

- Dois agentes escrevendo na mesma conversa.
- Ler ou copiar senha, chave, token ou login da outra ferramenta.
- Um agente começar a trabalhar sozinho, ou dezenas de terminais abrirem juntos.
- Importar pela metade sem dizer.

## Caminhos considerados

| Caminho | A favor | Contra |
| --- | --- | --- |
| Só pastas | Simples | Três pastas novas; não resolve as conversas |
| **Pastas e conversas** (escolhido pelo dono) | Entrega o que falta e reaproveita a retomada existente | A conversa é achada pela pasta, não pela aba |
| Também abas e divisões de tela | Mais parecido com o original | Formato interno muda sem aviso; abre terminais demais |

Para ler os dados, a escolha técnica é abrir os arquivos só para leitura. Pedir
às ferramentas exigiria que estivessem abertas.

## Desenho

### 1. Tela

"Trazer de outra ferramenta" fica ao lado da busca de projetos, em Adicionar
projeto e na tela de projetos. Aparece quando há dados de Herdr ou Orca.

```
Trazer de outra ferramenta        [Herdr] [Orca]

☑ loja-web        nova pasta
   ☑ Claude · "Corrigir login"      ontem     conta: trabalho ▾
   ☐ Codex  · "Testes do carrinho"  aberta em outro lugar: feche lá primeiro
☐ api             já está no Nexus
   ☐ Claude · "Migrar banco"        3 dias    conta: pessoal ▾

                    [Cancelar]  [Trazer 2 itens]
```

- As pastas aparecem logo. As conversas de cada pasta chegam depois, com
  indicação de carregamento, e dá para trazer as pastas sem esperar.
- Nada de conversa vem marcado. Vem marcada só a pasta que é repositório Git,
  ainda não é projeto e não é a pasta pessoal.
- Uma cópia de trabalho (worktree) aparece com o nome do projeto de origem e
  desmarcada.
- Pasta que não existe mais ou está em outra máquina aparece sem opção de
  marcar, com o motivo.
- Por pasta aparecem as 10 conversas mais recentes de Claude e Codex iniciadas
  por uma pessoa, com "ver mais".

### 2. Leitura da outra ferramenta

- **Herdr:** só `docs.json`, campos `spaces[].name` e `spaces[].folder`.
- **Orca:** só os domínios `repos` e `folderWorkspaces`, campos de nome e
  caminho, de cada pasta `~/.config/orca*` com perfil. A consulta pede esses
  domínios pelo nome; os demais nunca são carregados.
- O banco do Orca abre em `mode=ro`. Com o Orca fechado e sem `-wal`, abre com
  `immutable=1`, para não criar arquivos ao lado. Se houver `-wal` sem `-shm`, o
  Nexus pede para abrir o Orca uma vez.
- Formato desconhecido, arquivo ilegível ou maior que o limite: a ferramenta
  aparece com "não consegui ler esta versão" e nada dela é importado.
- Nomes e caminhos de fora são dados: têm tamanho limitado, são mostrados como
  texto e passam pela mesma validação de pastas de sistema dos projetos.

### 3. Conversas

- São as conversas que já existem no histórico de Claude e Codex para aquela
  pasta, nas contas do Nexus e no login do computador, venham ou não do Herdr ou
  do Orca. A tela diz "conversas nesta pasta", sem afirmar a origem.
- A conta sugerida é a que já tem a conversa. Se ela é do login do computador,
  sugere a conta do Nexus equivalente ou a primeira que pode continuá-la. Conta
  que não pode não é oferecida.
- **Aberta em outro lugar:** para o Claude, o registro de sessões vivas das
  contas do Nexus e também o do login do computador; para o Codex, as travas de
  conversa. Aberta ou sem certeza, não pode ser marcada. O serviço de fundo do
  Codex também conta como aberta.
- A verificação é refeita no momento de abrir, não só na prévia.

### 4. Trazer

1. Cria os projetos marcados. Quem já é projeto é reaproveitado; marcar só a
   conversa de uma pasta nova também cria o projeto.
2. Abre um terminal do projeto por conversa e digita nele uma vez
   `nexus claude:conta --resume ID` ou o equivalente do Codex. O comando não fica
   guardado como comando inicial, para não repetir a conversa ao restaurar.
3. Uma conversa por vez, no máximo 5 por importação. O agente abre parado, sem
   nenhuma mensagem enviada.
4. Cada item termina com resultado próprio: trazido, já existia ou o motivo da
   recusa. Falha em um não desfaz os outros nem é escondida.

Repetir a importação não duplica projetos. Desfazer é remover o projeto do Nexus
ou fechar o terminal; a conversa continua onde estava.

### 5. Limites de acesso

- Mesma regra da busca de pastas: só no próprio computador, nunca pelo túnel ou
  link remoto, e não para quem só visualiza. No celular, a tela explica isso.
- Os registros do Nexus não guardam nomes de pastas, títulos nem IDs lidos.
- Linux primeiro. Sem a verificação de conversa aberta (Windows e macOS), traz
  só pastas.

### 6. Verificação

- Testes Go com arquivos de exemplo inventados: formatos válidos, desconhecidos,
  grandes e corrompidos; domínios com segredos falsos que nunca podem aparecer
  na resposta; pasta do Orca idêntica antes e depois; conversa aberta no login do
  computador; conversa que abre entre a prévia e o clique.
- Testes Web da seleção, do carregamento, dos motivos e do resultado por item.
- Roteiro de navegador com Herdr, Orca e agentes de mentira, com capturas em
  celular, tablet e computador. Textos em PT-BR, EN e ES e anúncio no catálogo.
- Uso real nesta máquina: prévia com os dados do dono, sem importar por ele.

## Fora deste desenho

Abas e divisões de tela; Antigravity, OMP e outros agentes; Claude Squad;
sincronização contínua; automações, bots e configurações do Orca; fechar
terminais no Herdr ou no Orca; lista geral de conversas antigas na tela.

## Escolhas minhas, para o dono conferir

- Conversas vêm desmarcadas e são no máximo 5 por vez.
- Sem certeza de que a conversa está fechada, ela não pode ser trazida.
- Worktrees vêm desmarcadas.
- As conversas são as da pasta, inclusive as que nunca passaram por Herdr ou Orca.
