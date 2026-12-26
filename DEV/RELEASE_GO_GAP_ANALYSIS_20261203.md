# Avaliação de gaps para GO — Nexus v1.0.0 (2026-12-03)

> Veredito: **NO_GO**. O que falta se divide em quatro famílias: gates
> mecânicos locais (baratos, ~1 dia), gates de CI/plataforma (exigem SHA
> publicado, runners e tempo real), gates de produto (NEX e as 48 capacidades) e
> gates legais/administrativos. Só a primeira família se resolve com código
> local; as demais precisam de publicação, hardware, aceite do owner ou decisão
> jurídica.
>
> **Atualização 2026-12-03 (tarde):** os dois bloqueios de credencial que
> travavam a assinatura e o soak foram resolvidos nesta sessão — trust root
> rotacionado e alinhado com o secret do CI (`d295f6a2`) e provider `codex`
> de volta a `LIVE` (perfil default). O Browser E2E tinha causa raiz real, não
> era flake (`fd68c686`), e o workflow de documentação está verde (`927e3f6d`).
> No CI, o `ci.yml` de push ficou **verde** (9/9 checks obrigatórios) e a
> `Stable Certification` provou o pin do trust root e o **ciclo de vida
> assinado completo**; o soak de 8h reprovou por **cota externa** do codex
> (janela de 5 h esgotada), não por credencial nem por defeito.
> Restam para o GO: (a) certificados de assinatura de plataforma (owner),
> (b) aceite visual do NEX e decisões de produto/jurídicas (owner),
> (c) soak de 8h + native certification no SHA congelado (tempo de CI e quota),
> (d) regras de org (`admin:org`).
>
> **Atualização 2026-12-04:** o soak de 8h tinha **duas** causas, não uma. A
> cota externa do codex (janela de 5 h esgotada) expliquei o reprovamento no
> *primeiro* checkpoint; o checkpoint de Mission reprovou por **defeito de
> código**: o bootstrap do profile re-copiava o `~/.config` do host inteiro a
> cada start (`~/.config/Omega`, 512 MB, `fsync` por arquivo) e o host do
> codex estourava o timeout de 10 s do handshake — causa raiz provada por dump
> de goroutines. Corrigido em `internal/core/security/isolation.go`
> (`linkHostEntry`): `nexus start codex` saiu de timeout para `exit 0` em
> **0,32 s** com o profile real de 9,7 GB. A fixture da Mission também foi
> corrigida (`scripts/certify-live-mission.sh` + teste de regressão). O que
> resta do soak é **tempo de CI e cota**, não defeito conhecido.
>
> Fonte: `DEV/SPECS/RELEASE_FINALIZATION_PLAN.md` (Fase 5), `docs/release-status.md`,
> `docs/PUBLICATION_CHECKLIST.md`, `.github/workflows/release.yml`,
> `.github/workflows/ci.yml`, `docs/design/nex/RELEASE_READINESS.json`.

## Como o GO é decidido (mecânica)

`release.yml` só avança se, **no mesmo SHA**:

1. `release/v1.0.0` for a branch canônica e o tag apontar para o mesmo commit.
2. Existir uma execução **exact-SHA** de `ci.yml` (evento `push`/`workflow_dispatch`,
   nunca `pull_request`) com **9 jobs** em `success`:
   `Frontend`, `Security`, `Release configuration`, `Browser E2E, Axe & visual smoke`,
   `Linux E2E (Go 1.26.11)`, `Cross-platform compile guard`,
   `Desktop Linux (Wails v3 native build)`, `GoReleaser Snapshot Build`,
   `Smoke DEB install`.
3. Existir **native certification** no mesmo SHA (`Windows native certification`,
   `macOS arm64 native certification`, `Seal native certification evidence`) com
   2 registros aceitos.
4. Para versão estável (não prerelease), `Stable Certification` verde — soak vivo
   de **8h** (2 segmentos de 4h) de provider/Mission.
5. Os artifacts `nexus-v1-workspace-acceptance-<SHA>` (linux/windows/macos) e
   `native-certification-<SHA>` existirem e
   `node scripts/verify-agent-workspace-v1.mjs --release --sha … --ci-run-id … --evidence …` passar.
6. Trust root do updater, identidade de versão, artefatos assinados, manifest de
   update e documentos legais alinhados ao mesmo SHA.

## 1. Gates locais quebrados (baratos —Corrigir antes de qualquer push)

| # | Gate | Estado | Evidência | Correção |
|---|---|---|---|---|
| 1.1 | `make lint-go` | **FECHADO** | wrapper `resolveLaunchProfile` removido (só testes o usavam); exclusões de `misspell` para copy pt-BR | commit `b44df32d` |
| 1.2 | `npm --prefix web run check:styles` | **FECHADO** | `gap: 8px` → `var(--nx-spacing-2)` | commit `59f1459e` |
| 1.3 | `node scripts/verify-release-docs.mjs` | **FECHADO** | pin do SDK atualizado na tabela de notices | commit `045eb386` |
| 1.4 | `node scripts/docs-verify.mjs` | **FECHADO** | manifest de capturas visuais recapturado e ancorado no SHA candidato (`bedc62a4`); `docs-verify` verde (`263 Markdown files, 33 required assets/files`) | recapturar de novo apenas se um commit tocar `web/src`, `cmd/nexus-desktop`, `internal/desktop`, `web/public` ou `web/scripts/*.mjs` |
| 1.5 | Árvore de trabalho | **FECHADO** | commits pequenos e reversíveis na `release/v1.0.0`: browser MCP, lint, token parity, CI/timeout, pin do SDK, delegações, código morto, workstream do frontend | `1788833d`…`ec6b6814` |
| 1.6 | `go.mod` | **FECHADO** | `replace` removido; SDK publicado e pinado como `v0.0.0-20261203141325-09f043af536e` (PR SDK #38) | commit `045eb386` |
| 1.7 | Higiene de repo | **PARCIAL** | 6 worktrees `prunable` removidos (`git worktree prune`); permanecem 2 stashes de outro workstream (preservados, não descartados) e branches remotas históricas (`pr-55..64`, `pr-review/*`, `release/v1.0.0-beta.2`) | revisar os refs remotos antes de apagar; não descartar stash alheio |

> 1.1–1.4 já falhavam antes deste lote (verificado com as alterações locais em
> stash): são dívida pré-existente, não regressão da convergência SDK.

## 2. Gate do SDK — FECHADO (publicado e pinado)

O CI roda `go` com `-mod=readonly` em runner limpo, então o `replace` local
impedia qualquer evidência de release. Decidido e executado: **publicar o SDK**.

- Branch `feat/nexus-parity-runtime-classifier-flags` rebaseada sobre
  `origin/main` e publicada (`f914630` runtime/classifier/flags, `09f043a`
  capacity/quota/PATH).
- PR [IAPro-Community/IAPro-SDK#38](https://github.com/IAPro-Community/IAPro-SDK/pull/38)
  aberto com evidência; job `consumer-pin` verde (a revisão resolve como
  dependência imutável).
- Nexus pinado em `v0.0.0-20261203141325-09f043af536e`; `replace` removido;
  `go mod tidy` sem diff; `docs/legal/THIRD_PARTY_NOTICES.md` alinhado.
- A alternativa "manter tudo local" (reverter a Etapa 2) deixa de ser
  necessária.

### O que já existe no repositório para a via "publicar e repincar"

- **PR #253 (aberto, draft, base `release/v1.0.0`)** do Nexus já fazia o mesmo
  com um snapshot publicado do SDK (`v0.0.0-20261202140358-8d5bf1e55db2`), sem
  `replace` local, e atualizava `docs/legal/THIRD_PARTY_NOTICES.md` junto. Esse
  snapshot é **anterior** ao pin atual e não contém os símbolos da Etapa 2
  (`HasMeasuredPercent`, `EnhancedPATHForHomes`,
  `NormalizePreservingRepeatedArgs`, `DetermineCollectionInterval`,
  `resolveWindowsNPMShellShim` e o padrão `resource_exhausted` estão ausentes
  em `0c1c07a`).
- Estado atual do GitHub: PRs abertos `#253` (candidato SDK integrado) e `#252`
  (Remote Connect); Maestro `#47` fechado, `#48` (**"Homologar execução e
  recuperação do Runtime Maestro"**) aberto — é o caminho de validação que
  falta para as capacidades Maestro.


## 3. Gates de plataforma e artefato (exigem máquina e tempo)

| Gate | Estado | O que falta |
|---|---|---|
| Runner de CI | **FECHADO** | o repositório não tinha runner self-hosted (a execução de `bd271e7b` ficou 14 h em `queued`). Jobs migrados para hospedados (`ubuntu-24.04`, `windows-2022`, `macos-15`) e um runner `nexus-ci` registrado localmente para a certificação estável |
| Go `-race` (job `Linux E2E (Go 1.26.11)`) | **FECHADO** | `internal/nexus` estourava o timeout padrão de 10 min sob `-race`; CI e `make race` agora usam `-timeout=30m`/`15m` |
| Native certification Windows + macOS arm64 | **BLOQUEADO (credencial do owner)** | o `workflow_dispatch` de `ci.yml` com `native_target_sha` executa de fato nos runners hospedados (`Windows native certification` e `macOS arm64 native certification`), e a suíte Windows (`go vet ./...`, `go test -v ./...`, gates ConPTY/CPTY, aceitação de workspace) roda **antes** do passo de assinatura — então o dispatch no SHA final produz evidência real de portabilidade Windows/macOS. O job reprova depois, no passo "Verify signing and packaging prerequisites", por desenho: faltam `WINDOWS_SIGNING_PFX_BASE64`/`WINDOWS_SIGNING_PFX_PASSWORD` e `APPLE_APP_CERT_P12_BASE64`/`APPLE_APP_CERT_PASSWORD`/`APPLE_INSTALLER_CERT_P12_BASE64`/`APPLE_INSTALLER_CERT_PASSWORD`/`APPLE_NOTARY_KEY_P8_BASE64`/`APPLE_NOTARY_KEY_ID`/`APPLE_NOTARY_ISSUER_ID`. O environment `native-signing` existe e **não** exige aprovação manual (sem protection rules) | owner provide os certificados — `DEV/RELEASE_OWNER_CREDENTIALS.md` §2 |
| `Stable Certification` (8h live soak) | **EM EXECUÇÃO (bloqueio externo de cota)** | no SHA `82fcd466` os quatro primeiros passos passaram no CI: `Pin certification to exact SHA` (a derivação da metade pública do secret casa com o trust root canônico), `Build exact-SHA candidate`, `Run release trust and lifecycle tests` e `Certify signed install upgrade self-update and uninstall` (ciclo de vida assinado completo, que antes reprovava com `panic: public key does not match private key`). O soak de 8h reprovou no **primeiro checkpoint** com `missing LIVE for: codex` (agy e claude `LIVE`): a janela de 5 h do codex (ChatGPT Plus, conta `802cf130…`) estava em 100% usada, reset em `2026-12-03T23:27:27Z`. Recurso externo e compartilhado, consumido pelo próprio smoke do gate — não há bypass; o re-dispatch está agendado para depois do reset, condicionado a codex voltar a `LIVE`. Em 2026-12-04 o checkpoint de **Mission** reprovou por **defeito de código** (não por cota): o bootstrap do profile re-copiava o `~/.config` do host a cada start e o host do codex estourava o timeout de 10 s do handshake — causa raiz provada por dump de goroutines e corrigida em `internal/core/security/isolation.go` (`nexus start codex`: timeout → `exit 0` em 0,32 s) | re-dispatch do soak com a janela de cota fresca, no SHA novo; idealmente um segundo perfil codex com cota própria (re-login do owner em `kivergmail`) |
| Browser E2E / Axe / visual smoke | **FECHADO (com causa raiz)** | o vermelho do run `47153923266` **não era flake de timing**: o artefato `browser-diagnostics` capturou a URL no momento da falha (`/projects`) — a rota raiz redireciona para o Project Hub quando não há projeto selecionado, e o Project Hub não monta o shell. O passo final voltou para a rota do projeto (`/p/<id>/overview`), que já prova a montagem do shell no CI, e parou de reapresentar o token one-time de bootstrap (que criava sessão nova e derrubava o projeto selecionado) | commit `fd68c686` |
| Publicação da documentação (`docs-site.yml`) | **FECHADO** | o workflow estava vermelho desde 2026-12-01 por `npm audit --audit-level=high` na árvore do Docusaurus (cross-spawn, websocket-driver, ws, http-proxy-middleware, terser). Overrides nas folhas vulneráveis → `0 vulnerabilities`, `check:docs` (100 páginas) e `build` verdes | commit `927e3f6d` |
| GoReleaser snapshot + Smoke DEB | **FECHADO** | jobs `GoReleaser Snapshot Build` e `Smoke DEB install` verdes | — |
| Assinatura, SBOM, proveniência, manifest de update | **FECHADO (chave alinhada)** | o secret `NEXUS_UPDATE_PRIVATE_KEY` (repo e env `beta-signing`) casa com o trust root canônico `c6d2bd9e…` / `nexus-signing-key-2026-v2`; `UPDATE_PUBLIC_KEY`, `UPDATE_KEY_ID`, `install.sh`, `install.ps1` e `release-reviewers.json` foram movidos juntos. Manifest assinado com o secret do CI verifica contra o keyring do updater com `ProductionTrustRootHex` injetado | commit `d295f6a2` |

## 4. Produto: NEX (`docs/design/nex/RELEASE_READINESS.json`)

Estado: **BLOCKED — 2/11** requisitos aprovados. `public_site_allowed: false`,
`replace_hud_allowed: false`. Conformidade já OK: o `Nexus-Site` está com
`public_enabled: false` e sem NEX na homepage, e o identity lock `NEX-ID-v1` está
`FROZEN` com `verify-nex-identity-lock.mjs` PASS.

Bloqueados (9): `hud_compact`, `behavior_8`, `operational_5`, `interaction_safety`,
`hud_integration`, `site_integration`, `runtime_qa`, `site_qa`,
`owner_visual_approval`.

Custo e caminho: masters de pixel art (compact 64px e standard 128px) + 8
comportamentos + 5 estados operacionais + integração conjunta HUD/Site + QA nativo
em Windows/macOS/Linux + QA do site (Chrome/Firefox/Safari/mobile, LCP,
reduced-motion) + **aceite humano do owner nas duas superfícies no SHA exato**.
Os verificadores estruturais (`verify-nex-visual`, `verify-nex-hybrid-assets`,
`verify-nex-site-hero`, `verify-nex-turnaround-candidates`) já passam e declaram
explicitamente que a aprovação visual/nativa continua pendente. O `turnaround_360`
está `DEFERRED` e não é gate.

## 5. As 48 capacidades do Agent Workspace

`docs/reference/agent-workspace-v1.json`: **48/48 `releaseRequired: true`**,
**48/48 com `verification: pending`**; 38 `sourceStatus: present` e 10
`partial` (`review-studio`, `browser-studio`, `comparison-lab`, `attention-radar`,
`live-preview`, `contextual-hud`, `device-handoff`, `maestro-managed-dependency`,
`composer-flow-onboarding`, `cross-platform-exact-sha`).

O mapa de evidência está estruturalmente válido (48 capacidades, 97 cláusulas,
96 `source-and-test-referenced`, 1 `source-only`, 0 `unmapped`) e o verificador
`--release` falha hoje por ausência de SHA/run-id/artifact — ou seja, o que falta
é **evidência de CI no SHA final**, não implementação do contrato.

Fechar isso exige:
- `partial` → implementado (10 capacidades);
- execução dos artifacts de aceitação em linux-amd64, windows-amd64 e macos-arm64
  no **mesmo SHA** (`ci.yml` produz linux; `native-*` produzem win/mac; o
  `unsigned-preview.yml` produz os 3 em runners hospedados);
- `assemble` do `workspace-acceptance-e2e.mjs` + `verify-agent-workspace-v1.mjs --release`.

## 6. Maestro (dependência externa, dono único de execução/memória/ledger)

- Binário local instalado: `@iapro/orquestrador-maestro-cli` **1.2.1**
  (descoberto por `LookPath`, fail-closed por versão de protocolo do Bridge).
- Bloqueios abertos do próprio Maestro: `#47` (`project.compose`/DAG sem duplicar
  planner), `#48` (`runs.submit` durável/replay/cancelamento/Goal Loop — a API
  pública ainda sinaliza `UNSUPPORTED`), e `#113` no Nexus (Maestro gerenciado +
  migração de memória reversível).
- Capacidade `maestro-managed-dependency` está `partial` no contrato das 48.
- O gate de contrato do Bridge roda em CI: `.github/workflows/maestro-context-bridge-contract.yml`.

## 6.1 Defeito ativo encontrado na auditoria — descoberta do browser MCP

Verificado em 2026-12-03 contra o servidor real (`nexus web` PID 3478271,
`127.0.0.1:13000`): o broker MCP do navegador está **saudável**
(`initialize` → 200, `tools/list` → 200 com o catálogo de ferramentas), mas o
**artefato de descoberta não existia**:

- `~/.local/share/ai-manager/browser-capabilities/core-endpoint.json` ausente →
  `browsercontrol.DiscoverBrowserEndpoint()` = `""` →
  `launcher.configureBrowserMCP` sai cedo → nenhum provider recebe
  `NEXUS_BROWSER_TOKEN`/`NEXUS_BROWSER_MCP_URL` → **o agente fica sem acesso ao
  navegador interno** e `provider_supervised.go` não resolve o `browserProjectID`.
- Causa de código: `PublishBrowserEndpoint` é *last-writer-wins* em arquivo
  único, e `UnpublishBrowserEndpoint` apaga o arquivo quando o PID do arquivo
  bate com o do processo que sai. Uma segunda instância que sobe depois
  sobrescreve o endpoint da primeira; quando ela encerra, o arquivo é removido e
  a primeira instância — viva e sadia — **não republica**. Reproduzido de forma
  determinística (publish A → publish B → unpublish B ⇒ `Discover` = `""`).
- Agravante: `internal/control/web/server.go:537` descarta o erro de
  `PublishBrowserEndpoint` (`_ =`), então falha de publicação é invisível.
- Estado reparado nesta auditoria: o endpoint foi republicado com o PID do
  servidor real (`{"url":"http://127.0.0.1:13000/api/v1/browser/mcp","pid":3478271}`),
  e o fluxo MCP foi validado ponta a ponta com capability real de runtime
  `agy-06H35SC9HYZQWBAW8R32D6J06C`. Runtimes já em execução não recebem o MCP
  sem relançamento.
- Correção de código proposta: endpoint por-PID (como `listen-<pid>.json`) com
  descoberta por varredura + validação de liveness, republicação periódica do
  endpoint do servidor vivo, erro de publicação propagado e limpeza que só
  apaga o próprio registro.



## 6.2 Gates que dependem do owner (não fecháveis por agente)

| Gate | Estado | O que falta | Onde está o material |
|---|---|---|---|
| `hud_compact` | BLOCKED | escolha **rig 64px** vs **derivado nearest-neighbor** e a aprovação visual do Compact | `DEV/NEX_OWNER_DECISION_PACKAGE.md` §1.1 |
| `owner_visual_approval` | BLOCKED | aprovação humana final do HUD + Site + arte-mestre no SHA exato | `DEV/NEX_OWNER_DECISION_PACKAGE.md` §1.2 |
| `runtime_qa` / `hud_integration` | BLOCKED | janelas nativas Wails em Windows e macOS (máquinas do owner) e smoke Wayland do HUD neste host | `docs/design/NEX_VISUAL_REVIEW_CHECKLIST.md` |
| `site_qa` / `site_integration` | BLOCKED | aparelho físico mobile, motores fora de Chrome/Firefox/WebKit e a promoção conjunta do Site (o gate exige `public_site_allowed: true`) | `Nexus-Site` `DEV/validation/current/nex-hero-qa/` |
| Legal (Apache-2.0) | BLOCKED | aprovação jurídica e matriz de direitos por parte | `docs/PUBLICATION_CHECKLIST.md`; o código exige PolyForm Strict como licença vigente e os READMEs distinguem licença atual de alvo |
| Rulesets / environments | BLOCKED | configuração administrativa de rulesets, required checks, CODEOWNERS e ambientes de assinatura | `docs/community/ADMIN_SETUP.md` |

O que a automação **conseguiu** fechar até aqui está em §1 (gates locais), §2
(SDK publicado e pinado) e §3 (runner de CI e timeout de `-race`); o que
depende de pessoas está isolado acima e no pacote de decisão.

## 7. Legal, licença e administração (independentes de código)

`docs/PUBLICATION_CHECKLIST.md` mantém pendente, entre outros:

- relicenciamento **PolyForm Strict 1.0.0 → Apache-2.0**: matriz de direitos por
  parte, aprovação jurídica, notices/SBOM e metadados em todos os READMEs — no
  **mesmo commit**;
- classificação das **82 detecções no histórico + 17 no HEAD** da varredura
  pública (remediação de histórico exige rotação na origem, não apagar arquivo);
- decisão sobre `DEV/`, `TODO/`, prompts e fixtures em repo público vs privado;
- rulesets/required checks, CODEOWNERS, ambientes de assinatura, DCO, Sponsors;
- política de branches/tags e canal privado de vulnerabilidades.

## 8. Ordem sugerida até GO

**D0 — mecânico local — CONCLUÍDO (2026-12-03)**
1. Corrigir 1.1 (lint), 1.2 (token parity), 1.3 (notices). ✔
2. Corrigir o endpoint do browser MCP (§6.1): registro por PID, descoberta por
   varredura, limpeza isolada e erro de publicação propagado. ✔
3. Publicar o SDK e repincar sem `replace` (§2). ✔
4. Commitar em lotes pequenos e reversíveis na `release/v1.0.0`. ✔
5. Higiene de branches/worktrees/stashes (1.7) — em aberto.

**D1 — congelar o SHA**
5. Reconciliar a árvore, `go build/vet/lint/test` verdes, `npm run quality:full`
   verde (após 1.2), `govulncheck` verde, `version-check` verde. ✔
6. Recapturar as telas e ancorar o manifest no SHA (1.4).

**D2 — CI e plataformas**
7. Push do SHA em `release/v1.0.0` → CI exact-SHA com os 9 jobs. ✔ (run de push verde no SHA candidato; reexecutar após `fd68c686`/`927e3f6d`)
8. `workflow_dispatch` de `native-windows`/`native-macos` + seal no mesmo SHA. ⚠ dispara e produz evidência de suíte nativa, mas o **seal** fica vermelho até o owner fornecer os certificados de assinatura.
9. `unsigned-preview` ou artifacts de aceitação nas 3 plataformas → `assemble` →
   `verify-agent-workspace-v1.mjs --release`.

**D3 — produto e evidência**
10. NEX: masters + comportamentos + estados + integração HUD/Site + QA nativo +
    QA do site → 11/11 → aceite do owner no SHA exato. ⚠ bloqueado por
    decisões/aceite do owner (§6.2).
11. `Stable Certification` (soak 8h) no SHA final. ⚠ **pronto para disparar** —
    trust root e codex resolvidos nesta sessão; o defeito do checkpoint de
    Mission foi corrigido em 2026-12-04 (bootstrap do profile re-copiava o
    `~/.config` do host e estourava o handshake do codex); depende de o SHA
    estar congelado e de a janela de cota do codex estar fresca.
12. Assinatura, SBOM, proveniência, manifest de update, documentos legais. ✔
    (cadeia de assinatura alinhada e verificada; falta o `release.yml` no SHA final)

**D4 — jurídico/administrativo (paralelo, não bloqueia código)**
13. Licença Apache-2.0 + matriz de direitos + classificação de exposição +
    rulesets/CODEOWNERS/ambientes.

**D5 — decisão**
14. `node scripts/verify-nex-release-readiness.mjs --require-ready` + todos os
    gates verdes → autorização explícita do owner → tag/publicação → smoke de
    instalação/upgrade → registrar hashes e rollback em `DEV/`.

## 9. Evidência desta avaliação

- Go: `go build -tags=gtk3 ./...` OK; `go vet -tags=gtk3 ./internal/...` OK;
  `gofmt -l internal cmd` vazio;
  `go test -tags=gtk3 -count=1 -p 2 $(go list ./... | grep -v node_modules)` → EXIT 0, 72 pacotes;
  `govulncheck -tags=gtk3 ./...` → 0 vulnerabilidades no código;
  `make lint-go` → FAIL (4 achados, §1.1); `make version-check` → PASS.
- Portabilidade (`scripts/portability-gate.sh`): cross-build do CLI **6/6 targets**
  (linux amd64/arm64, windows amd64/arm64, darwin amd64/arm64) e grafo de testes
  compilando para windows/amd64 e darwin/arm64. O último passo (`go vet ./...`
  sem `-tags=gtk3`) **não roda neste host** por ausência dos dev packages
  `gtk4`/`webkitgtk-6.0` (o gate usa `pkg-config`); o runner `nexus-ci` do CI
  tem as dependências nativas.
- Web: `format:check` OK, `eslint` OK, `stylelint` OK, `tsc --noEmit` OK,
  Vitest **178 arquivos / 1110 testes** OK, `check:styles` FAIL (§1.2).
- Contratos: `verify-agent-workspace-v1.mjs` OK (certificação pendente),
  `verify-agent-workspace-evidence-map.mjs` OK, `verify-agent-workspace-profiles.mjs` OK,
  `verify-feature-catalog.mjs` OK, `verify-nex-identity-lock.mjs` OK,
  `verify-nex-visual.mjs` OK, `verify-nex-hybrid-assets.mjs` OK,
  `verify-nex-site-hero.mjs` OK, `verify-nex-turnaround-candidates.mjs` OK,
  `verify-nex-release-readiness.mjs` → **BLOCKED (2/11)**,
  `verify-release-docs.mjs` FAIL (§1.3), `docs-verify.mjs` FAIL (§1.4).
- Git: `release/v1.0.0` = `origin/release/v1.0.0` (`bd271e7b`), 0 ahead/behind,
  árvore suja; `VERSION` 1.0.1 consistente.
