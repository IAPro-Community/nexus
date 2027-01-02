- **Atualizado 2026-12-25T17:49Z:** ciclo pós-correção Nexus Claude fechado localmente. Seis achados corrigidos; recibo sem prazo de retenção adiado por risco de replay. Quality, security, build, race direcionado e E2Es terminal/PWA/mobile passaram; resumo em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md), comandos em [VERIFY](VERIFY.md), saída completa do Claude em [`claude-terminal-postfix-review`](../.omx/artifacts/claude-terminal-postfix-review-20261225T173304Z.md).
- Branch `release/v1.0.0` @ `dbd4a028`, alterações locais mantidas, sem commit/push/deploy. Visual exact-SHA, aparelhos, voz/STT/provider real e adoção ainda não validados; release/piloto não estão aprovados.

- **Atualizado 2026-12-25T15:18Z:** a revisão independente encontrou colisão permanente de IDs móveis após reload e ACK do banco falhando depois de bytes entregues. Ambos corrigidos; testes, limitações de privacidade do digest e gates finais estão em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md) e [ADR](DECISIONS/ADR-20261225-TERMINAL-PROMPT-DELIVERY.md).
- `make web-verify`: 10/10, 247 arquivos e 1.547 testes; E2E terminal passou serializado; PWA 7/7; E2E mobile 14 fluxos; Go packages/race direcionados, lint/security e docs deferred passaram. Gate visual exact-SHA, aparelho, providers e piloto continuam bloqueados; SHA-256 permite guesses offline com cópia do DB, embora não armazene texto original. Sem commit/push/deploy.
- Revisão independente pós-correção não encontrou bloqueadores adicionais. O E2E mobile repetido com namespace final de 128 bits passou; budget Web global: 7842,7/8000 KB, CSS 493,8/500 KB.

## Revisão final da entrega de prompt e PWA — 2026-12-25T15:09Z

- Estado atual conferido em `release/v1.0.0` @ `dbd4a028`; as alterações locais de vários workstreams foram preservadas. Não houve commit, push, merge ou deploy.
- Concluídas as correções de recibo de prompt rejeitado/reinserido, ACK perdido e dedupe de input no servidor; CacheStorage do E2E agora é observado diretamente. Mudanças e evidências: [revisão final](validation/FINAL_REVIEW_2026-12-25.md) e [ADR de entrega](DECISIONS/ADR-20261225-TERMINAL-PROMPT-DELIVERY.md).
- Gates locais: Web 10/10 / 247 arquivos / 1.546 testes; E2E terminal e PWA; Go completo, race direcionado, lint e segurança PASS. O gate visual padrão continua BLOCKED para esta worktree dirty; sem validação de aparelhos/providers/usuários.

## PWA e mobile — estado corrente (2026-12-25T00:28Z)

- Validado em `release/v1.0.0` @ `35f41b6c`, sem commit/push/deploy: Web quality 237/1.431; `make web-verify` 10/10; mobile E2E 14 fluxos; PWA lifecycle 7/7; Go focado, lint e govulncheck PASS. [IMPLEMENTATION](validation/pwa-review/IMPLEMENTATION.md).
- `docs-verify` bloqueado por manifest visual sem certificação para a worktree dirty; global `make quality` sem aprovação. Sem iOS/Android físico, voz/provider, VAPID real, Connect ou piloto. A captura `after-terminal-direct.png` contém caminho/hostname local e não deve ser publicada sem substituição sanitizada.

## Revisão do PWA — 2026-12-24

- O plano local automatizável foi executado em `release/v1.0.0` @ `35f41b6c`; árvore dirty preservada, sem commit/push/deploy. PWA lifecycle 7/7, E2E mobile 13 fluxos, Web quality 235/1.422, testes Go focados e build passaram.
- Direção preservada: companheiro móvel para decidir e retomar trabalho de agentes no computador. Connect não foi promovido sem auditoria externa; voz continua opcional e sem teste real de aparelho/provider.
- `make quality` global e uma repetição de `make web-verify` receberam SIGTERM 143; documentados como interrompidos. Teste físico, push VAPID real e validação com usuários pendentes. Não é GO para piloto remoto.
- Execução, gates, screenshots com hashes e riscos: [IMPLEMENTATION](validation/pwa-review/IMPLEMENTATION.md). Parecer/plano anterior: [README](validation/pwa-review/README.md), [plano](validation/pwa-review/EXECUTION_PLAN.md).

## Extras da revisão móvel — 2026-12-24

- A jornada priorizada para o celular é receber aviso, decidir, revisar o diff, pedir ajuste e retomar a sessão. Uma IDE completa fica condicionada a evidência de demanda por edição direta.

## 2026-12-24 — Terminal remoto no celular

- A base 35f41b6c mantém a sessão em observação até Digitar. O shell faz o completamento por Tab. Texto preserva o rascunho por agente e recebe o ditado para revisão. A worktree reorganiza as teclas frequentes e as setas. [Estado e validação](validation/mobile-terminal/README.md).

## Estado corrente — Usage Manager/Manager LAN (retomada 2026-12-22T08:12Z)

- HEAD local/remoto `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0); a árvore dirty foi preservada e `.grok/` ficou fora do escopo.
- Matriz T01–T29 em **26/29**. T25 e T26 aceitas com o sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot` exportado no shell (`lint-go` 0 issues base×local, `security` 0 alcançáveis, `test-go` 78 pacotes/3343 PASS, race 9 pacotes 0 DATA RACE, `make quality GO_TAGS=gtk3` exit 0, `make web-verify` 10/10, E2E HUD e Manager PASS). T14 depende de prova real autorizada; T27 depende de SHA candidato publicado; T29 segue `EXTERNO/NO_GO`.
- Sem push, commit, instalação, publicação, serviço ativo ou homologação de sistemas operacionais. `docs-verify` continua exit 1 para a árvore visual dirty; `verify-release-docs` e `git diff --check` exit 0.
## Estado mais recente — Remote Connect 2026-12-08

- Nexus em `release/v1.0.0`; SDK HostRuntime composto no startup atrás de `NEXUS_REMOTE_CONNECT_SDK=1` (default OFF), com instalação tardia fail-closed e `remote_connect_sdk` no system info. Painel React vendorizado em `web/vendor/sdk-react/`.
- Cofre Linux reescrito em Secret Service puro-Go (godbus; o provider anterior segfaultava via purego/libsecret); E2E real provado: provision EXIT 0, host instalado, owner API 200, stream 503.
- SDK candidate `e386120` segue sem revisão independente e `private: true` (painel via vendor MIT). Remote Connect: composição **funcional no Linux**, produção **NO-GO** (revisão/macOS/registry pendentes). Matriz em `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`.

## Estado operacional mais recente — 2026-11-30 — Nexus/Calango smoke

- Nexus `release/v1.0.0@d775cd73`, SDK pin `7ff06ee`; Calango PR #235 merged em `develop@a84befb2`.
- Build/instalação, refresh AGY, startup balanceado Gemini (sem prompt) e Claude `--version` passaram. Quotas: três snapshots AGY `CACHED`, dois elegíveis e um esgotado.
- `go test ./...` continua **NO_GO** por uma falha reproduzida em `internal/nexus/TestQuotaMonitorServiceSkipsUnsupportedProviders`: o teste tenta criar `cursor:default`, já existente no perfil host. Não alterar dados reais de Cursor.
- Detalhes em [HANDOFF](HANDOFF.md), [VERIFY](VERIFY.md) e [relatório](validation/current/NEXT_STEPS_20261130.md).

## Estado operacional mais recente — 2026-11-30

- Calango PR #235 já está merged em `develop` (`a84befb2`).
- Nexus está em `release/v1.0.0@fdf85dbb`; CLI recompilado e instalado em `/home/desenvolvedor/.local/bin/nexus` (build direto: versão `dev`, commit desconhecido). O PATH do usuário já inclui o binário.
- Refresh AGY retornou três snapshots recentes, mas nenhum perfil tem 5h mensurada em todos os grupos observados; `nexus agy:balanced --version` falha fechado. Perfil explícito Claude passou com `--version`; sem geração.
- Ver [handoff](HANDOFF.md), [verificação](VERIFY.md) e [relatório NEXT_STEPS](validation/current/NEXT_STEPS_20261130.md). Release permanece **NO_GO**.

## Atualização corrente — integração local das lanes — 2026-11-09

- Árvore `release/v1.0.0`, base `e7268be6`, ainda modificada localmente. `make quality-full` e `make build` passaram: Web 134/845, Go completo + race, govulncheck sem vulnerabilidades; um aviso ESLint preexistente em FlowRunSurface.
- Design-inspect e Agent Groups agora implementados/testados localmente; live-preview Linux e device-handoff têm prova automatizada local. Nenhuma dessas provas equivale a app distribuído/plataforma física/provider real.
- Evidence map 94 source+test / 2 source-only / 0 unmapped / 0 certificados. AGY mantém 1/2 contas elegíveis; Maestro CLI local `1.1.0` negocia contracts `1.0.0`, mas pacote oficial distribuído/assinado falta.
- Consulte o bloco mais recente em `DEV/HANDOFF.md`; veredito segue **NO_GO** por exact-SHA, P0s, AGY, Maestro, provider/custo e 48 aceites. Handoffs abaixo são snapshots históricos.

## Snapshot anterior — Atualização corrente — 2026-11-09

- AGY recheck read-only: 2 perfis, só 1/2 com 5h numérica em todos os grupos (snapshots CACHED/CLI_OUTPUT). Rotação live segue sem prova, sem geração. Veja `DEV/validation/current/agy-balance/README.md`.
- Maestro: corrigida descoberta no PATH que escolhia shim Node 22/24 sem `capabilities` antes do alias Node 20. Teste real da CLI e `make quality-full` passaram. Binário Linux de perfil atualizado para `deaf2802` com backup; hashes coincidem e status instalado confirma contracts v1. Distribuição multiplataforma/assinatura seguem pendentes; detalhes em `DEV/HANDOFF.md`/`DEV/VERIFY.md`.
- Checkpoint novo A4: escolha estruturada e cercada no Attention Radar (interaction ID + opção exata via IPC, sem resposta por PTY). E2E passou no SHA publicado `deaf2802`: Alpha resolve e Beta segue pendente; testes completos e build passaram. ACP é determinístico e não usa provider externo/app distribuído: A4 segue parcial, GO NO_GO. Detalhes e capturas em `DEV/HANDOFF.md` e `DEV/validation/current/attention-structured-choice/README.md`.
- E2E integrado A3 agora comprova subprocesso ACP → Bridge/SessionHost → Registry → API autenticada sem overlay → Playwright Radar e WebSockets reais em dois projetos. Execução `npm --prefix web run test:e2e:attention-radar-process-api-focus`: PASS.
- Provider ACP é fixture determinística; nenhuma chamada a provider externo ocorreu. A3 permanece parcial, mapa permanece `unverified`, 48 capacidades sem certificação e release **NO_GO**.
- Pendências principais: fechar A1/A2/A3/A4, AGY com duas contas 5h elegíveis, completar Maestro no binário distribuído, revisar/homologar 96 critérios e gates exact-SHA/UX/plataformas/assinatura. Próxima ação: A2/A4 e lacunas semânticas de maior prioridade.
- A2 foi fortalecido no código `e5d2705d` em 2026-11-09: E2E DirectSession cria Agent, faz Core rejeitar configuração e confirma DELETE, sem Agent/runtime residual; faltam dois perfis reais e cancelamento autenticado de execução. `make quality-full` passou (131/825 Web, Go/build/security); docs sintéticas estão vinculadas ao SHA.
- AGY recheck 2026-11-09, sem geração: duas contas autenticadas/CACHED; só uma tem 5h mensurada nos dois grupos. Balance live mantém 1/2 elegíveis.

## Snapshot histórico — A3 Radar e evidências — 2026-11-08

- Nexus `release/v1.0.0@ffd5c59f`, push confirmado e worktree limpa antes deste checkpoint documental. Source funcional `390a2554`; Maestro `release/1.1.0@9c9c9eb`.
- `test:e2e:attention-radar-focus` PASS em `ffd5c59f`: foco cross-project correto; estados de atenção são overlay no GET da lista. `TestTwoSupervisedACPProcessesAndTwoAuthenticatedHTTPClients` PASS no mesmo HEAD: subprocessos ACP determinísticos → Registry → `/api/v1/runtimes` sem overlay, com dois clientes e resposta isolada.
- São evidências complementares, não um único E2E de evento sem overlay até browser; nenhum teste usou provider externo. A3 continua partial/pending.
- Próximo (snapshot de 2026-11-08): unificar backend/API e browser sem overlay; essa composição foi executada em 2026-11-09 e está registrada no topo deste arquivo.

## Continuação P0 A3 — 2026-11-08

- HEAD remoto confirmado anterior: `release/v1.0.0@104089c0`; worktree agora contém teste e checkpoints locais ainda não commitados. Maestro segue `release/1.1.0@9c9c9eb`.
- Nova regressão atravessa subprocesso ACP/Bridge/SessionHost/Registry para duas runtimes; mesma pergunta/ID, provenance e generation, resposta local fica `SIGNALLED`/`SUBMITTED`, lifecycle/settle ficam `AUTHORITATIVE`, e só settle resolve uma runtime. Review arquitetural APPROVED; focal, pacote host, race x10, vet e `make quality-full` final passaram.
- A3 permanece parcial/pending por faltar UI/API integrada e homologação com provider real; A2/A4, balance live AGY, 48 capacidades e gates de release seguem abertos. Detalhes e comandos no topo de HANDOFF/VERIFY.

## Continuação `follow-agent` — 2026-11-08

- E2E Playwright cobre UI real de AgentTerminal/xterm e Agent criado pela API fixture: pause/resume, VIEW_ONLY, consentimento explícito, input em CONTROL e revoke/reconnect. WebSocket provider foi interceptado; broker/host integrado e pacote publicado no SHA final seguem sem prova.
- Mapa: 48 capacidades/96 critérios, sem aceite certificado (86 refs source+test, 9 source-only, 1 unmapped). AGY balance tem 1/2 perfis com evidência 5h elegível; Maestro precisa ser distribuído/instalado a partir do candidato final. P0 e GO continuam NO_GO.
- A fatia está commitada em `101dd328` após rebase sobre remoto `b3acacbe`; E2E repetido (incluindo pós-rebase), `make quality-full`, mapa e `make docs-verify` passaram. Push pendente. Consulte o topo de HANDOFF e VERIFY para checkpoint detalhado.

## Estado de execução — 2026-11-08

- Trabalho ativo em `release/v1.0.0` no código commitado `46f605b9`, com documentação/proveniência renovada em commit separado. `follow-agent` agora tem pausa/retomada explícita do auto-scroll no AgentTerminal com viewport preservado, announcement/tour localizado e testes. `make quality-full` passou com 131 arquivos/823 testes Web; Go integral/race/security e build passaram. Capturas documentais sintéticas foram renovadas para o source SHA e `make docs-verify` passou; E2E real publicado ainda falta.
- O contrato continua 48/48 pending. AGY tem apenas uma de duas contas elegíveis, e P0 A2/A3/A4, E2E integrado de follow/lease, instalação final Maestro, plataformas/assinatura e homologação exact-SHA estão abertos. Veja HANDOFF/VERIFY atuais; não confiar em matrizes históricas abaixo.

## Checkpoint de continuação — 2026-11-08

Commit de código `7effc914` adiciona cobertura E2E fixture do rollback antes do start: create → select-resource → config falha → delete, sem `/start`. E2E first-run e `make quality-full` passaram nesse commit; `make docs-verify` também passou. O browser intercepta APIs, portanto cleanup real no Core/Wails/provider continua sem prova. A2 parcial, 48 capabilities pending e GO permanece NO_GO; próximos gates estão em `DEV/HANDOFF.md`.

Probe AGY atual (`nexus usage --refresh --json`, sem geração): duas contas autenticadas com escopo verificável e cache CLI_OUTPUT recente; a primeira tem 0/2 grupos com 5h, a segunda 2/2. Testes de rotação persistente passam, mas só uma conta é elegível ao vivo; balance permanece NO_GO.

No checkout limpo `release/v1.0.0@0feb33f1`, o E2E fixture first-run passou para importação, quick-connect e refresh; a transação DirectSession passou 9/9; `make quality-full` passou (Web 131/818, Go completo/race, build e security; seis warnings ESLint existentes); `make docs-verify` passou (245 Markdown/33 assets). Isto atualiza evidência no SHA corrente, mas não fecha A2: faltam dois perfis reais e cancelamento autenticado sem Agent/PTY órfão. As 48 capacidades seguem pending, as lacunas P0/AGY/Maestro/distribuição continuam abertas e o estado permanece NO_GO. Próxima ação: seguir os gaps atuais de `DEV/HANDOFF.md`, priorizando execução real de P0s e quota AGY sem gerar modelo para forçar elegibilidade.

## Estado corrente — atualização de handoff — 2026-11-08

O `DEV/HANDOFF.md` é a referência de continuidade corrente. A rotação AGY exige snapshot LIVE/CACHED recente, fonte conhecida, identidade e quota 5h numérica por grupo observado; quality passou em `c5a31c41` e `337f7dfb`. Probes live `/quota` retornaram LIVE para as duas contas, mas o CLI emite somente janelas semanais para uma, contra 5h+semanal em Gemini e Claude/GPT para a outra. Dry-run com state isolado selecionou a única elegível (1/2); nenhuma geração foi chamada. P0 A1 ganhou teste transversal que bloqueia projeção booleana sem evidência `tested`; o mapa das 48 capacidades/96 critérios já existe, mas a auditoria semântica e a homologação individual ainda faltam. Maestro segue `release/1.1.0@9c9c9eb`; a matriz continua com 48/48 `verification: pending`. P0s e gates de UI/plataformas/distribuição permanecem abertos. **Estado: NO_GO.**

Continuação em `fbe72c57`: mapa automatizado registrado em `docs/reference/agent-workspace-v1-evidence-map.json` para 48 capacidades/96 critérios. 88 critérios têm referências candidatas de teste e 8 são source-only; assertions não foram auditadas, a matriz oficial permanece 48/48 `pending`, e o mapa não certifica aceite. Ver `DEV/VERIFY.md` para os gates desta fatia.

Atualização em 2026-11-08: `follow-agent` agora anexa em VIEW_ONLY e só solicita lease pelo botão explícito (`6960a1f7`); A4 recebeu testes de sessão/CSRF/revogação e fencing cross-runtime (`0ff1000e`). O commit remoto de recaptura sintética `f7120e79` foi integrado no merge local `65feebc0`; `make docs-verify` passou, sem comprovar E2E interativo de terminal. As 48 capacidades e o release continuam NO_GO.

Maestro: pacote global Node 20 alinhado ao checkout `release/1.1.0@9c9c9eb` com backup preservado. O teste Nexus→CLI e o binário Nexus compilado da release passam capabilities/advice/verify e status apresenta contracts v1. O Nexus preinstalado no perfil está antigo; atualizar e validar a distribuição no SHA final ainda faz parte do gate de release.

Em `59d1936a`, `make quality-full`, `make docs-verify` e E2E first-run fixture passaram (import, quick-connect e refresh); o E2E usa endpoints simulados. Após esse commit, foram adicionados registros locais do resultado A2; A2 continua parcial e a matriz permanece `NO_GO`.

Continuação em `7c77317f`: A3 agora não marca uma aprovação resolvida só porque Enter/y/n foi enviado ao PTY; aguarda nova saída observada do provider, preservando source INFERRED. Testes dirigidos de `internal/control/host`, `internal/control/registry` e `internal/control/web`, `go vet` e `make quality-full` passaram nesse SHA; `make docs-verify` passou após o registro. A3/A4 seguem parciais.

Auditoria A1 de `terminal-studio`: E2E surface inicia Project Shell supervisionado e comprova runtime ID, nó do componente e `.xterm` preservados durante troca de abas de produto; um único POST inicia o shell. O E2E passou em Chromium com 6 viewports e axe sem violações graves/críticas. `TestSessionHostResizeFromSecondAttachedClientReachesPTY` prova resize do segundo cliente até o backend. Provider IA em split/tab, scrollback após reconnect e runner Windows/ConPTY ainda faltam; capacidade permanece pending.

No worktree baseado em `c03f9ffa`, o E2E repetido, mapa/verificador 4/4, `docs-verify` e `make quality-full` passaram; Web 131/818, Go/race/security, seis warnings ESLint e nenhum advisory. Provider IA em split/tab continua fora da evidência.

Testes de modelo adicionais de `terminalViewModel`/`askAgentModel` (7/7 Vitest focado) provam ausência de view duplicada e que Agent ativo não solicita outro runtime; não são evidência do lifecycle de montagem da UI ao trocar abas/split.

A3: teste focado com dois runtimes no Registry passou; pergunta igual em ambos, input no primeiro não encerra nenhum, output `thinking` no primeiro limpa apenas o primeiro e preserva o segundo em `WAITING/needs_user`. `go vet`, `docs-verify` e `quality-full` passaram no worktree baseado em `82aaaae9` (131/818 Web, Go/race/security, sem advisories); A3/A4 seguem parciais.

## Estado ativo — fechamento 1.0/Maestro — 2026-11-06

Objetivo atual é fechar P0 e homologar a matriz canônica de 48 capacidades, além do contrato com Maestro, na branch release. O inventário `docs/reference/agent-workspace-v1.json` tem 48 itens `releaseRequired`, com 3 `present`, 31 `partial`, 14 `missing` e verificação pendente; esses estados descrevem implementação, não aprovação. A projeção legacy de capabilities agora exige `tested:true`. No Maestro 1.1.0 foram criados `capabilities --json` e `skills list --json`; Nexus passou a exigir o primeiro para marcar disponibilidade. `advise --json` e `verify --json` seguem ausentes, então o contrato de integração continua parcial. O CLI Nexus também está recebendo balanceamento round-robin persistente para `provider:balance`/`provider:auto`, integrado às regras de elegibilidade de quota, autenticação e cooldown. Maestro segue como autoridade externa para metodologia/skills/memória semântica; Nexus mantém runtime/execução. Handoff e evidências recentes em `DEV/HANDOFF.md` e `DEV/VERIFY.md`.

## Continuidade atual — versão 1.0.0-beta.11 e reconciliação upstream — 2026-10-26

- Branch `release/v1.0.0`; base `9d8d30afcefb7ec667bc4a0d3c1d1da15faf41b0`. 15 commits do remoto reconciliados e validados.
- Versão: `1.0.0-beta.11` sincronizada em `VERSION` e `web/package.json`. Contrato verificado por `scripts/verify-version-contract.go`.
- Suíte completa de testes passou: TypeScript, ESLint, Stylelint, Prettier, Vitest (110 suítes, 684 testes), Go vet, Go test (internal), e govulncheck.
- Binários locais compilados com sucesso.

## Continuidade atual — mascote NEX único e homologação Linux — 2026-10-26

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. O overlay atualmente compilado/instalado tem fingerprint `101e6e62b8d4b9903cf4d40309caeea54c809183e5dba017d9e6a8770302669c` (1.430 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/source-provenance-preview-copy-fix-2026-10-26.txt`). Worktree compartilhada modificada, sem SHA Git congelado; não fazer commit/push automático.
- Contrato do produto: um único mascote NEX (`NexusHud → GuardianMascot → NexPixelSprite`). Barra, Mascote e Bandeja são apresentações do mesmo HUD. Companion 2D/PR #55 não faz parte do escopo; `companionModel.ts`/teste estão removidos. Preferências antigas relacionadas a `companionMotion` são somente compatibilidade/migração.
- Corrigi a prévia Composer/Flow que repetia o motivo de ausência de contas e mostrava o orçamento local em inglês. PASS: 20/20 testes focados, E2Es Composer completo e vago, e `quality:full` com 110 arquivos/681 testes/build. Sem contas elegíveis, preview segue bloqueado e não cria Mission/Agent. Chromium fixture não certifica a janela Wails nem provider externo.
- CLI/Desktop/HUD foram recompilados e instalados após backup. Hashes build/instalação coincidem: CLI `76c347d5a12697215c150aa87f6e2e52cf11e199af862c4fa16ca4e3ddc87fbe`, Desktop `4c68324423fce7e591c8e532092964375cccde2b0ccb725ee5066a65f830c6e2`, HUD `9a143bef1d9be86542dfb92da7248cadb9a3db88c18f508f38c30f78ef83e55a`. Unidade ativa; Core HTTP 200; versão reportada `1.0.0-beta.10`. Logs em `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/`.
- Importação real do host: Gemini copiado e reconhecido como autenticado no perfil Nexus; repetição idempotente, sem duplicatas; a sessão requer refresh e não foi chamada. Claude não tem tokens disponíveis e retornou `NO_SESSION`. Perfis Codex/AGY/OpenCode/Cursor já permanecem autenticados.
- Smoke real separado pelo CLI Nexus: Codex respondeu `NEXUS_RUNTIME_SMOKE_OK` (exit 0), em execução efêmera/read-only; nenhum runtime ficou ativo. Isso não valida handoff, continuidade, Skills ou a janela Wails. O stdout original não foi salvo; procedimento/registro sanitizado em `RUNTIME_VALIDATION.md`.
- Reexecução nativa no overlay atual: HUD Wails/Xvfb abriu em 224×158, mostrou um NEX e o clique abriu controles. Seletor contém apenas Barra/Mascote/Bandeja. Capturas e log em `MASCOT_VALIDATION.md`; alpha/Wayland/GPU continuam pendentes.
- Estado atual: **NO_GO_LINUX — 169 PASS / 1 FAIL / 21 BLOCKED / 0 NOT_RUN (191)**. Permanecem pendentes release estável/assinatura e SHA imutável, handoff/continuidade com provedores e preview P5 na janela Wails, alpha/foco/múltiplos monitores e GPU/compositor Wayland.

## Continuidade — DIRECT atômico até WorkPlan/MissionRunner e mascote NEX único — 2026-10-26

- HEAD/base local e remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay fonte `ab5629f56e014719c0ce89c88b16b986f5bb0da8c310baac9fa079370140da5c` (1.428 arquivos; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p5-direct-atomic-mission-2026-10-26.txt`). Worktree compartilhada permanece modificada; sem commit/push.
- O produto mantém um único NEX. `companionModel`/teste e a preferência antiga de movimento como gravação canônica estão removidos; só existe o caminho `NexusHud → GuardianMascot → NexPixelSprite`. Barra/Mascote/Bandeja são apresentações do mesmo HUD. Não existe modo/renderer Companion 2D.
- PASS: cinco suítes Vitest focadas (33/33), `bun run art:nex:check` e `bun run test:e2e:hud` (repetido com TMPDIR/GOCACHE isolados após `/tmp` cheio); smoke nativo Wails/Xvfb 224×158 mostra um NEX e clique abre controles. Evidências em `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md` e nos logs `mascot-scope-*` da pasta `logs/`. Xvfb não comprova alpha/Wayland.
- PASS P5-009: pedido DIRECT explicitamente promovido → WorkPlan de uma etapa → admissão → MissionRunner `COMPLETED_VERIFIED`; uma execução de fixture, `go test ./...` em worktree temporária e duas entradas de evidência durável (pacote/global). Repetição `-race -count=3`, `go vet ./internal/nexus` e suíte completa `go test -count=1 ./internal/nexus` passaram. Isso não é handoff de provider real nem E2E Browser/Wails; P5 continua parcial.
- Matriz agora: **NO_GO_LINUX — 145 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (168)**. Motivos pendentes incluem release estável/proveniência congelada, Wayland alpha/GPU, handoff externo autenticado, updater oficial e soak/inspeção final.
- Relatório: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

## Continuidade — build/install e perfil Cursor autenticado em fixture — 2026-10-26

- HEAD/base local/remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay testado/instalado `0df26de4a35641d1e5d02ded7757b257fa7f4f15747220416574c083b4127208` (1.428 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-recheck-2026-10-26T0347Z/logs/source-provenance-after-auth-maestro-fixes.txt`). Worktree modificada, sem commit/push.
- `make build build-desktop-wails build-hud-wails` passou; CLI/Desktop/HUD ELF AMD64 e `ldd` sem ausências. Hashes: `fb45b0a42af24aa3427958983fb9315cbab338c88713b0290c4cb3f708222a8f`, `6bbbafdab42309d2657ceed4ccf90f1d87c4381aee5d7b6d4528903a136dc61f`, `76aabefd32c3eb88b5693546b3402e46f6006006250e2eff47822fa598e33e15`.
- Desktop e HUD instalados atomicamente com backup e unidade reiniciada; PID do Desktop/HUD vinculado carregam os hashes, Core HTTP 200. Backup: `/home/desenvolvedor/.local/state/ai-manager/nexus-update-backups/20261026T041144Z-import-auth-maestro-fix`.
- Perfil Cursor fixture já autenticado na UI Wails resultou em `1 já autenticada`, `0 sem suporte`; nenhum login ou token real foi copiado. HUD nativo mostra um único NEX e controles. Companion 2D segue fora do produto.
- Matriz atual: **NO_GO_LINUX — 144 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (167)**. Xvfb não certifica alfa/Wayland; provider externo, release estável, updater oficial e árvore imutável continuam sem aprovação. Relatório: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

## Continuidade — regressões de sessão autenticada e perfil Maestro — 2026-10-26

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Overlay atual dos testes Go: `0df26de4a35641d1e5d02ded7757b257fa7f4f15747220416574c083b4127208` (1.428 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-recheck-2026-10-26T0347Z/logs/source-provenance-after-auth-maestro-fixes.txt`). Worktree compartilhada modificada, sem commit/push.
- FIX-030 reconhece perfil Nexus já autenticado antes de exigir importador do host; FIX-031 prioriza raiz isolada e não percorre ancestrais do `HOME`. O Nexus mantém um único mascote NEX, sem Companion 2D.
- PASS: `go test -count=1 -timeout=4m ./internal/nexus` (103,474 s), `go test -count=1 ./internal/profile`, `go vet ./internal/nexus ./internal/profile`. E2Es Composer passaram no overlay intermediário `1c3aa2c6ca9043f4a43dc3cd7a5ade451930d21c6fe3ff2e07de4cc0ed068693`; saída não pronta é esperada sem provider elegível.
- Matriz: **NO_GO_LINUX — 141 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (164)**. Esta correção não fecha release, compositor/alpha, provider real, idle acelerado, updater oficial ou proveniência imutável. O binário Wails instalado não inclui este último overlay ainda. Evidências em `DEV/validation/linux-100-2026-10-25/p5-recheck-2026-10-26T0347Z/`.

# Contexto atual

## Continuação — A3 GlobalAttentionRadar cross-project — 2026-11-08

- Base sincronizada: Nexus `release/v1.0.0@6955bb59`; Maestro segue `release/1.1.0@9c9c9eb`.
- Teste ACP→Bridge→SessionHost→Registry foi aprovado e pushado em `c850f40e`. Novo Playwright E2E cria projetos/runtimes por API e prova foco do Radar no runtime escolhido após troca de projeto; a seleção sobrevive ao remount e espera o layout de destino.
- Estados do Radar no E2E são overlay no GET `/api/v1/runtimes`; ainda não é evidência de evento Registry→API→UI sem overlay ou provider. Web quality passa 131/825; mapa estrutural 48/96, zero aceites certificados.
- Código da correção está commitado em `390a2554`; `npm run docs:capture` renovou 10 assets sintéticos com source SHA exato e `make docs-verify` passou. A captura documental não homologa a UI.
- Próximo: concluir o push do checkpoint documental; construir cobertura sem overlay do evento ao read model/browser. Seguem abertos A2/A4, 1/2 contas AGY elegíveis, distribuição Maestro, auditoria semântica das 48 capacidades e gates exact-SHA/plataforma/assinatura. GO permanece NO_GO.

## Homologação Linux — atualização de 2026-10-26

- HEAD/base local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`, overlay de fontes `751cfc1a160c38d950ac5b9807e1febb9746d03981c861c722e5bd965e1ef012` (1.428 fontes, manifesto conferido sem divergências). Worktree compartilhada modificada, sem SHA próprio.
- Produto: um mascote NEX único, sem modo/renderer Companion 2D; Desktop e HUD Wails correntes passaram em Xvfb; Desktop/Core HTTP 200 e importação 0/0/5/1/0 sob HOME vazio. Alpha Wayland real continua BLOCKED.
- FIX-028 removeu o giro contínuo do indicador de atualização. FIX-029 corrigiu 23 advisories Bun; Bun 1.3.9 frozen install/audit Web/docs-site passaram sem advisories. `quality:full` 109/675/build e E2E HUD/Mission Attention passaram.
- CPU WebKit principal no Wails/Xvfb: 196,1% no baseline → 107,8% pós-fix em amostras de 20 s; delta direcional, pois o baseline tinha três WebKit e o reteste um (HUD spawn desativado). NR-010 continua BLOCKED por CPU remanescente e falta de GPU/profiler permitidos.
- REL-001: GitHub lista cinco previews e nenhuma release estável v1.0.0. A consulta OSV complementar resetou; não foi tratada como scan limpo. PRs abertas não foram integradas.
- **NO_GO_LINUX — 139 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (162)**. Soak P9 ativo; instalação do usuário preservada.

## Homologação Linux — recheck anterior, 2026-10-25 (UTC 26/10)

- Branch/HEAD local/remoto: `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Fingerprint do overlay compilado: `9a66687715414fc8b42d612fd2b4a531370c7f8c4fbfa86338a81ba9728ddcd1` (1.428 fontes; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-usage-host-session-import-2026-10-25.txt`; 1.428/1.428 entradas conferidas). Worktree modificada, sem commit imutável. Resultado **NO_GO_LINUX — 137 PASS / 1 FAIL / 20 BLOCKED / 4 NOT_RUN (162)**.
- Produto mascote: um único NEX (`NexusHud → GuardianMascot → NexPixelSprite`); não existe modo ou renderer Companion 2D. Preferências antigas são lidas para migração; gravações atuais usam `mascotMotion`.
- `quality:full` passou (109 arquivos/674 testes/build), E2E de importação passou e os testes focados do mascote passaram 32/32; `art:nex:check` passou. Desktop Wails real sob Xvfb abriu com Core embutido e HUD linkado, respondeu ao clique em Uso/Contas e renderizou um NEX. Captura: `DEV/validation/linux-100-2026-10-25/screenshots/native-usage-import-xvfb/usage-after-import.png`.
- CLI/Desktop/HUD Linux AMD64 estão compilados e instalados. O perfil normal do usuário continua aberto; Desktop PID 22800, HUD PID 22810, unidade `nexus-homologation-final-restored-20261026.service`, `/api/v1/health` HTTP 200 (`1.0.0-beta.10`). Nenhuma sessão do perfil real foi lida no teste Xvfb, executado com HOME isolado vazio.
- Wayland/XWayland do host não oferece saída capturável; alpha/interação nesse compositor e benchmark idle acelerado seguem bloqueados. Recheck posterior mediu 111,5% CPU no WebKit principal em 20 s no perfil normal; Xvfb isolado, tela Uso estável e ponteiro fora da janela, reproduziu 196,1% e 72,4% em dois WebKit após 30 s. Uma amostra por thread atribuiu 96,8% do núcleo à thread principal do WebKit. `strace`/`perf` são bloqueados pelo kernel, então a causa/callsite não foi localizada; rendering por software impede concluir sobre hardware acelerado. Não se afirma vazamento. Soak P9 de 8 h segue ativo; NR-007 composto ainda não passou.
- Artefato estável assinado, provider/agente real, ciclo oficial do updater e proveniência congelada continuam pendentes. Ver `DEV/HANDOFF.md`, relatório e matriz em `DEV/validation/linux-100-2026-10-25/`.

## Snapshot histórico — homologação Linux, 2026-10-25 — P7

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; `VERSION=1.0.0-beta.10`. Fingerprint `bb575423508a0c773580804a476b0888ff2449135045a74f80aa6efaffedc6e1` identifica o overlay P7 anterior, não inclui o follow-up posterior do mascote. Worktree modificada e sem fingerprint integral atual.
- Resultado **NO_GO_LINUX**: 97 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (118). Relatório em `DEV/validation/linux-100-2026-10-25/`.
- Produto tem um mascote NEX. Não há personagem, renderer ou modo Companion 2D separado; `GuardianMascot` e `NexPixelSprite` compõem o único caminho visual.
- Follow-up local: frontend usa agora `mascotModel`/`hud.mascot`, com compatibilidade para preferências e adiamentos legados. Web quality (108/673), build e E2E HUD passaram; ver `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`.
- CLI/Desktop/HUD recompilados e instalados; Desktop em XWayland e health HTTP 200 confirmados. O runtime AGY preexistente e seu Web Core foram preservados durante a instalação.
- P2 permanece pendente para restart real da UI, isolamento multi-missão e ACL. P3–P5 passaram os escopos registrados; `ai-cli` real permanece bloqueado por ausência do executável.
- P6 passou matching/fallback/proveniência, identidade efêmera, persistência e limpeza por fixtures. P7 full Go race (82 resultados) e regressões processuais passaram; AGY real retornou READY em um perfil e 429 em perfil sem quota. Handoffs same-provider/cross-provider continuam bloqueados.
- Próxima campanha: P8 — segurança/plataforma/distribuição; P7 permanece parcialmente bloqueado para handoff live. Atenção real, continuidade externa, Wayland físico/alpha, updater assinado e distribuição continuam pendentes.

## Estado

- Produto: IAPro Nexus Workspace OS.
- Versão-fonte neste checkout: `1.0.0-beta.10` (`VERSION`).
- O launcher persiste a identidade autoritativa do `SessionHost` após o
  handshake (`PID`, `HostPID`, `HostGeneration` e fingerprints); isso evita que
  o registro final apague a geração usada pelo attach.
- A instalação local reinicia apenas o `nexus web` associado ao binário
  instalado, evitando hosts Web em memória com executável `(deleted)`.
- Registro histórico de homologação Windows beta.7: branch `release/v1.0.0`, base `52f35c04181b85379219ab55fc3192c63a5440a8`; não descreve o checkout Linux atual. Exact-SHA, Authenticode e trust root permaneciam pendentes naquela campanha.
- Versão-fonte: arquivo `VERSION`.
- Launcher destacado usa envelopes privados de uso único para argumentos opacos.
- Motor de Flags Canônicas e Normalização (`internal/control/flags`): mapeamento transparente de `--yolo`, `-y`, `--continue`, `-c`, `--resume`, `-r`, `--print`, `-p`, `--effort`, `--plan` e suporte a `Merged Help` (`nexus <provider> --help`).
- Quotas em tempo real para Codex: parsing dinâmico de rollouts de sessão (`rollout-*.jsonl`) com rate limits primário (5h) e secundário (semanal) associados ao grupo `claude_gpt`.
- Chaveiro seguro de sessões D-Bus: isolamento de diretório de controle temporário exclusivo (`--control-directory`), eliminando conflito com o keyring do host e timeout de 25s de `org.freedesktop.secrets`.
- Perfis Codex, AGY e OpenCode podem reaproveitar artefatos locais de conversa sem copiar credenciais.
- Concorrência supervisionada Codex: `AcquireTUILease` compartilhado por runtime;
  `TryAcquireMaintenanceLock` exclusivo para preparação/migração/app-server;
  Leads interativos são reservados atomicamente em `STARTING`.
- Promoção adaptativa: `internal/nexus/promotion` mantém sombra de linha sem
  interpretar ESC/CSI/OSC ou bracketed paste; CLI e Web aplicam `AUTO`, `ASK`
  e `OFF` sem transformar perfil, terminal ou Lead em singleton.

## Comandos

- Build: `make build` ou `go build -o /home/desenvolvedor/.local/bin/nexus ./cmd/nexus`.
- Testes focados: `go test ./internal/control/flags ./internal/control/driver ./internal/core/provider/adapters/codex ./internal/core/quota`.
- Web local: `yarn dev` ou `yarn web:dev`.

## Restrições

- Web local deve escutar em `127.0.0.1`; wildcard exige desenho remoto explícito.
- Dados de quota sem fonte/data verificável devem ser tratados como `UNKNOWN`.
- O worktree fecha a rodada surface-isolation 2026-09-20 commitada (código
  `63132df..8156836` + docs deste commit); não sobrescrever mudanças alheias.

## Consolidação arquitetural 2026-09-10

- API route registration is composed in `internal/control/web/routes.go` while
  preserving the existing standard-library router and handler contracts.
- `GET /api/v1/system/info` is the additive metadata contract for API version,
  build, providers, and driver capabilities; Web has a typed client method.
- Architecture and compatibility docs are under `docs/architecture/` and
  `docs/refactoring/`; the implementation plan is under `docs/superpowers/plans/`.
- Projects and Agents transport handlers now live in
  `internal/control/web/handlers_projects.go` and
  `internal/control/web/handlers_agents.go`; project/agent route dispatch is in
  `internal/control/web/routes_projects_agents.go`.
- Provider resource allocation handlers now live in
  `internal/control/web/handlers_resources.go`.
- Project CRUD/layout/events and resource allocation/recommendation now have
  narrow application services in `internal/nexus`, consumed by Web transport.
- Agent list/create/detail/update/delete now use
  `internal/nexus/agent_application.go`; runtime lifecycle remains on Nexus.
- WorkPlan CRUD and revision reads now use
  `internal/nexus/plan_application.go`; Composer/intelligence/compile/run
  remain on Nexus while their cross-domain dependencies are not isolated.
- Composer transport operations now use
  `internal/nexus/composer_application.go`; Composer domain rules remain on
  Nexus, and all public Composer operations honor canceled contexts.
- Mission planning operations now use `internal/nexus/mission_application.go`
  for CRUD, detail, tasks and assignments. MissionRun execution remains in
  `mission_service.go`/runner and is intentionally not duplicated in the
  planning boundary.
- `RunRepository` now honors cancellation in both its memory implementation
  and the SQLite adapter for save/read/list/lease operations; tests cover the
  transport-facing runtime contract.
- MissionRun Web operations now pass through
  `internal/nexus/run_application.go`; it is a thin boundary over the existing
  lifecycle/runner, not a second state machine.
- Raw runtime list/start/detail/delete/title, stop/respond and handoff calls
  now pass through `internal/nexus/runtime_application.go`; IPC and provider
  mechanics remain explicit control-plane dependencies.
- Event records now support optional correlation IDs persisted in
  `events_metadata`; MissionRun failover and account handoff populate them.
- Context and account handoff both use their lineage ID for event correlation;
  the stable current event taxonomy and timeline rules are documented in
  `docs/architecture/events.md`.
- `RunApplicationService` emits correlated MissionRun lifecycle/step events
  through an injectable EventBus; it uses the run ID and preserves runtime
  identity when a package has one, plus project/agent ownership metadata for
  durable timeline projection.
- HTTP errors preserve the legacy `error` string and add stable `code`; the
  filesystem mkdir policy resolves existing ancestors to block symlink escape.
- Runtime stop observation in the HTTP API now honors request cancellation
  during its bounded process-reap wait.
- The Web/Desktop HTTP transport is centralized in `web/src/api.ts`; the
  domain facade `web/src/nexus/api.ts` reuses its auth, CSRF, base URL and
  error pipeline while retaining the `NexusAPIError` public alias.
- Consumer ownership and the intentional direct-Core CLI path are documented
  in `docs/architecture/consumer-matrix.md`.
- The current requirement-by-requirement audit is
  `docs/refactoring/definition-of-done-audit.md`; it intentionally keeps the
  campaign open for runtime/event/native-platform evidence.
- Usage windows now have optional absolute limit/used/remaining values and a
  confidence field in addition to percentages; nil/UNKNOWN remains distinct
  from measured zero.

## Nexus Core consolidation — current semantic state

- `internal/nexus/intelligence.AgentSpec` is the provider-independent,
  revision-persisted specialization. Legacy `Agent.Role` is normalized into a
  minimal spec without invented instructions.
- `CompileExecutionContext` is the shared context compiler and exposes
  inspectable section provenance. `WorkPackage.role` is a task role layered on
  top of `AgentSpec.role`; the rendered context names both explicitly.
- Direct custom-specialization execution, mission package compilation, and
  headless execution use that compiler. Direct execution does not require
  Maestro; enabled Maestro guidance is an optional compiler section.
- CLI plan compile/run now call Core services. `agents PROJECT` uses the
  dispatcher-relative positional argument. The complete command-registry
  rewrite remains deferred because provider-direct parsing is intentionally
  provider-native.

## Estado Windows atual — Nexus 1.0.0-beta.7 — 2026-10-07

Project Hub corrigido e validado em 775×483; gates web, oito suítes browser, builds CLI/Desktop/HUD e smokes isolados passaram no worktree 52f35c04-dirty. O SHA d14154d2 solicitado é ancestral, mas não é o HEAD. A release segue NO-GO até homologação exact-SHA, assinatura/trust root e fechamento de CI/instalador. Ver DEV/validation/current/RELEASE_STATUS.md e DEV/validation/current/BETA7_WINDOWS_HOMOLOGATION_20261007.md.

## Estado atual — correções de terminais/agentes — 2026-10-26

- Revisão solicitada para o modo YOLO do Codex e rolagem de OpenCode/Oh My Pi. Correções de código foram feitas em `web/` e no normalizador/launcher Go.
- Ver `DEV/validation/TERMINALS_AGENTS_YOLO_SCROLL_20261026.md` para evidências e status. A instalação beta.11 permanece servindo a interface; ainda não foi reiniciada com o código novo porque mantém um runtime Codex ativo.

## Estado atual — slice macOS 2026-10-21 integrado ao beta.11 — 2026-10-27

`release/v1.0.0` sincronizado com `origin/release/v1.0.0@b416bb90` (223 commits) preservando o slice local: login do host vinculado ao perfil com proveniência e opt-out, HUD com acesso a novo agente, overview simplificado, dedupe de login, fix do `nexus usage` e compatibilidade de teclado do Codex no PTY embutido (`CODEX_TUI_DISABLE_KEYBOARD_ENHANCEMENT=1`). Versão de fonte `1.0.0-beta.11`. Commits locais `5e3eff4e` (feature), `11f3d771` (teclado/PTY) e `d61b0dcc` (gates); `make quality` PASS com 114 suítes/710 testes. Instalação local em `Applications/IAPro Nexus.app` + HUD (build `580a99cf`, beta.11, HTTP 200, HUD vinculado). Gates e evidências em `DEV/VERIFY.md`. Distribuição segue NO-GO por assinatura/notarização/arm64.
## Atualização corrente — 2026-11-09

- E2E integrado A3 agora comprova subprocesso ACP → Bridge/SessionHost → Registry → API autenticada sem overlay → Playwright Radar e WebSockets reais em dois projetos. Execução `npm --prefix web run test:e2e:attention-radar-process-api-focus`: PASS.
- Provider ACP é fixture determinística; nenhuma chamada a provider externo ocorreu. A3 permanece parcial, mapa permanece `unverified`, 48 capacidades sem certificação e release **NO_GO**.
- Pendências principais: fechar A1/A2/A3/A4, AGY com duas contas 5h elegíveis, completar Maestro no binário distribuído, revisar/homologar 96 critérios e gates exact-SHA/UX/plataformas/assinatura. Próxima ação: A2/A4 e lacunas semânticas de maior prioridade.

## Remote Connect — revalidação em 2026-12-07

Nexus `release/v1.0.0` HEAD `ebc0b1a8` ainda não tem SDK candidate #34 no pin; o runtime SDK não é instanciado pelo startup e peer ops demonstradas se limitam a `workspace.list`. A matriz inicial das capacidades/canonical owners e dos contratos futuros está em `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`; está incompleta para fechamento do SDK issue #36. Correções locais fecharam duas falhas Go lint e a regressão CSS; CI/docs screenshots continuam não ancorados ao working tree. Workflow Pages foi separado em build/deploy para resolver a corrida de visibilidade do artifact; aguarda hosted SHA. GO permanece NO-GO.
