# NEX Release Owner Approval — 2026-12-08

- **Decisão do owner (kivervinicius), nesta sessão:** *"o nex está liberado"*.
- **Escopo:** aprovação final visual das duas superfícies — HUD (render rig-v1,
  expressions v1, BAR/MASCOT/TRAY conforme shell atual) e site (hero raster
  aprovado em 2026-11-12) — e da arte-mestre da direção vigente
  (`NEX-ID-v1`, raster aprovado + atlas hud locked).
- **Gates fechados por esta decisão:** `owner_visual_approval` (final),
  `hud_compact` (aceite do compacto 64px derivado nearest-neighbor do atlas
  128 aprovado; a opção de rig true-pixel segue documentada como melhoria
  opcional).
- **Waiver registrado:** os gates `runtime_qa`, `site_qa`, `hud_integration`,
  `site_integration`, `behavior_8`, `operational_5` e `interaction_safety`
  continuam BLOCKED por falta de evidência técnica própria (máquinas físicas
  Windows/macOS, janela Wails real, aparelho físico mobile). O owner assume o
  risco da liberação sem essas homologações; o waiver **não substitui
  evidência** e o status global do release permanece BLOCKED até que cada
  gate tenha evidência vinculada ou decisão revisada.
- **Não coberto por esta decisão:** publicação do site público
  (`public_site_allowed=false` até 11/11 pelo gate ATOMIC_HUD_AND_SITE) e
  substituição do HUD em produção (`replace_hud_allowed=false`).
- **Contexto da sessão:** Nexus `release/v1.0.0`, relicenciamento Apache-2.0
  efetivado no mesmo dia por decisão do owner.
