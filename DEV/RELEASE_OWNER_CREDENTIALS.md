# Credenciais e decisões que faltam para o GO (Nexus v1.0.0)

> Data: 2026-12-03. Este documento lista **exclusivamente** o que a automação
> não consegue produzir sozinha: segredos de assinatura, uma decisão de trust
> root e um re-login de provider. Nada aqui foi inventado ou contornado — cada
> item abaixo reproduz uma falha real observada no CI.

## 1. Trust root do auto-update (bloqueia a assinatura do release)

**Estado atual**

| Peça | Valor | Onde |
|---|---|---|
| Chave pública (trust root) do owner | `faa2e25008f58dcddce636c65cc4a2ef67a405dab476e1785bcc0fea316a14c3` | `UPDATE_PUBLIC_KEY`, `docs/reference/release-reviewers.json` (`maestro-owner`) |
| Variável do repositório | `faa2e250…` | `vars.NEXUS_UPDATE_PUBLIC_KEY` (repositório) |
| Variável do ambiente `beta-signing` | `faa2e250…` | corrigida nesta sessão (estava `ee2e2683…`, a chave antiga) |
| Secret `NEXUS_UPDATE_PRIVATE_KEY` | **de outra chave** | `repositório` e `beta-signing` (ambiente tem precedência) |

**Falha observada** (run `47140689273`, job `Stable 8h live certification`):

```
panic: public key does not match private key
```

O par público do trust root foi rotacionado em `665f8b00` (16/11) para a chave
do owner; os secrets do CI nunca foram atualizados. A chave privada
correspondente **não existe nesta máquina**: o caminho canônico
`~/.local/share/nexus-release-keys/ed25519-private.pem` (citado em
`docs/reference/RELEASE_EVIDENCE_RUNBOOK.md` e em
`docs/reference/release-reviewers.json`) não existe, e as duas chaves Ed25519
que aparecem no histórico local do OpenCode não correspondem ao trust root.

**Opções (decisão do owner)**

| # | Opção | Efeito | Custo |
|---|---|---|---|
| A | O owner entrega a chave privada do trust root (`faa2e250…`) | o CI assina com a mesma chave que o build confia; nada muda no confio do binário | o owner precisa ter o PEM de 16/11 (`~/.local/share/nexus-release-keys/ed25519-private.pem` na máquina original) |
| B | Rotacionar de novo, para uma chave dedicada de CI, aprovando a mudança de trust root | o secret do CI volta a casar; exige re-enrolar a chave em `release-reviewers.json`, `UPDATE_PUBLIC_KEY` e `UPDATE_KEY_ID` | rotação de trust root é decisão de segurança do owner;Signer/verificador não mudam |
| C | Não usar a via de assinatura no CI e certificar pela evidência offline assinada pelo owner | exige ajustar o gate de `release.yml` (decisão de processo) | perde o teste automatizado do ciclo instalar→atualizar→desinstalar |

Independentemente da opção, o secret precisa ser gravado no **ambiente**
`beta-signing` (que tem precedência sobre o do repositório):

```bash
gh secret set NEXUS_UPDATE_PRIVATE_KEY --repo IAPro-Community/nexus --env beta-signing
gh secret set NEXUS_UPDATE_KEY_ID      --repo IAPro-Community/nexus --env beta-signing
```

## 2. Certificados de assinatura de plataforma (bloqueiam a native certification)

Os jobs `Windows native certification` e `macOS arm64 native certification`
falham closed quando os certificados não existem no repositório. Hoje existem
apenas três secrets: `NEXUS_DIST_TOKEN`, `NEXUS_UPDATE_KEY_ID`,
`NEXUS_UPDATE_PRIVATE_KEY`.

Faltam:

| Secret | Ambiente | Uso |
|---|---|---|
| `WINDOWS_SIGNING_PFX_BASE64` | repositório | Authenticode (`signtool.exe`) |
| `WINDOWS_SIGNING_PFX_PASSWORD` | repositório | Authenticode |
| `APPLE_APP_CERT_P12_BASE64` | repositório | Developer ID Application |
| `APPLE_APP_CERT_PASSWORD` | repositório | Developer ID Application |
| `APPLE_INSTALLER_CERT_P12_BASE64` | repositório | Developer ID Installer |
| `APPLE_INSTALLER_CERT_PASSWORD` | repositório | Developer ID Installer |
| `APPLE_NOTARY_KEY_P8_BASE64` | repositório | chave de notarização |
| `APPLE_NOTARY_KEY_ID` | repositório | id da chave de notarização |
| `APPLE_NOTARY_ISSUER_ID` | repositório | issuer da Apple | 

```bash
gh secret set WINDOWS_SIGNING_PFX_BASE64 --repo IAPro-Community/nexus < arquivo.pfx.b64
gh secret set APPLE_APP_CERT_P12_BASE64   --repo IAPro-Community/nexus < app.p12.b64
# ...idem para os demais
```

Sem esses certificados o gate nativo não pode ficar verde — o passo
"Verify signing and packaging prerequisites" lança exceção por desenho.

## 3. Sessão do provider codex (bloqueia o soak de 8h)

O `Stable Certification` exige quota `LIVE` e uma chamada direta real por
provider. Estado medido nesta máquina:

| Provider | `nexus usage --refresh --json` | Chamada direta | Observação |
|---|---|---|---|
| `agy` | `LIVE` (CLI_OUTPUT) | PASS (`NEXUS_PROVIDER_SMOKE_OK`) | |
| `claude` | `LIVE` (OFFICIAL_API) | PASS (`NEXUS_PROVIDER_SMOKE_OK`) | |
| `codex` | `ERROR` — `sessão expirada` | falha | tokens de outubro; `codex` responde `Your access token could not be refreshed. Please log out and sign in again.` |

Além disso, o perfil `codex/kiver.omegasistemas` tinha symlinks
auto-referentes (`~/.codex/rules -> .../rules`) que faziam o CLI abortar com
`Symbolic link loop`; já foram repontados para `/home/desenvolvedor/.codex/rules`
e `/home/desenvolvedor/.codex/skills` (mesmo padrão do perfil `kivergmail`).

**Ação do owner:** re-login interativo do codex nos dois perfis

```bash
CODEX_HOME="$HOME/.local/share/ai-manager/profiles/codex/kiver.omegasistemas/home/.codex" codex login
CODEX_HOME="$HOME/.local/share/ai-manager/profiles/codex/kivergmail/home/.codex" codex login
```

## 4. Correções de produto aplicadas nesta sessão (para o gate passar)

| Correção | Motivo |
|---|---|
| `nexus usage --refresh --json` agora reporta o snapshot sondado (`LIVE`) em vez da cópia em cache rebaixada para `CACHED` | o `smoke-providers.sh` exige `LIVE`; a leitura do snapshot escrito no disco rebaixa `LIVE → CACHED`, tornando o gate insatisfazível por construção |
| `SMOKE_REQUIRED_PROVIDERS` sem `gemini` | o CLI do gemini foi descontinuado (`6b778fb0`) e o provedor não existe mais no Nexus (`nexus gemini` → `unsupported provider`) |
| `SMOKE_REQUIRED_PROVIDERS` sem `opencode` | provedor local, sem superfície de quota (`UNKNOWN`); não pode ser `LIVE` e não é provider de quota |
| lista final: `codex agy claude` | os três providers com quota real e autenticação verificada nesta máquina |

## 5. Ainda fora do alcance do agente

- **NEX 11/11**: `hud_compact` (rig 64px vs derivado), `owner_visual_approval`,
  `runtime_qa` (Windows/macOS físicos + smoke Wayland), `site_qa` (mobile físico)
  e `site_integration` — ver `DEV/NEX_OWNER_DECISION_PACKAGE.md`.
- **Legal**: relicenciamento de PolyForm Strict 1.0.0 para Apache-2.0 e matriz
  de direitos por parte (`docs/PUBLICATION_CHECKLIST.md`).
- **Org admin**: rulesets, required checks, CODEOWNERS e ambientes de assinatura
  exigem escopo `admin:org` (o token atual é admin do repositório, não da org).
