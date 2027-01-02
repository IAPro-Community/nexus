# Desenvolver pelo celular com o Nexus

O cenário principal é receber um aviso, decidir se o agente pode avançar,
conferir um diff e pedir uma correção. O host executa o trabalho e o celular
permite participar mesmo longe da mesa. Para uma mudança pontual, o usuário
pode descrever a alteração no arquivo em revisão ou usar diretamente o
terminal. Um editor de projeto completo também exigiria navegação, controle
de alterações concorrentes, recuperação de gravação e experiência com
teclado físico. Vale medir a demanda por edição direta antes de investir.

## Revisão independente

O Claude foi consultado com o CLI Nexus, em uma sessão limitada a um parecer
textual. O prompt descreveu capacidades já verificadas, sem enviar código,
foto da conversa ou dados da instância. A resposta completa e o prompt estão
no artefato local identificado abaixo. As frequências e os ganhos propostos
são hipóteses.

O [GitHub Mobile](https://docs.github.com/en/get-started/using-github/github-mobile)
é uma referência de triagem, revisão e edição pontual. O [Blink Shell](https://docs.blink.sh/)
mostra como atalhos de terminal complementam o teclado do aparelho. O
[Mosh](https://github.com/mobile-shell/mosh) dá uma referência de continuidade
em rede móvel. O teste do Nexus deve verificar reconexão e devolução do
controle no transporte atual.

## Melhorias em ordem

| Ordem | Mudança | Evidência de sucesso |
| --- | --- | --- |
| 1 | Mostrar **Pedir ajuste neste arquivo** antes do diff e explicitar o agente. Conservar rascunhos por destino e arquivo enquanto a revisão está aberta. O servidor valida o diretório do agente e uma pasta ausente não abre o diff da pasta principal. | Escolher destinatário não dispara pedido. Trocar o destinatário não leva o rascunho junto. A requisição só sai com ação explícita e contém o arquivo revisado. |
| 2 | Exibir, junto ao diff, o último resultado de testes obtido de uma fonte estruturada e associado à revisão do código. Onde faltar evidência, mostrar esse estado. | Diferenciar teste aprovado, falha, execução pendente e evidência ausente ou de outro commit. Um agente em estado Concluído não implica testes aprovados. |
| 3 | Conservar contexto ao perder a rede e facilitar a retomada no computador. | Mudar de Wi-Fi para rede móvel preserva a sessão, volta a observar sem retransmitir entrada e permite retomar a revisão. |

## Piloto

Pedir a desenvolvedores que abram um aviso, localizem o arquivo, descrevam
um ajuste e retomem no computador após uma interrupção. Repetir em iOS e
Android reais, com teclado virtual e Bluetooth, ditado e troca de rede.
Medir toques, tempo até a primeira resposta ou correção, pedidos repetidos
e uso do terminal como alternativa. Qualquer envio ao agente errado,
duplicação ou perda de rascunho bloqueia o piloto da jornada afetada.
Começar com observação do teste. Uma instrumentação posterior deve guardar
somente contagens e tempos, excluindo texto, código, nomes e caminhos.

A primeira melhoria está na worktree da release. O E2E móvel passou com a [revisão de arquivo e o pedido de ajuste](pedir-ajuste.png). A segunda melhoria (**verificação estruturada ligada à revisão**) também está implementada localmente em `handlers_git_verification.go` e `PhoneDiffReview.tsx` (distinguindo `passed`, `failed`, `pending`, `stale` e `missing`, incluindo `GlobalVerifications`, árvore limpa/HEAD e deduplicação por escopo de pacote/global), validada por `TestProjectGitDiffVerification` **12/12 (-race)** e `PhoneDiffReview.test.tsx`. A terceira melhoria e os testes em aparelhos físicos/rede móvel real seguem pendentes de homologação externa.

Artefato local do parecer: .omx/artifacts/claude-mobile-development-20261224T175933Z.md
