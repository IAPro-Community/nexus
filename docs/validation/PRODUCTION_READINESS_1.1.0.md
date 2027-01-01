# Prontidão para produção da 1.1.0

Iniciada em 01/01/2027 sobre `91ab0a40`. Documento vivo: quem retomar a missão
começa por aqui. Complementa, sem repetir, a
[auditoria de produto](PRODUCT_AUDIT_1.1.0.md) e o
[estado da release](../release-status.md).

## Missão

Levar o Nexus a um estado comprovado de produção, em ciclos de pesquisar,
auditar, planejar, implementar, testar, revisar e corrigir. O dono pediu
autonomia técnica. Continuam dependendo dele: envio para o GitHub, publicação
de versão, instalação na máquina dele e decisões de negócio.

## Divisão de trabalho

| Área | Onde é registrada |
|---|---|
| Terminal, chat, respostas a perguntas, áudio, celular, Connect, limite único de cota, CI e roteiros, certificação, paleta e telas antigas | `PRODUCT_AUDIT_1.1.0.md` |
| Nex e janela nativa, primeiro uso, contas e provedores, Composer e Flow (sem fundir os dois), instalação e atualização, segurança do servidor, acessibilidade no computador | este arquivo |

## Critérios de aceite

Um item só é "corrigido" com um teste que falhava e passou a passar, ou com a
jornada executada no programa construído. Marcas: `REAL` (programa, processos e
Git verdadeiros), `SIMULADO` (provedor, rede ou aparelho falsos), `ABERTO`,
`EXTERNO` (depende do dono, de aparelho ou de conta).

O veredito segue estes limites:

- **GO** exige os critérios do contrato em `release-status.md`, inclusive
  aparelhos reais e aceite humano. Não pode ser dado só por teste automático.
- **GO CONDICIONAL** exige nenhum defeito P0 ou P1 conhecido e a lista das
  validações externas que faltam.
- **NO-GO** enquanto houver P0 ou P1 aberto.

## Linha de base em 01/01/2027

| Verificação | Resultado em `91ab0a40` |
|---|---|
| CI completo e homologação automática no Windows | Passou |
| Testes do servidor web com detector de corrida | 718 passaram |
| Testes da interface | 2.311 passaram |
| Roteiros de navegador que rodam no CI | Passaram |
| Roteiros de navegador fora do CI | Em levantamento; cerca de 40 nunca são executados pelo CI |

## Corrigido neste ciclo

Commits locais sobre `50f3a678`, ainda sem envio ao GitHub.

| Prioridade | Problema | Correção | Prova |
|---|---|---|---|
| P1 | Reiniciar o serviço encerrava as sessões abertas | `bfc8f973` | Teste do arquivo do serviço e da atualização de um já instalado |
| P1 | Conta Claude com limite esgotado era escolhida | `a609b52f` | Teste com a leitura real |
| P1 | Consulta de uso recusada pela Anthropic virava "conta esgotada" e podia trocar a conta de um agente | `7cc11e57` | SIMULADO: resposta 429 |
| P1 | Missão isolada alcançava sockets e credenciais da máquina | `29425b32` | REAL no Linux: o teste falha sem a correção; seis ferramentas abrem na área isolada |
| P1 | Banco que não abria parecia instalação nova | `2c712624` | Testes e tela em três tamanhos |
| P1 | Flow: pausar uma etapa não deixava refazê-la | `82b09a7b`, `8e1a75d3` | REAL com agente falso: pausar, refazer, concluir |
| P1 | Flow: etapa que não mudou nada era dada como verificada | `82b09a7b`, `8e1a75d3` | REAL com agente falso |
| P1 | Flow: o mesmo plano rodava duas vezes | `82b09a7b` | REAL: um início aceito, o outro recusado |
| P1 | Flow: nada dizia que o código pronto ainda não estava no projeto | `82b09a7b`, `8e1a75d3` | REAL: o comando mostrado foi executado e trouxe o arquivo |
| P2 | Plano sumia depois de cancelar a execução | `82b09a7b` | REAL |
| P2 | Texto do Composer se perdia ao recarregar | `1064c965` | REAL |
| P2 | Prévia dizia "Pronta" e a execução recusava | `1064c965` | REAL |
| P2 | `nexus update` tinha 30 segundos para baixar tudo e não podia ser desfeito | `8b1e7e61` | REAL: reversão executada no binário; o download novo não foi medido na rede |
| P2 | Desinstalador deixava o serviço e apagava comandos `ai` e `maestro` de terceiros | `8b1e7e61` | REAL em pasta isolada no Linux; Windows só pelo teste em PowerShell |
| P2 | Manifesto de atualização valia 30 dias | `8b1e7e61` | Vale só para as próximas assinaturas; ver dependências externas |
| P2 | Escolha manual de conta recusada por leitura antiga; avisos de cota repetidos ou com "0%" falso; tokens na conta errada | `7cc11e57` | Testes |
| P2 | Qualquer pessoa com o endereço cancelava os convites de pareamento; token do túnel chegava aos agentes | `8d0ab36f` | Testes |

## Aberto

| ID | Prioridade | Problema | Situação |
|---|---|---|---|
| P-01 | P2 | Cerca de 40 roteiros de navegador ficam fora do CI e envelhecem sem aviso | Levantamento aqui; mudança no CI com a outra frente |
| P-03 | P2 | O Nex usa cinco cortes próprios de cota (15, 15, 20, 25 e 50) | Espera o limite único (`near_limit.go`) chegar ao remoto |
| P-04 | P2 | Um projeto com `.git/config` hostil pode definir filtros do Git que executam comandos ao ler o estado. Não vem de um clone, só de uma pasta copiada com `.git` | Parte da leitura é feita no IAPro-SDK e precisa mudar lá |
| P-05 | P2 | `nexus update` troca só o programa de terminal | O comando avisa quais programas ficaram na outra versão |
| P-06 | P2 | No macOS a área isolada das missões não recebeu a proteção nova | Precisa de um Mac para provar |
| P-07 | P3 | Títulos das etapas montadas por equipe saem em inglês | Aberto |
| P-08 | P3 | Edição de etapa pode sumir sem aviso quando o plano muda em outra tela | Aberto |
| P-09 | P3 | Cookie de sessão sem `Secure` e regras de conteúdo mais amplas que o necessário em endereço local | Aberto |
| P-10 | Suspeita | Processo filho de um agente seguiu vivo após cancelar. Visto uma vez, não repetiu em 22 tentativas | Com a outra frente (`host.go`) |

## Dependências externas

- Uso do Nex na tela real, com monitor conectado.
- Visual em Windows e macOS; celulares Android e iPhone físicos.
- Jornadas com provedor de IA real, que consomem a conta do dono.
- Teste de estabilidade de 8 horas no commit final.
- Aceite do dono no commit exato e assinatura dos pacotes.
- **Até 10/01/2027, aproximadamente:** assinar de novo o manifesto do canal
  estável (v1.0.1). Ele vence em 30 dias, e depois disso toda instalação estável
  deixa de verificar atualizações. Exige a chave do dono.

## Diário

- **01/01/2027.** Divisão combinada com a auditoria em andamento. Quatro
  revisões independentes iniciadas (segurança, contas e cota, instalação,
  Composer e Flow) e execução de todos os roteiros de navegador.
