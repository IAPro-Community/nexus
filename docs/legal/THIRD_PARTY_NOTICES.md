# IAPro Nexus — inventário preliminar de dependências (v1 source)

> **NÃO AUDITADO COMO NOTICE JURÍDICO FINAL.** Este inventário foi extraído de `go.mod` e `web/package.json` do source candidato. Ele não valida, por si só, licenças SPDX, textos completos, assets ou o SBOM dos binários. É obrigação da release executar a revisão jurídica/supply-chain.

## Artefatos gerados

- `NOTICE` (raiz) reúne a atribuição do projeto e aponta para os avisos.
- `docs/legal/GO_LICENSES.md` e `docs/legal/WEB_LICENSES.md` são inventários
  gerados por `scripts/gen-license-inventory.py` a partir do grafo de build Go
  e de `web/node_modules`. `make licenses` regenera; `make licenses-check`
  sai com erro se algum componente ficar sem classificação, em copyleft ou
  ilegível.
- `docs/legal/sbom-go-cyclonedx.json` é o SBOM CycloneDX 1.5 do grafo Go,
  gerado por `scripts/gen-sbom-go.sh`. Com `SOURCE_DATE_EPOCH` fixo, duas
  execuções no mesmo grafo produzem bytes idênticos.
- `.github/workflows/ci.yml` (job `licenses`) executa o check estrito,
  `go mod verify` e a prova de reprodutibilidade do SBOM.

Nenhum desses artefatos é parecer jurídico nem substitui a auditoria de
proveniência, assets e obrigações de licença exigida antes de distribuir.

## Origem de verdade

- `go.mod` e `go.sum`: dependências Go.
- `web/package.json` e `web/bun.lock`: dependências JavaScript/transitivas.
- Artefatos de release e seu SBOM: somente eles confirmam a composição **efetivamente distribuída**.
- `LICENSE` governa o código próprio do Nexus nos termos aplicáveis; dependências de terceiros preservam licenças separadas.

## Go — dependências diretas declaradas

| Módulo | Versão |
| --- | --- |
| `github.com/IAPro-Community/IAPro-SDK` | `v0.0.0-20261223124929-8148a0df4219` |
| `github.com/Microsoft/go-winio` | `v0.6.2` |
| `github.com/Xuanwo/go-locale` | `v1.1.3` |
| `github.com/charmbracelet/bubbles` | `v0.21.1` |
| `github.com/charmbracelet/bubbletea` | `v1.3.10` |
| `github.com/charmbracelet/lipgloss` | `v1.1.1-0.20250404203927-76690c660834` |
| `github.com/creack/pty` | `v1.1.24` |
| `github.com/godbus/dbus/v5` | `v5.2.2` |
| `github.com/gorilla/websocket` | `v1.5.4-0.20240701034025-d67f41855da4` |
| `github.com/nfx/go-keyring` | `v0.1.1` |
| `github.com/nicksnyder/go-i18n/v2` | `v2.6.1` |
| `github.com/wailsapp/wails/v3` | `v3.0.0-beta.25` |
| `golang.org/x/image` | `v0.45.0` |
| `golang.org/x/sys` | `v0.48.0` |
| `golang.org/x/term` | `v0.46.0` |
| `golang.org/x/text` | `v0.42.0` |
| `modernc.org/sqlite` | `v1.57.0` |

**IAPro-SDK:** o módulo fixado declara MIT e inclui `LICENSE` e `NOTICE` no
source da revisão `aa2c954657a2853a3ca7cfc0c7ff64d29b5c9f18` (evidência histórica), também conferidos na revisão fixada `3c28c062b97e723ffce76f9dbede6bc555121593` (pin anterior) e na revisão atual `a871489849f4e0e130c72642522db2c4b470e51c` (pin `v0.0.0-20261221125803-a871489849f4`, merge do PR #34 em `main`; a revisão do PR recebeu revisão independente por revisor de modelo LLM em `DEV/MUSE_SDK_REVIEW.md`, veredicto `APPROVED_WITH_CONDITIONS`, sem aceite humano independente). O `NOTICE`
atribui os trechos compartilhados ao Nexus e mantém aberta a revisão de
procedência (#74). Este inventário registra a dependência; não substitui a
inclusão dos avisos exigidos nos artefatos distribuídos nem aprovação jurídica.

**Wails atual:** `github.com/wailsapp/wails/v3 v3.0.0-beta.25` (não Wails v2). O conjunto de bibliotecas transitorias, bindings nativos e demais obrigações deve ser revisto a partir do lock/build do SHA final.

## Web — dependências de runtime declaradas

| Pacote | Versão declarada |
| --- | --- |
| `@assistant-ui/react` | `^0.15.20` |
| `@radix-ui/react-alert-dialog` | `^1.1.23` |
| `@radix-ui/react-dialog` | `^1.1.23` |
| `@radix-ui/react-dropdown-menu` | `^2.1.24` |
| `@radix-ui/react-tooltip` | `^1.2.16` |
| `@wailsio/runtime` | `3.0.0-beta.25` |
| `@xyflow/react` | `^12.11.6` |
| `dompurify` | `3.5.1` |
| `i18next` | `^26.4.0` |
| `i18next-browser-languagedetector` | `^8.2.1` |
| `lucide-react` | `^0.475.0` |
| `marked` | `18.4.2` |
| `react` | `^19.0.0` |
| `react-dom` | `^19.0.0` |
| `react-i18next` | `^17.0.12` |
| `react-qr-code` | `^2.2.0` |
| `react-router-dom` | `^7.18.8` |
| `sonner` | `^2.0.8` |
| `xterm` | `^5.3.0` |
| `xterm-addon-fit` | `^0.8.0` |
| `xterm-addon-search` | `0.13.0` |

Bibliotecas utilizadas apenas em build/desenvolvimento também podem impor avisos nas distribuições, conforme composição dos artefatos. Não assumir que todas as dependências de desenvolvimento ficam excluídas do binário sem inspeção real.

## Gate obrigatório antes de publicar uma release

1. Gerar SBOM CycloneDX/SPDX para **cada artefato** do exato SHA.
2. Resolver a árvore transitiva, incluindo dependências Go, Bun, Wails, WebView/NSIS, assets, fontes, logos e binários baixados de terceiros (ex.: `cloudflared`).
3. Conferir licenças, avisos, atribuições e redistribuição, incluindo compatibilidade
   com a licença **vigente Apache-2.0** e obrigações/copyleft que continuem aplicáveis;
   obter revisão jurídica quando necessária.
4. Distribuir os textos de licença e notices exigidos no próprio pacote, além do documento legível.
5. Anexar logs/checksums e auditoria de dependências à evidência da release; `UNKNOWN` não é aprovado.

Regenerar inventários e executar os verificadores quando `go.mod`, `go.sum`, `web/package.json` ou `web/bun.lock` mudarem. Veja [publicação](../PUBLICATION_CHECKLIST.md) e [certificação](../operations/release.md).

## Abertura comunitária planejada

O inventário continua preliminar. A [migração responsável](OPEN_SOURCE_TRANSITION.md)
não autoriza presumir que logos, fontes, binários empacotados, código de terceiros
ou assets estejam sob Apache-2.0. Cada componente deve manter licença e atribuição
próprias; gerar SBOM e notices para o exato artefato distribuído. O estado
jurídico do source atual permanece conforme [LICENSE](../../LICENSE).

## Candidate dependency notice — `github.com/nfx/go-keyring v0.1.1`

This module is now scoped to the macOS Keychain path of the Remote Connect
vault adapter. Its license is MIT. Its use has not been approved for a release
artifact: the current `Set` API performs an upsert and does not meet the Nexus
identity vault's create-only contract. This notice records the source-tree
dependency; the final artifact SBOM and notice must be regenerated after the
backend is replaced or approved.

```text
MIT License

Copyright (c) 2026 Serge Smertin

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Candidate dependency notice — `github.com/godbus/dbus/v5 v5.2.2`

Now a direct dependency of the Linux Remote Connect vault adapter: a pure-Go
freedesktop Secret Service client (no cgo/dlopen), whose item creation never
replaces an existing item. License is BSD-2-Clause (upstream LICENSE in the
module source). This notice records the source-tree dependency; the final
artifact SBOM and notice must be regenerated for the exact distributed build.

```text
Copyright (c) 2013, Georg Reinke (<guelfey at gmail dot com>), Google
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice,
   this list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE
LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN
CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
POSSIBILITY OF SUCH DAMAGE.
```
