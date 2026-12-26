# Pacote de decisão do owner — NEX (gate 11/11 e Compact 64px)

> Data: 2026-12-03. Este pacote existe porque os gates restantes do NEX
> **dependem de decisão humana**: nenhuma parte dele pode ser fechada por
> agente, e nada aqui substitui a aprovação. As aprovações parciais já
> registradas continuam válidas; o que falta está isolado abaixo.

## 1. Decisões pendentes

### 1.1 Compact 64px: rig redesenhado ou derivado nearest-neighbor?

O gate `hud_compact` está bloqueado só nesta escolha. As duas opções já
existem e estão no repositório:

| Opção | Artefato | Estado |
|---|---|---|
| **A — derivado** (nearest-neighbor do atlas 128px aprovado) | `docs/design/nex/hud-compact-v1/nex-idle-atlas-64.png` + comparativo `nex-compact-64-92-128-comparison.png` | candidato pronto; tratamento idêntico ao que o owner aprovou em 2026-11-12 para o atlas 128px |
| **B — rig** (releitura do personagem em 64px, nitidez preservada) | `DEV/validation/nex-rig-compare/hud-compact-rig64.png` (comparativo player real rig@64px × derivado) | demonstrado como mais nítido no zoom; exige aceite do arte final em 64px |

Consequência de cada escolha:

- **A** mantém a proveniência trivialmente auditável (derivação determinística
  de um asset já aprovado) e fecha `hud_compact` com uma linha de aprovação.
- **B** entrega o Compact como arte desenhada (coerente com o critério de
  pixel art em clusters), mas exige que o rig 64px vire o master registrado com
  SHA no identity lock — ou seja, uma nova versão de identidade com aprovação
  explícita do owner.

Para comparar: `DEV/validation/nex-rig-compare/README.md` e a coluna de decisão
de `docs/design/nex/hud-compact-v1/README.md`.

### 1.2 Aprovação final conjunta (HUD + Site + arte-mestre)

O gate `owner_visual_approval` exige a aprovação humana final das **duas
superfícies** e da arte-mestre, no **SHA exato** do candidato.

O que já está evidenciado para essa aprovação:

| Superfície | Evidência | Onde |
|---|---|---|
| HUD — oito comportamentos | capturas 01..08 no app real + lab E2E PASS | `DEV/validation/current/companion-lab/captures/` |
| HUD — cinco moods | idle/working/attention/critical/offline com `data-mood` | idem |
| HUD — render rig-v1 | comparativo antes/depois + aprovação "aprovo" (2026-11-15) | `DEV/validation/nex-rig-compare/` |
| Site — Hero 2D | lab `nex-lab` (noindex) com 11 camadas NEX-ID-v1 por SHA | `Nexus-Site` branch `feat/nex-companion-integration-20261113` |
| Site — QA de três motores | Chrome, Firefox 155 e **WebKit 2359** (motor do Safari): 5 viewports sem overflow, 8 cliques de comportamento, reduced-motion imóvel, LCP 112/86/69 ms | `Nexus-Site` `DEV/validation/current/nex-hero-qa/` (commit `a8b180b`) |

O que **não** está evidenciado (e por isso o gate não pode ser fechado por
agente):

- aparelho físico mobile (o gate `site_qa` pede mobile real);
- janelas nativas Wails em Windows e macOS (`runtime_qa` e `hud_integration`);
- smoke Wayland do HUD nativo neste host (sessão Wayland; o script de aceitação
  recusa por política certificar Wayland em X11/Xvfb).

## 2. Regras que continuam valendo

- `public_site_allowed: false` e `replace_hud_allowed: false`: enquanto os 11
  gates não estiverem PASSED, **a homepage pública do Nexus-Site permanece sem
  NEX** e o HUD não troca o mascote atual. O guard
  `scripts/verify-nex-publication.mjs` (site) e
  `scripts/verify-nex-release-readiness.mjs` (Core) continuam fail-closed.
- O identity lock `NEX-ID-v1` permanece `FROZEN`: nenhuma arte nova pode
  alterar silhueta, anatomia ou contagens sem versão nova e aprovação
  explícita.
- `node scripts/verify-nex-release-readiness.mjs --require-ready` **deve
  falhar** até os 11 gates passarem. Hoje: `BLOCKED (2/11)`.

## 3. Sequência sugerida após a decisão

1. Owner registra a aprovação no arquivo de aprovação correspondente
   (`docs/design/nex/approval-records/`) com o SHA exato e a data.
2. `hud_compact` (e `behavior_8`, `operational_5`, `interaction_safety`) movem
   para `PASSED` com a evidência citada.
3. `hud_integration` e `site_integration` movem após o QA nativo das três
   plataformas e a promoção conjunta do Site.
4. `runtime_qa` e `site_qa` movem com os registros nativos e o mobile físico.
5. `node scripts/verify-nex-release-readiness.mjs --require-ready` passa e o
   `RELEASE_READINESS.json` é atualizado com o `reference_commit` e o
   `release_artifact_sha256` do candidato.

## 4. Estado fora do alcance do agente

- **Windows/macOS físicos**: precisam das máquinas do owner; o CI hospedado
  compila e testa o grafo, mas não substitui a validação visual nativa.
- **Jurídico**: a relicenciamento de PolyForm Strict 1.0.0 para Apache-2.0
  depende de aprovação jurídica e da matriz de direitos por parte
  (`docs/PUBLICATION_CHECKLIST.md`). O código hoje **exige** PolyForm Strict
  como licença vigente (`internal/release/installer_test.go`), e os READMEs
  distinguem a licença atual do alvo Apache-2.0 — nenhuma alteração foi feita
  nesse sentido.
