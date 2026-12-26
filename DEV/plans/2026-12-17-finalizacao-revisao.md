# Plano de finalização da revisão geral

Data: 2026-12-17 · branch `release/v1.0.0` @ `39a4e635` · nada commitado.

Este plano fecha o que a revisão por superfícies deixou aberto. Cada fase tem um critério de
aceite verificável por comando, para não depender de impressão.

---

## Baseline verificado (ponto de partida)

| Evidência | Comando | Resultado |
| --- | --- | --- |
| Gate web | `make web-verify` | **PASS 10/10** (`DEV/validation/FRONTEND_2026-12-17T13-15-15Z.md`) |
| Testes web | incluído no gate | **187 arquivos / 1147 testes** |
| Paridade i18n | incluído no gate | 8/8 (chaves iguais nos 3 idiomas) |
| Go tocado | `go test ./internal/app ./internal/tui ./internal/localization ./internal/core/scheduler ./internal/core/quota` | verde |
| HUD nativo | Xvfb + Composite + xfwm4 + xcompmgr | capturado (barra 260×64, painel 360×520, completo 360×860) |
| Catálogos en/es | varredura por léxico | **0** chaves com português |
| HUD i18n | `vitest run src/features/hud src/i18n` | 107/107 |
| Mudanças pendentes | `git status --short \| wc -l` | **141** (111 M + 30 ??) |

Dívida remanescente medida:

```
rg -c --pcre2 "\"[^\"]*[ãçõáéíóúêôà][^\"]*\"|'[^']*[ãçõáéíóúêôà][^']*'" web/src \
  --glob '!**/*.test.*' --glob '!src/i18n/**' --glob '!src/nex-v2/**' --glob '!src/features/hud/**'
→ 229 linhas em 45 arquivos com texto cru (fallbacks inline de t() já estão fora dessa conta)
```

Top ofensores:

| Arquivo | Linhas cruas | Namespace existe? |
| --- | --- | --- |
| `features/settings/RemoteAccessTab.tsx` | 27 | sim (`settings.remote`, 99 chaves) |
| `features/browser/BrowserSurface.tsx` | 16 | sim (`browser`) |
| `features/settings/SettingsSurface.tsx` | 15 | sim (`settings`) |
| `features/agents/NewAgentModal.tsx` | 14 | sim (`agents`) |
| `features/voice/VoiceSettings.tsx` | 9 | **não** |
| `features/work/useFlowDraftEditor.ts` | 9 | sim (`work`) |
| `features/maestro/MaestroSurface.tsx` | 8 | sim (`maestro`) |
| `features/work/MaestroRoutingPreview.tsx` | 8 | sim (`work`) |
| `features/outputs/OutputsSurface.tsx` | 6 | **não** |
| `features/usage/RegisterProviderModal.tsx` | 6 | sim (`usage`) |

---

## Fase 0 — Checkpoint do trabalho revisado (precisa de autorização)

**Por que primeiro:** 141 arquivos sem commit são o maior risco aberto. Se algo se perder, a
revisão inteira vai junto.

**O que fazer:** commits temáticos na `release/v1.0.0`, sem push, excluindo `.grok/`
(untracked, do usuário, não entra).

Lotes propostos (Conventional Commits, escopos do AGENTS.md):

```
fix(terminal): localiza mensagens da CLI, TUI e doctor
fix(flow): failover por motivo tipado e avisos localizados
fix(web): corrige i18n de en/es, HUD e recortes de layout
fix(web): adiciona i18n do HUD nativo e teste de regressão
test(web): atualiza E2E de onboarding para o texto corrigido
docs(dev): registra rodadas de revisão, verificação e handoff
chore(web): ajusta scripts de captura do desktop/HUD
```

**Aceite:** `git log --oneline` com os lotes, `git status` limpo exceto `.grok/`, e
`make web-verify` verde no HEAD novo.

**Bloqueio:** commit/push exigem autorização explícita do owner (regra global).

---

## Fase 1 — i18n: settings, remote, browser, agents, usage (~78 linhas)

Namespaces já existem; o trabalho é criar/estender chaves e substituir literais.

1. `settings.remote.*` — 27 linhas (push, convites, dispositivos, túnel).
2. `settings.*` + `ThemeAccordionSelector` — 20 linhas.
3. `browser.*` — 16 linhas.
4. `agents.newAgent.*` — 14 linhas.
5. `usage.registerProvider.*` — 6 linhas.

**Cuidado:** `RemoteAccessTab` tem textos de segurança (pareamento, permissões). Traduzir não
pode alterar semântica de segurança — só idioma.

**Aceite por lote:** `rg` do arquivo retorna 0; `vitest run <área>`, `tsc`, `eslint` verdes; ao
final `make web-verify` PASS.

---

## Fase 2 — i18n: namespaces novos `voice` e `outputs` (~15 linhas)

**O que fazer:** criar `voice.*` e `outputs.*` nos três catálogos (não existem hoje) e
substituir. `VoiceSettings` (9) e `OutputsSurface` (6).

**Aceite:** `i18nKeysAudit` continua sem chaves faltando; `i18n.test` de paridade nos 3 idiomas;
`vitest run src/features/voice src/features/outputs`.

---

## Fase 3 — i18n: work/maestro (~25 linhas + uma decisão)

`useFlowDraftEditor` (9), `MaestroSurface` (8), `MaestroRoutingPreview` (8),
`MaestroMissionPanel` (5).

**Decisão necessária:** parte desses literais pode ser **instrução enviada ao modelo**, não UI
(há precedente: os 4 prompts de delegação foram localizados por decisão do owner). Antes de
traduzir, separar:
- texto de tela → catálogo;
- prompt de LLM → mesma regra dos prompts de delegação (segue o idioma da UI).

**Aceite:** relatório curto listando o que era UI e o que era prompt, com o critério aplicado;
testes da área verdes.

---

## Fase 4 — Gates ausentes no host

| Gate | Situação | Ação |
| --- | --- | --- |
| `golangci-lint` | AUSENTE | instalar em `~/go/bin` ou rodar via `go run`; sem isso `make lint-go` não roda |
| `govulncheck` | AUSENTE como binário | `make security` usa `go run golang.org/x/vuln/cmd/govulncheck@v1.7.0` — **PASS verificado** (`No vulnerabilities found`, ver `DEV/VERIFY.md`) |
| `staticcheck` | AUSENTE | opcional; não é gate do Makefile |
| **`GOTOOLCHAIN` divergente** | Makefile fixava `go1.26.11` (linhas 127/129) mas `go.mod` declara `toolchain go1.26.12` e o host tem 1.26.12 | **corrigido**: pin trocado por `GOTOOLCHAIN=auto`. Motivo: `make security` **falhava** com 5 vulnerabilidades de standard library (GO-2026-7052, 7051, 7049, 7039, 7037) presentes em `go1.26.11` e corrigidas em `go1.26.12`; a versão vulnerável era escolhida pelo próprio pin |
| `go build ./...` | falha **só** com tags padrão (`gtk4`/`webkitgtk-6.0`) | **verificado**: `go build -tags "production,gtk3" ./...` passa **integralmente** (rc=0). Documentar o comando canônico; instalar `libgtk-4-dev` só se o release exigir as duas stacks |

**Aceite:** `make security` PASS (**já verificado**, após corrigir o pin de toolchain);
`go build -tags "production,gtk3" ./...` PASS (**já verificado**, rc=0); falta apenas
`make lint-go` rodando (depende de instalar `golangci-lint`).

---

## Fase 5 — Homologação que depende de terceiros (não fecha sozinho)

| Item | Estado | Quem destrava |
| --- | --- | --- |
| Teste com 5 usuários iniciantes | NO_GO | owner (pessoas) |
| E2E visual no SHA publicado | NO_GO | owner (publicação) |
| Binário Linux do Pi Desktop | NO_GO | owner (build/CI da plataforma) |
| Windows/macOS nativos | UNVERIFIED (`release-proof`) | CI nas plataformas |
| HUD NexV2 em servidor gráfico real | headless produz 10×10 | owner (sessão gráfica real) |
| Imagens reais do Pi | ausentes | owner |

**Aceite:** cada linha vira PASSED com evidência anexada em
`docs/design/nex/RELEASE_READINESS.json` e `DEV/VERIFY.md`. Sem evidência, permanece NO_GO —
não promover por otimismo.

---

## Decisões e autorizações necessárias (de você)

| # | Decisão | Sem isso |
| --- | --- | --- |
| D1 | Autorizar commits temáticos na `release/v1.0.0` (sem push) | Fase 0 não acontece; 141 arquivos seguem sem rede de segurança |
| D2 | Autorizar `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest` | `make lint-go` e `make quality` não rodam (instala em `~/go/bin`, sem `sudo`) |
| D3 | Confirmar se o release exige build com tags padrão (gtk4) | hoje só gtk3 compila; `libgtk-4-dev` exigiria `sudo` |
| D4 | Definir quem faz o teste com 5 iniciantes e quando | NO_GO permanece |
| D5 | Publicar o SHA candidato para o E2E visual | NO_GO permanece |
| D6 | Rodar o HUD NexV2 numa sessão gráfica real (ou aceitar a limitação headless) | camada nativa do presenter V2 sem evidência |

Nada disso bloqueia as Fases 1–3 (i18n), que posso executar em sequência sem decisão nova.

---

## Ordem recomendada

```
Fase 0 (checkpoint)  →  Fase 1  →  Fase 2  →  Fase 3  →  Fase 4  →  Fase 5
     ↑ autorização       ↑ cada fase termina com gate verde e commit próprio
```

Motivo da ordem: proteger o trabalho primeiro, depois esvaziar a dívida de i18n por área
(menor risco de conflito), depois fechar ferramental, e só então a homologação externa — que
não depende de mim.

---

## Definição de pronto (todo o conjunto)

1. `rg` de literais acentuados em `web/src` (fora de catálogos, testes e `nex-v2`) → **0**.
2. `make web-verify` **PASS 10/10** e `make quality` verde no HEAD final.
3. `go test` dos pacotes tocados verde; `go vet` e `gofmt` limpos.
4. `git status` limpo exceto `.grok/`.
5. `DEV/VERIFY.md`, `DEV/WORKLOG.md`, `DEV/HANDOFF.md` e
   `DEV/validation/current/revisao-geral/RELATORIO.md` refletindo o estado final.
6. Homologação externa com evidência real ou explicitamente NO_GO — nunca "quase pronto".

---

## Riscos e mitigação

| Risco | Mitigação |
| --- | --- |
| Alterar texto de UI quebra teste ou E2E que asserta pt | rodar a suíte da área e os E2E após cada lote. Scripts com asserção de texto pt: `e2e-onboarding-accounts.mjs` (8), `e2e-composer-themes.mjs` (2), `e2e-first-run-import.mjs` (1), `e2e-mission-attention.mjs` (1) — atualizar junto |
| Traduzir prompt de LLM muda comportamento do agente | separar UI de prompt antes (Fase 3) e registrar o critério |
| Texto de segurança (pareamento/convites) perder precisão ao traduzir | revisar caso a caso em `RemoteAccessTab`; não abreviar condições |
| 141 arquivos sem commit | Fase 0 primeiro, commits pequenos e reversíveis |
| Gate verde esconder regressão funcional | build/lint não bastam: exigir teste de comportamento e captura/E2E na área tocada |
