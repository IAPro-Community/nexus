# Continuidade do trabalho no Nexus

24 de dezembro de 2026 · Linux amd64 · `release/v1.0.0` · aplicação `f7d597d6`

**Recomendo investir em um piloto local de retomada de trabalho e suspender a expansão da orquestração até provar o benefício.** O usuário que alterna entre ferramentas de terminal precisa reconhecer o projeto e o ramo, reencontrar o processo certo e conferir o que ocorreu. A nova jornada permite começar sem configurar IA. A vantagem frente à CLI habitual ainda é uma hipótese.

| Decisão | Veredito e confiança | O que faria a decisão mudar |
|---|---|---|
| Técnica, lançamento integral | **NO-GO**, alta | Verificar distribuição e recuperação com os binários reais, contratos pendentes de Agent Workspace, plataformas prometidas e testes de produção autorizados no SHA exato. O recorte local está disponível para avaliação supervisionada. [Gates](quality.md) |
| Produto | **NEEDS VALIDATION**, alta quanto à falta de evidência | Observar retorno espontâneo, retomada correta e benefício líquido frente à ferramenta habitual. Não há dados de uso, retenção, pagamento ou adesão neste ensaio. [Experimentos](../19-validation-strategy.md) |
| Direção | **REPOSITION**, média | Priorizar continuidade verificável para desenvolvedores Linux que alternam entre sessões. Se retomada for rara ou a CLI resolver com menos esforço, concentrar em revisão ou encerrar a expansão. [Alternativas A/B/C](../12-greenfield-challenge.md) |

[Antes e depois](scorecard.md) · [Revisão independente](red-team.md) · [Decisão técnica](ADR-02.md) · [Recuperação](restore.md) · [Estado retomável](state.json) · [Reprodução](quality.md). A [auditoria original](../README.md) preserva o diagnóstico, as entrevistas propostas e os critérios das onze iniciativas. Esta atualização prevalece quanto à execução.

## Resultado para quem usa

1. **Primeiro acesso.** No [guia inicial](evidence/antes/inicio.png), avançar sem provedor levava a [contas](evidence/antes/contas.png). O [guia atual](evidence/depois/inicio.png) oferece entrada local. Enter leva o foco à pasta. Uma [pasta inválida](evidence/depois/erro.png) fica disponível para correção. Falha de consulta e [ausência de conta](evidence/depois/sessao.png) têm saídas distintas. Revalidar as instalações no guia atualiza o Hub. O diagnóstico do sistema pode terminar depois.
2. **Escolha do contexto.** Compare [ramo anterior](evidence/antes/ramo.png) e [subpasta atual](evidence/depois/ramo.png). O topo e a barra de estado usam a observação de Git, com estado desconhecido quando necessário. Em telas pequenas as três ações passam de [ícones](evidence/antes/projeto-390.png) para [rótulos a 390 px](evidence/depois/projeto-390.png) e [320 px](evidence/depois/projeto-320.png).
3. **Retorno.** O teste abre um PTY, escreve um marcador, recarrega, [retoma pela visão geral](evidence/depois/retomada.png) quando aplicável e confere [um único shell com o marcador](evidence/depois/reload.png). O caminho direto já funcionava na base. A falha de duplicação foi reproduzida na rota pela visão geral. [Acompanhamento antes](evidence/antes/agent-terminal-follow-failure.png) e [depois](evidence/depois/agent-terminal-follow.png). Ler e pausar preservam o papel de observador. Digitar exige controle.
4. **Delegação opcional.** [Composição](evidence/depois/01-composer.png), [edição](evidence/depois/02-edited.png), [revisão salva](evidence/depois/02-saved.png) e [prévia](evidence/depois/03-review.png). O navegador usou inteligência local simulada e Bridge sintético. A prévia de cinco tarefas retornou 200, o envio sem consentimento retornou 403 e a troca de orçamento invalidou a prévia. [Zero submissões, execuções ou agentes](evidence/depois/review.json). A execução externa permanece fora da promessa.

## Plano diretor atualizado

A classificação se refere ao recorte descrito. O [backlog original](../backlog/iniciativas.md) detalha dependências, esforço, alternativas, validação e reversão. As decisões seguintes incorporam os achados da implementação.

| ID e prioridade | Ação e estado | Entrega, evidência e próximo critério |
|---|---|---|
| REV-01 P0 | FIX · VALIDATED no Nexus | `148acea6` e `7eee0a2e` alinham [instalação](../../getting-started/installation.md), builds e avisos. Site externo, atualização e instalação física ainda exigem comparação com a distribuição autorizada. |
| REV-02 P0 condicional | FIX · BLOCKED para despacho real | `ab8af91c` e `41662217` implementam revisão e admissão autenticada. [ADR-02](ADR-02.md) exige reconciliação no executor antes de promover. Manter os recursos avançados opcionais. |
| REV-03 P1 | FIX · VALIDATED | `089224b2` e `8e61a094` corrigem hit target e descartam resize depois da perda de controle. [E2E de acompanhamento](../../../web/scripts/e2e-agent-terminal-follow.mjs) e testes concorrentes. Revalidar em toque físico. |
| REV-04 P1 | FIX · VALIDATED | `f430210d` e `f5df9846` compartilham [HEAD](../../../web/src/nexus/useProjectHead.ts) e reanexam o runtime selecionado. Verificar visibilidade e tempo de detecção em repositórios remotos grandes. |
| REV-05 P1 | SIMPLIFY · VALIDATED | `dd2971a2`, `f1858843` e `9acd39cc`. [Percurso](../../../web/scripts/e2e-local-first.mjs), recuperação de conta e teclado. Falta avaliar autonomia humana e leitura assistiva. |
| REV-06 P1 | VALIDATE · BLOCKED | Nenhum participante recrutado. Usar EXP-01/02 antes de investir em resumo de retomada. Não instrumentar conteúdo privado. |
| REV-07 P1 | FIX · CLOSED para os alertas medidos | `f78c1199` e `e1e24230`. Lock, inventários e varreduras [verificados](quality.md). Reabrir a cada alerta novo. |
| REV-08 P2 | REFACTOR · VALIDATED na primeira extração | `f016a489`, `8e61a094`. Fila e respostas de promoção protegidas por testes. Próxima divisão somente ao tocar o protocolo, preservando leases, replay e encerramento. |
| REV-09 P2 | ADD · BLOCKED para atualização integral | `99d5cec6`. [Store restaurado](restore.md) em bases novas. Ainda falta ensaio do atualizador com processos ativos. |
| REV-10 P3 | REMOVE e CONSOLIDATE · IMPLEMENTED | `22fe679d` elimina ciclo e experimento do pacote de produção. Rota de demonstração preservada. Novos rótulos e controles consomem margem. [Medição](quality.md) exige reavaliar antes de ampliar o bundle. |
| REV-11 P4 | DEFER · DEFERRED | Expansão remota, cobrança e suporte dependem de demanda e revogação verificável. Sem piloto conectado nesta rodada. |
| RT-01 a RT-09 | FIX · estados individuais | [Contestação e testes](red-team.md). As pendências de autoridade externa são bloqueadoras do modo avançado. |

**O que manter.** Monólito Go, SQLite, terminais locais, React, flags e a autoridade externa do Maestro. **O que rejeitar.** Segundo motor, reescrita, importação automática de credenciais, promessa multiplataforma e remoção de fluxos públicos sem evidência. A correção interna da detecção e a exposição dos rótulos das ações existentes preservam o catálogo de ações. Os fluxos materiais de sessão, terminal e Maestro estão no [catálogo compartilhado](../../../web/src/features/work/featureAnnouncements.ts). O primeiro guia já é a superfície de descoberta antes do projeto.

## Próxima decisão de investimento

**Pitch atualizado.** Retome o terminal no projeto certo, confira o ramo e decida quando conceder controle ou envolver IA. Agora é possível demonstrar isso sem contratar um provedor. [Apresentação completa](../20-product-pitch.md).

**Anti-pitch.** Uma equipe que já resolve interrupções com terminal persistente e CLI evita o custo de instalar, atualizar e confiar em outro controlador local. Os controles de consentimento são requisitos básicos. A vantagem competitiva e a sustentabilidade continuam sem comprovação. [Argumentos contrários](../21-anti-pitch.md).

**Regra de decisão.** Contar semanalmente desenvolvedores que retomam uma tarefa interrompida e aceitam o resultado com evidência, sem duplicação. Reportar também exposição a interrupções, rejeições corretas, retrabalho, falhas, esforço e custo por entrega aceita. Aplicar o [protocolo de comparação](../19-validation-strategy.md) com consentimento. Investir na alternativa B em etapas enquanto houver valor observado. Adotar A se o benefício vier só da sessão local. C depende de vantagem adicional, executor verificável e capacidade de suporte.

## 2026-12-26T05:13Z — checkpoint de implementação e validação

- Neste checkpoint, a branch `release/v1.0.0` e `origin/release/v1.0.0` estavam em `ab2a706c435996457e24df8500532e7ec74330b0`. Commits externos posteriores são registrados no fechamento abaixo; eu não fiz commit, push ou deploy.
- Claude via Nexus concluiu revisão final somente leitura; o artefato está em `.omx/artifacts/claude-superpowers-final-20261226.md`. Foram aplicadas correções de fingerprint completo, registro honesto de setup de dependências, fila de saída do terminal limitada por bytes e documentação de que desligar uma flag bloqueia novas operações imediatamente.
- `go test -p 1 -count=1 ./internal/control/web` passou em 205,477 s incluindo os testes locais de flags e notificações de conclusão. O frontend passou 10/10 gates no relatório `FRONTEND_2026-12-26T04-59-36Z.md`; esse relatório antecede a última correção de texto e deverá ser regenerado.
- O ciclo PWA passou: instalação, atualização CSS, rollback, duas abas e falha de instalação. Os testes focados de `FeatureSwitches` passaram (4/4) e Prettier passou.
- A jornada mobile cobriu listagem em 24 combinações de viewport/tema/idioma, resposta de pergunta, observação, controle de paste, missão bloqueada e terminais estreitos. O trecho de reconexão durante gravação expirou enquanto outro processo alterava scripts/componentes mobile e reconstruía `nexus`; essa execução não é evidência de falha reproduzível. Repetir o E2E após estabilizar o checkout.
- `cmd/nexus-hud` não pôde compilar o teste isolado: faltam `glib-2.0`, GTK4, WebKitGTK 6, `gio-unix-2.0` e `libsoup-3.0`. O gate desktop segue BLOCKED; não instalar dependências globais.
- O checkout tem alterações locais simultâneas, preservadas sem reset, stash ou commit. A homologação final deve registrar esse estado, repetir `make web-verify`, a jornada mobile e os gates Go que dependem de desktop.

## 2026-12-26T05:53Z — resultado final desta rodada

- A branch foi avançada por commits externos do autor `kiver`: `e2ef5b5f` recapturou provas visuais ancoradas em `ab2a706c`, depois `137054f8` corrigiu teclas de Enter e detecção de harness. HEAD e origin estão iguais em `137054f86bcfa79963ad62ade0d8f22ff9e51852`. Eu não criei nem enviei esses commits.
- O relatório final da Web passou **10/10 gates** em `137054f8`: 277 arquivos e 1.726 testes Vitest, typecheck, lint, Stylelint, i18n, build, embed e marcadores. Evidência local: `DEV/validation/FRONTEND_2026-12-26T05-47-51Z.md`. O build gerou `web/dist` local.
- `go test -json -p 1 -count=1 ./internal/control/web` terminou com exit 0 e 775 eventos de início de teste. `go vet`, golangci-lint (0 issues) e govulncheck (0 vulnerabilidades) passaram; os testes direcionados de push/HUD/flags também passaram.
- E2Es passaram: mobile completo (112 s; 24 combinações; ditado, paste, rascunho, envio, reconexão e missões), Radar por projeto, NEX 2 Guardian e ciclo PWA (offline, update, rollback, duas abas e falha de download). A primeira execução mobile coincidiu com reconstrução concorrente e expirou; a repetição estável passou.
- `docs-verify --defer-visual-provenance` passou com 326 Markdown e 33 assets. O gate documental visual completo segue **BLOCKED**: o manifesto ainda está ancorado em `ab2a706c` e há alterações visuais locais não commitadas em `137054f8`. Não recapturar ou certificar isso por inferência.
- `cmd/nexus-hud` segue BLOCKED para compilação local por ausência de GTK4/WebKitGTK/libsoup e bibliotecas relacionadas; o teste isolado falha em `pkg-config`, não no código. A release readiness de NEX permanece BLOCKED (4 PASS + 7 WAIVED_BY_OWNER; site público falso).
- O worktree continua dirty e foi preservado. Sem commit, push, merge ou deploy realizados por mim. Restam validação visual num SHA exato commitado/publicável, dependências desktop e validação de produto com usuários reais.

## 2026-12-26 — hardening posterior de Missions e HUD

- Mantive `release/v1.0.0` em `137054f86bcfa79963ad62ade0d8f22ff9e51852`; não fiz commit, push, merge ou deploy. Todas as alterações preexistentes permaneceram na worktree.
- A revisão read-only do Claude via Nexus encontrou sete cenários reproduzíveis em duas passagens: corrida no scheduler, política de notificação nativa ausente no HUD anexado, estado pendente obsoleto, reset sem pausa, pausa cancelada pela desconexão HTTP, corrida de resume e perda da estrutura do workspace após pausa parcial. As correções estão em código e têm regressões específicas; uma terceira revisão independente está em execução.
- A admissão final de novas execuções, resume, resolução de intervenção e registro de workers de recuperação agora é serializada com a mudança de Missions. A pausa HTTP continua mesmo se o cliente se desconectar. Agendamentos sem execução ligada podem voltar a `PENDING` sem registrar tentativa falha.
- O HUD anexado ao Web Core lê as preferências de notificação persistidas na inicialização e as atualiza a cada 3 segundos. A tela de Recursos preserva a workspace aberta e mostra recarga após uma pausa parcial.
- **Web:** `npm run quality:full` passou; 277 arquivos Vitest, 1.741 testes, build de 7.837,8 KB / 8.000 KB. PWA lifecycle passou com atualização CSS, rollback, duas abas e falha de download.
- **Go:** `go test -p 1 -count=1 ./internal/control/web` e `go test -p 1 -count=1 ./internal/nexus` passaram após as correções finais. `go vet` passou em `internal/control/web`, `internal/nexus/...`, `internal/localization` e `internal/app`.
- **Documentação/diff:** `docs-verify --defer-visual-provenance` passou (326 Markdown/33 assets); `git diff --check` passou. A validação visual de publicação segue separada e bloqueada pelo SHA/manifests da worktree dirty.
- A última regressão também foi fechada: se o `PUT` para desligar falhar e o `GET` confirmar MISSIONS ligada, a tela mantém o valor verdadeiro do servidor sem inventar uma mudança pendente. Teste específico incluído. A resolução de intervenção ganhou teste de corrida contra desligamento.
- **Limite de host:** `cmd/nexus-hud` não compila aqui porque faltam GTK4, WebKitGTK 6, GLib e libsoup. Não instalei bibliotecas globais. Não repeti o E2E que regrava o binário `./nexus` e capturas locais existentes; a jornada mobile segue com a evidência anterior do checkpoint de 05:53Z.
- A validação comercial continua `NEEDS VALIDATION`; não há participantes ou métricas de adoção. A decisão técnica de lançamento total permanece `NO-GO` por evidências visuais, desktop e homologação integral pendentes.

## 2026-12-26 — hardening final de Mission runner e watchdog

- Branch `release/v1.0.0`, HEAD `137054f86bcfa79963ad62ade0d8f22ff9e51852`, igual à origin no início e no fim. A worktree já estava dirty e foi preservada. Não fiz stage, commit, push, merge ou deploy.
- Três falhas confirmadas em revisão adversarial foram corrigidas: a remediação não apaga identidade de dispatch concluído nem runtime do reviewer; intents persistidos vencidos bloqueiam para reconciliação no lugar de virarem falha terminal; uma revisão provadamente não enviada limpa o intent antes de classificar stall. Dispatch concluído com replay proibido agora oferece verificação sem replay mesmo após stall em `ALLOCATING`, `COMPILING` ou `REMEDIATING`.
- O stall após implementação concluída e review não enviado fica identificado como `COMPLETED_DISPATCH_STALLED` e oferece verificação do trabalho existente. Intenção antiga de implementação oferece confirmação de conclusão; intenção antiga de review oferece `RETRY_REVIEW`.
- Claude via Nexus fez uma revisão read-only final de `runner.go`, `watchdog.go`, `types.go`, `contract.go` e `evidence.go`. Não encontrou bug suportado nas correções. Escopo não revisado pelo Claude: mudanças de serviço/persistência, web, HUD e outros arquivos do release.
- A regressão permanente está em `internal/nexus/runner/runner_cancellation_test.go` (arquivo novo, ainda não staged). Cobre os dois intents vencidos, stall nos dois tipos de operação, recuperação sem replay via `ResolveIntervention` seguida de verificação sem novo provider call, preservação dos runtimes e falhas de persistência/cancelamento.
- **Go:** `go test -p 1 -count=1 ./internal/nexus ./internal/nexus/runner ./internal/nexus/store` passou; `go test -race -p 1 -count=1 ./internal/nexus/runner` passou. `go vet ./internal/nexus/... ./internal/control/web ./internal/localization ./internal/app` passou; golangci-lint reportou 0 issues; govulncheck não encontrou vulnerabilidades.
- **Integridade:** `make format-check`, `git diff --check` e `node scripts/docs-verify.mjs --defer-visual-provenance` passaram (326 Markdown, 33 assets). O gate visual completo segue BLOCKED por proveniência em SHA exato; o build/teste desktop HUD segue BLOCKED por GTK4, WebKitGTK 6, GLib e libsoup ausentes no host.
- **Veredito:** as correções de runner/watchdog estão verificadas para uso em ambiente de desenvolvimento. O produto ainda não está aprovado para release integral: falta homologação desktop/visual e validação com usuários reais. A direção estratégica permanece `REPOSITION`; adoção continua `NEEDS VALIDATION`.
