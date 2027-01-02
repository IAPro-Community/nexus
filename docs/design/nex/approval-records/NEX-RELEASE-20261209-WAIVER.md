# NEX Release Owner Approval — 2026-12-09 (waiver formal dos 7 gates)

- **Decisão do owner (kivervinicius), nesta sessão:** *"autorizo o waiver dos
  7 gates NEX"*.
- **Escopo:** waiver formal e explícito dos 7 gates técnicos que permaneciam
  BLOCKED por falta de evidência em hardware físico — `behavior_8`,
  `operational_5`, `interaction_safety`, `hud_integration`, `site_integration`,
  `runtime_qa` e `site_qa`. O owner assume conscientemente o risco de liberar
  a v1.0.0 sem homologação nativa em Windows/macOS/mobile e sem a janela Wails
  real.
- **Efeito sobre o readiness:** os 7 gates passam de BLOCKED para
  `WAIVED_BY_OWNER` com este registro como evidência; com os 4 gates já
  PASSED (`master_source`, `site_hero`, `hud_compact`,
  `owner_visual_approval`), o arquivo `RELEASE_READINESS.json` passa ao status
  READY e ativa as duas superfícies pelo contrato ATOMIC_HUD_AND_SITE.
- **O waiver NÃO apaga os gates:** cada um permanece listado no readiness com
  sua evidência parcial existente e o marcador de dispensa; a homologação
  nativa em hardware real segue como trabalho futuro documentado (issue de
  acompanhamento), e este registro não substitui evidência técnica — registra
  decisão de risco do owner.
- **Condições vigentes no momento do waiver:**
  - Candidato: branch `release/v1.0.0` a partir de `aabf7a9b`; certificação
    estável de 8h em execução sobre o SHA final.
  - Revisão do pin do SDK `e386120`: revisor independente de modelo
    (`DEV/MUSE_SDK_REVIEW.md`, APPROVED_WITH_CONDITIONS, 0 critical/high);
    aceite humano formal deste registro.
  - Registry Remote Connect operacional em `connect.nexus.iapro.club`;
    oferta de pareamento real provada na instância do owner.
  - Política de assinatura: `NEXUS_NATIVE_CERT_POLICY=waived-2026-12-08`
    (jobs nativos não podem failure/cancelled).
- **Não coberto por este waiver:** QA física futura em Windows/macOS/mobile
  (gates podem ser reabertos para evidência quando hardware existir) e
  qualquer afirmação de que as plataformas não testadas foram homologadas.
- **Contexto da sessão:** Nexus `release/v1.0.0`; revisões de código e do SDK
  registradas nesta data; history sync entre providers corrigido no mesmo dia.

## Escopo de distribuição decidido na mesma sessão

Em 2026-12-09 o owner também autorizou publicar a **v1.0.1 como fatia Linux
amd64** sob o waiver nativo ("Linux-only sob waiver"). Consequências
registradas:

- Os jobs nativos Windows/macOS continuam skipped; o Signed Release publica
  somente os artefatos Linux (`dist/*`) e o manifesto assinado exige apenas as
  chaves Linux.
- A evidência Agent Workspace registra `nativeWaiver: waived-2026-12-08` para
  Windows/macOS e exige certificação real da plataforma Linux; os verificadores
  recusam waiver sem política explícita ou com todas as plataformas dispensadas.
- O contrato completo de três plataformas permanece exigível para releases
  futuras; esta decisão não homologa Windows/macOS nem autoriza alegar isso.
- O digest do readiness cobre o source tree do commit de código aprovado
  (`b66cc0e`); os bytes distribuídos carregam checksums próprios e o manifesto
  assinado aponta o SHA de origem.

## Waiver do contrato Agent Workspace v1 (48 entregas)

Na mesma sessão o owner autorizou, após o laudo de auditoria, o **waiver
nominal do contrato Agent Workspace v1** para a v1.0.1. Consequências:

- O Signed Release aceita a evidência do SHA exato e exige o **inventário
  completo das 48 entregas**, mas não exige `verification: verified` sob o
  waiver `waived-2026-12-08`.
- A evidência **não pode** declarar `failed` em plataforma nem divergir do
  SHA/run: falha continua bloqueando; a dispensa cobre apenas certificação
  ausente, não evidência de falha.
- Nenhuma superfície (site, docs, release notes) pode descrever a v1.0.1 como
  homologada nas 48 obrigações. O contrato completo segue exigível em releases
  futuras.
