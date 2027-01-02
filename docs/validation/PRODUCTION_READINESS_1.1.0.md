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

Commits sobre `a4f1e4ba`, na `release/v1.0.0`. A validação foi feita antes da última atualização da base, que só trouxe capturas: o código é idêntico.

| Prioridade | Problema | Correção | Prova |
|---|---|---|---|
| P1 | Reiniciar o serviço encerrava as sessões abertas | `1d461e07` | Teste do arquivo do serviço e da atualização de um já instalado |
| P1 | Conta Claude com limite esgotado era escolhida | `e8310a89` | Teste com a leitura real |
| P1 | Consulta de uso recusada pela Anthropic virava "conta esgotada" e podia trocar a conta de um agente | `e7a6bc54` | SIMULADO: resposta 429 |
| P1 | Missão isolada alcançava sockets e credenciais da máquina | `e8dc0d4d` | REAL no Linux: o teste falha sem a correção; seis ferramentas abrem na área isolada |
| P1 | Banco que não abria parecia instalação nova | `3c57199f` | Testes e tela em três tamanhos |
| P1 | Flow: pausar uma etapa não deixava refazê-la | `d7e67c22`, `992720b6` | REAL com agente falso: pausar, refazer, concluir |
| P1 | Flow: etapa que não mudou nada era dada como verificada | `d7e67c22`, `992720b6` | REAL com agente falso |
| P1 | Flow: o mesmo plano rodava duas vezes | `d7e67c22` | REAL: um início aceito, o outro recusado |
| P1 | Flow: nada dizia que o código pronto ainda não estava no projeto | `d7e67c22`, `992720b6` | REAL: o comando mostrado foi executado e trouxe o arquivo |
| P2 | Plano sumia depois de cancelar a execução | `d7e67c22` | REAL |
| P2 | Texto do Composer se perdia ao recarregar | `5c50f1ca` | REAL |
| P2 | Prévia dizia "Pronta" e a execução recusava | `5c50f1ca` | REAL |
| P2 | `nexus update` tinha 30 segundos para baixar tudo e não podia ser desfeito | `e38b5d35` | REAL: reversão executada no binário; o download novo não foi medido na rede |
| P2 | Desinstalador deixava o serviço e apagava comandos `ai` e `maestro` de terceiros | `e38b5d35` | REAL em pasta isolada no Linux; Windows só pelo teste em PowerShell |
| P2 | Manifesto de atualização valia 30 dias | `e38b5d35` | Vale só para as próximas assinaturas; ver dependências externas |
| P2 | Escolha manual de conta recusada por leitura antiga; avisos de cota repetidos ou com "0%" falso; tokens na conta errada | `e7a6bc54` | Testes |
| P2 | Qualquer pessoa com o endereço cancelava os convites de pareamento; token do túnel chegava aos agentes | `ce284661` | Testes |

## Corrigido depois das revisões independentes

Quem revisou não escreveu o código. Cada rodada examinou só o que mudou desde a
anterior e reproduziu os defeitos em programa ou teste.

| Rodada | Prioridade | Problema encontrado nas próprias correções | Correção |
|---|---|---|---|
| 1 | P1 | Refazer uma etapa perdia o trabalho das anteriores ou o já feito nela | `47665a82` |
| 1 | P1 | Credencial renovada durante a missão voltava a ficar visível | `93f16d75` |
| 1 | P1 | O comando de entrega trazia sobras de verificação e falhava com projeto em subpasta | `15b791a1` |
| 1 | P2 | Um novo bloqueio do provedor não avisava; segunda atualização sem cópia do banco; reversão anunciada como falha | `a3d9367e`, `fa485005`, `366d2ae7` |
| 2 | P1 | O comando de entrega terminava sem erro e deixava trabalho verificado para trás | `e90beb7f` |
| 2 | P1 | Soquete em subpasta de um provedor ficava ao alcance da missão | `50b944f0` |
| 2 | P2 | Soquete recém-criado e home de outra conta ao alcance da missão | `50b944f0` |
| 2 | P2 | Atualização que falhava várias vezes apagava a cópia original do banco | `dd9888dd` |
| 2 | P3 | Aviso de cota repetido perto de zero | `a5a7ebec` |
| 3 | P1 | Um soquete novo reabria os antigos da mesma pasta | `d5520f42` |
| 3 | P2 | Com `~/.claude` como projeto, a credencial de outro provedor ficava menos protegida | `d5520f42` |
| 3 | P2 | A cópia de uma atualização antiga que falhou era indicada no lugar da recente | `47773dfe` |
| 3 | P3 | Programa em ambiente Python ou com `.npmrc` próprio não abria na área isolada; segundo bloqueio sem aviso em conta sem janelas | `d5520f42`, `28622c78` |
| 4 | P1 | Só na junção com a outra frente: o Chat Seguro com Claude ficaria sem encontrar o endereço do modelo | `468b61e8` |
| 4 | P1 | Cópias inteiras de `.claude.json` em `~/.claude/backups` eram legíveis por qualquer missão. Já existia | `b2670fe5` |
| 4 | P2 | Provedor ligado por atalho para dentro do projeto deixava a credencial visível. Já existia | `b2670fe5` |
| 4 | P2 | Soquete que sumia durante a abertura derrubava a consulta ou deixava um arquivo vazio no projeto; pasta temporária só de leitura; projeto atrás de atalho não abria | `31c58929`, `6d8e8aa0` |
| 4 | P2 | A cópia do banco indicada continuava antiga com duas atualizações na mesma hora | `64f9968a` |
| 4 | P3 | Segundo bloqueio sem aviso no formato real do serviço; decisão aberta por versão anterior sem "Refazer"; motivo em inglês no Início | `5986c103`, `15f4c1ba` |

Também: o Nex passou a usar o mesmo limite de cota do resto do Nexus
(`96295385`), os títulos das etapas montadas por equipe são traduzidos e a tela
avisa quando um rascunho de etapa é descartado (`15b791a1`).

## Aberto

| ID | Prioridade | Problema | Situação |
|---|---|---|---|
| P-01 | P2 | Cerca de 40 roteiros de navegador ficam fora do CI e envelhecem sem aviso | Levantamento aqui; mudança no CI com a outra frente |
| P-04 | P2 | Um projeto com `.git/config` hostil pode definir filtros do Git que executam comandos ao ler o estado. Não vem de um clone, só de uma pasta copiada com `.git` | Parte da leitura é feita no IAPro-SDK e precisa mudar lá |
| P-05 | P2 | `nexus update` troca só o programa de terminal | O comando avisa quais programas ficaram na outra versão |
| P-06 | P2 | No macOS a área isolada das missões não recebeu a proteção nova | Precisa de um Mac para provar |
| P-09 | P3 | Cookie de sessão sem `Secure` e regras de conteúdo mais amplas que o necessário em endereço local | Aberto |
| P-10 | Suspeita | Processo filho de um agente seguiu vivo após cancelar. Visto uma vez, não repetiu em 22 tentativas | Com a outra frente (`host.go`) |
| P-11 | P3 | Um arquivo solto na home, como `.claude.json`, volta a ficar visível para a missão se for trocado durante ela | Cobrir a home inteira custaria cerca de 5 s por início |
| P-12 | P3 | Se o serviço cair, o processo do túnel pode continuar aberto | Corrigido no Linux: o sistema encerra o túnel quando o servidor morre (o teste falha sem a correção). Windows e macOS seguem como antes |
| P-13 | P3 | Uma missão em somente leitura no terminal não inicia, com erro visível, se um soquete sumir enquanto ela abre. Em missão que escreve, o arquivo vazio deixado no lugar só é apagado quando ela termina | Consultas tentam de novo sozinhas; no resto, basta iniciar outra vez |
| P-16 | P3 | Títulos das etapas montadas por equipe seguem o idioma configurado no Nexus, não a troca feita só no navegador | Aberto |
| P-17 | P3 | Reiniciar o Nexus interrompe a etapa da missão em andamento; as sessões de terminal continuam | A tela explica e oferece refazer |
| P-15 | P3 | O toque em filtros passa de 100 ms com a máquina carregada (88 a 264 ms) | Sem regressão: em CPU, 1.445 ms contra 1.662 ms na versão do GitHub, média de cinco rodadas alternadas. Repetir em máquina livre |
| P-14 | Decisão do dono | O manifesto novo vale 365 dias: evita a expiração, mas uma cópia antiga poderia esconder uma atualização por mais tempo | Aberto |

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
- **01/01/2027, fechamento.** Junção com a outra frente em `6d8e8aa0` e quarta
  rodada de revisão, com três revisores.

## Validação do código final

Executada em `6d8e8aa0`; depois dele só há documentação e capturas.

| Verificação | Resultado |
|---|---|
| Testes Go | 842 de missões passaram e 2 não se aplicam; os outros 82 pacotes com testes passaram |
| Testes da interface | 2.424 passaram |
| Estilo, tipos, formatação e orçamento de tamanho | Passaram; 1 aviso antigo |
| Janela nativa (`internal/desktop`, `cmd/nexus-hud`) | Passou |
| Roteiros de navegador | 11 executados neste commit e cerca de 35 no anterior à última junção: passaram, exceto o limite de toque (P-15) |
| Codex, Claude, Gemini e OpenCode na área isolada | Abrem; só `--version`, sem conversar com o modelo |

### Depois do envio

- `0a3b2295` foi reprovado no lint do Go, no Linux (6 apontamentos) e no Windows
  (7), sem defeito de funcionamento. O lint não tinha sido rodado antes do envio.
- `b5b15be1` corrigiu os apontamentos e um teste com caminho de Linux que falharia
  no Windows. **CI completo e homologação automática no Windows passaram nesse
  commit.** A certificação nativa em Windows e macOS não faz parte dessa execução.
- Com detector de corrida, `internal/nexus`, `web`, `store` e os demais pacotes
  alterados não mostraram corrida de dados. Nesta máquina sobrecarregada, um teste
  com limite de tempo estourou igual na versão anterior, com o mesmo gasto de CPU.

## Veredito

**GO CONDICIONAL.** Nenhum defeito P0 ou P1 conhecido. Não é GO porque faltam as
validações de "Dependências externas", que só o dono pode fazer ou autorizar.
`RELEASE_READINESS.json` continua bloqueado, e nada foi publicado.
