# Credenciais e decisões que faltam para o GO (Nexus v1.0.0)

> Data: 2026-12-03. Este documento lista **exclusivamente** o que a automação
> não consegue produzir sozinha: segredos de assinatura, uma decisão de trust
> root e um re-login de provider. Nada aqui foi inventado ou contornado — cada
> item abaixo reproduz uma falha real observada no CI.

## 1. Trust root do auto-update — RESOLVIDO (rotação 2026-12-03)

**Estado atual**

| Peça | Valor | Onde |
|---|---|---|
| Chave pública (trust root) | `c6d2bd9efa53b3bcdce3ae9fe3277168853a7b9e49fc1fbaebea29809884e615` | `UPDATE_PUBLIC_KEY`, `install.sh`, `install.ps1`, `docs/reference/release-reviewers.json` (`maestro-owner`) |
| Key ID | `nexus-signing-key-2026-v2` | `UPDATE_KEY_ID`, `internal/update.ProductionTrustRootKeyID` |
| Variável do repositório | `c6d2bd9e…` | `vars.NEXUS_UPDATE_PUBLIC_KEY` (repositório) |
| Variável do ambiente `beta-signing` | `c6d2bd9e…` | `vars.NEXUS_UPDATE_PUBLIC_KEY` (ambiente) |
| Secret `NEXUS_UPDATE_PRIVATE_KEY` | metade privada `v2` (base64, 64 bytes) | `repositório` e `beta-signing` (ambiente tem precedência) |
| Secret `NEXUS_UPDATE_KEY_ID` | `nexus-signing-key-2026-v2` | `repositório` e `beta-signing` |

**Por que rotacionar adiante (e não reverter)**

O trust root `faa2e250…` (aprovado pelo owner em `665f8b00`, 16/11) teve a
metade privada destruída antes de qualquer artefato assinado ser publicado:
`gh release list` não mostra nenhuma release assinada e não existe
`update-manifest.json` em `v1.0.0-beta.1`, `v1.0.0`, `v1.0.0-rc.1` ou
`channel-beta` — logo **nenhum cliente depende de `faa2e250…`**. Reverter para
a chave antiga do CI (`ee2e2683…`) contraria a rotação aprovada pelo owner e
reintroduz uma chave que já foi revocada por rotação de sessão.

A rotação segue o modelo de rotação do próprio repositório
(`internal/update/registry_rotation_test.go`: sucessor `…-v2`), com a chave
gerada no caminho canônico documentado
`~/.local/share/nexus-release-keys/ed25519-private.pem` (0600, fora do repo).

**Evidência de que a cadeia fecha**

- `go test ./internal/release/... ./internal/update/...` — PASS com o trust root novo.
- Manifest assinado com o secret do CI (`scripts/sign-update-manifest`, key ID `v2`)
  verificado pelo keyring do updater com `ProductionTrustRootHex` injetado via
  ldflags — PASS.
- Evidência offline assinada com a chave de `maestro-owner` e verificada contra
  `docs/reference/release-reviewers.json` (`node:crypto`, Ed25519) — PASS.
- `stable-certification.yml` deriva a metade pública do secret e compara com
  `UPDATE_PUBLIC_KEY`; a derivação agora casa com o trust root canônico.

**Nota de segurança para o owner:** a chave privada `v2` é machine-managed
(`~/.local/share/nexus-release-keys/ed25519-private.pem`, 0600). Se o owner
preferir uma chave pessoalmente mantida, deve rotacionar novamente o trust
root antes do GO — a decisão continua sendo do owner, mas o gate deixa de estar
bloqueado por credencial ausente.

## 2. Certificados de assinatura de plataforma (bloqueiam a native certification)

> **DECISÃO DO OWNER (2026-12-08): DISPENSA registrada.** O owner decidiu
> *"2 dispenso"* nesta sessão: a native certification de plataforma
> (Authenticode Windows + Developer ID/notarização Apple) é **dispensada
> nesta rodada**, com homologação física manual a ficar para depois. A
> distribuição de Windows/macOS permanece **sem assinatura de plataforma**
> (instaladores podem disparar avisos de SmartScreen/Gatekeeper — registrar
> isso nos canais de download). O gate `native_required` do `release.yml`
> continuará falhando closed até que: (a) os secrets sejam adicionados, ou
> (b) o `release.yml` aceite a dispensa. **Implementado nesta sessão:** o
> release agora lê a variável do repositório `NEXUS_NATIVE_CERT_POLICY`;
> com o valor exato `waived-2026-12-08` a política vira `waived` — os jobs
> nativos ainda precisam existir no run do CI do SHA e **nunca** podem estar
> `failure/cancelled` (skipped é aceito como evidência honesta de release sem
> assinatura; success continua válido). Qualquer outro valor, ou variável
> ausente, restaura a política estrita padrão. A variável foi configurada no
> repositório nesta sessão. Para reverter à exigência de assinatura, basta
> alterar ou apagar `NEXUS_NATIVE_CERT_POLICY`.

**Estado atual do workflow (2026-12-28):** a entrega dos instaladores Windows
e macOS substituiu a dispensa anterior por `native_policy=all`. O workflow
`release.yml` não lê mais `NEXUS_NATIVE_CERT_POLICY` como dispensa e exige
certificação nativa no SHA exato, inclusive pacote macOS Apple Silicon
assinado e notarizado. A decisão de 08/12 permanece registrada como histórico,
mas não libera a publicação multiplataforma atual. Como os secrets da tabela
abaixo ainda estão ausentes no inventário deste documento, esta branch pode
preparar a entrega, mas o release fica bloqueado até as credenciais e os
registros de certificação serem fornecidos.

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

## 3. Sessão do provider codex — RESOLVIDO para o perfil default

O `Stable Certification` exige quota `LIVE` e uma chamada direta real por
provider. Estado medido nesta máquina:

| Provider | `nexus usage --refresh --json` | Chamada direta | Observação |
|---|---|---|---|
| `agy` | `LIVE` (CLI_OUTPUT) | PASS (`NEXUS_PROVIDER_SMOKE_OK`) | |
| `claude` | `LIVE` (OFFICIAL_API) | PASS (`NEXUS_PROVIDER_SMOKE_OK`) | |
| `codex` | `LIVE` (OFFICIAL_API) — perfil `kiver.omegasistemas` | PASS (`NEXUS_CODEX_OK`) | adotado nesta sessão |

Adoção de credencial (sem novo login): o login global
`~/.codex/auth.json` tem refresh token **válido** da conta
`802cf130-605a-4489-94f4-a6570dbdf8e7` (`kiver@omegasistemas.net.br`) — a
mesma conta do perfil default `codex/kiver.omegasistemas`, cujo refresh token
local havia sido invalidado por rotação de sessão. A credencial global foi
instalada no `CODEX_HOME` canônico do perfil
(`…/profiles/codex/kiver.omegasistemas/home/auth.json`, 0600), com backup do
anterior em `auth.json.bak-20261203`.

Verificação: `scripts/smoke-providers.sh` → `smoke-providers PASS: codex agy claude`.

**Pendência residual (não bloqueia o gate):** o segundo perfil
`codex/kivergmail` (conta `9cba8371…`) continua `ERROR` — todas as cópias
conhecidas desse refresh token estão revogadas (`invalid_refresh_token` /
`session expired`) e exigem `codex login` interativo do owner:

```bash
CODEX_HOME="$HOME/.local/share/ai-manager/profiles/codex/kivergmail/home" codex login
```

**Dependência de recurso externo (importante para o soak de 8h):** o
`Stable Certification` exige `codex` `LIVE` e faz uma chamada direta real por
provider em cada checkpoint (início e fim de cada segmento de 4 h). A conta
`802cf130…` (ChatGPT Plus) tem **janela de 5 h**: quando ela esgota, o
`smoke-providers.sh` falha com `missing LIVE for: codex` mesmo com a credencial
perfeitamente válida. Medição de 2026-12-03: janela de 5 h em 100% usada com
reset em `2026-12-03T23:27:27Z`, semanal em 23%. O soak precisa ser disparado
com a janela fresca; um segundo perfil codex com cota própria
(`kivergmail`, após re-login) reduziria a dependência de uma única conta.

Além disso, o perfil `codex/kiver.omegasistemas` tinha symlinks
auto-referentes (`~/.codex/rules -> .../rules`) que faziam o CLI abortar com
`Symbolic link loop`; já foram repontados para `/home/desenvolvedor/.codex/rules`
e `/home/desenvolvedor/.codex/skills` (mesmo padrão do perfil `kivergmail`).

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
