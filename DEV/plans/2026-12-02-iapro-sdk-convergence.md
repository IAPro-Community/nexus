# IAPro-SDK → Nexus convergence (2026-12-02, atualizado 2026-12-03)

Status: **execução local, sem publicação**. Release permanece **NO_GO**.

## Objetivo

Atualizar o IAPro-SDK com o que ainda é genérico e encaixar no Nexus tudo que o
SDK já expõe, removendo implementações duplicadas e código sem uso. Nenhum
comportamento de produto (JSON público, política de seleção, isolamento de
credenciais, persistência) muda sem evidência nos testes.

## Restrição de entrega

O SDK foi publicado em 2026-12-03: PR
[IAPro-Community/IAPro-SDK#38](https://github.com/IAPro-Community/IAPro-SDK/pull/38)
(`f914630` + `09f043a`) e pin no Nexus como pseudo-version imutável
`v0.0.0-20261203141325-09f043af536e`. O `replace` local foi removido: o grafo
de módulos agora resolve em CI (`GOFLAGS=-mod=readonly`).

## Concluído

### Nexus → SDK (delegação, sem mudança de contrato)

| Área | Antes | Depois | Evidência |
|---|---|---|---|
| HUD read model | 9 DTOs e `chooseHUDPrimary` locais | tipos e prioridade delegados a `sdk/hud` | `go test -tags=gtk3 ./internal/nexus` |
| Quota view | cópias de `Bottleneck`, `CompactGroupSummary`, `AllWindows`, `AvailabilityLabel`, `RenderBar*`, `WindowLabel`, `GroupDisplayName`, `SortModelGroups`, `GroupKeys`, `BottleneckScore` e helpers privados | métodos/funções delegam ao `sdk/quota`; `AvailReasons` é alias | `./internal/core/quota ./internal/core/scheduler ./internal/profile ./internal/tui` |
| Render de barra | `RenderProgressBar` e `formatProgressLabel` locais | `sdkquota.RenderProgressBar` | idem |
| Capacidade | `DeriveFingerprint`, `ResetCycleKey`, `Clock`, `RealClock`, `JitterSource`, `RealJitter` locais | aliases/delegação a `sdk/capacity` | `./internal/nexus/capacitymonitor` |
| Cadência de coleta | `DetermineCollectionInterval` local (38 linhas de política) | delega a `sdkcapacity.DetermineCollectionInterval` | `./internal/nexus/capacitymonitor` |
| Percentual medido | `statusClaimsMeasuredPercent` local | `sdkquota.HasMeasuredPercent(status)` | `./internal/core/quota` |
| Claude usage | structs e parser próprios (clamp 0–100) | `sdkparsers/claude.ParseUsage`; percentual fora de faixa vira desconhecido, não 0 | `./internal/core/provider/adapters/claude` |
| Classifier | regexes locais de rate limit/quota + parser de reset | `sdkclassifier.ClassifyMessage`/`Classify`/`ExtractRetryDuration`; host só decide o gate “output sem erro” | `./internal/core/classifier` |
| Runtime | `LookPath`, `ResolveCommand`, `ResolvedCommand`, constantes `Command*`, shim npm/PATHEXT locais (`executable.go`, 248 linhas) | delegação a `sdk/runtime`; host mantém `EnvSet` (dedupe) e `EnhancedPATH` (usa `config.BaseHome()`) | `./internal/runtime` |
| Flags | `normalize` local com dedupe próprio | `sdkprovider.Normalize`/`NormalizePreservingRepeatedArgs` | `./internal/core/provider/spec ./internal/control/flags` |
| Browser helper | `BrowserHelperPath` copiado | `sdk/runtime.BrowserHelperPath` | `./internal/runtime` |
| Custo | DTOs de evidência e projeção locais | `sdk/cost.ProjectEvidence` no HUD; `CostEvidenceState`/constantes agora são alias de `sdkcost.Evidence` | `./internal/nexus` |
| JSONL do Codex | 8 `bufio.Scanner` com limites ad hoc (64 KB/1 MB/2 MB, sem limite em 3 leitores) | helper único `forEachJSONLLine` sobre `sdk/providers/jsonl.Framer` (4 MB/evento, 128 MB/stream, erro pegajoso) | `./internal/core/provider/adapters/codex` |

### Código morto removido

- `internal/core/provider/spec/zcode.go` (`zcodeSpec` sem uso).
- `internal/app/busy_failover.go`: wrapper `refreshLaunchCandidates` sem chamadas.
- `internal/control/websocketio/` (writer nunca importado).
- `internal/nexus/plangraph/` (validação de DAG nunca importada; o runner mantém a sua).
- `internal/testutil/fakeagent/` (substituído por `internal/testutil/fixturecli`).
- Interfaces `provider.UsageProvider`/`provider.ErrorClassifier`, `runtime.WrapWithIsolatedSecretService`, `Spec.NormalizeFlags`, constantes de instalação sem uso.
- `internal/runtime/executable_test.go` (testava a cópia local removida).
- `appendHomeToolPaths` em `internal/runtime/runtime.go` (sem chamadas após a delegação).

Net do lote Nexus: **+457 / −1857** linhas.

### SDK atualizado (branch local, não publicado)

Commit `703101c`:

1. `runtime.ResolveCommand` resolve shims `.cmd` do npm para `node.exe` + script
   real (prompt não passa por `cmd.exe`) e prefere candidatos `PATHEXT` antes do
   arquivo sem extensão. É o comportamento que o Nexus tinha e o SDK havia
   perdido na extração; sem ele, remover `internal/runtime/executable.go`
   regrediria Windows.
2. `classifier` reconhece `RESOURCE_EXHAUSTED`, “usage limit reached”,
   “individual quota reached”, “upgrade your subscription” e janelas de reset
   (`resets in 167h58m45s`, `resets at 15:30`, `resets at 3pm`). Falha de quota
   agora carrega `RetryAfter`/`ResetAt` quando o provedor declara o reset.
3. `providers/spec.NormalizePreservingRepeatedArgs` preserva flags nativas
   repetidas (`--add-dir`) e deduplica expansões de alias; `Normalize` continua
   deduplicando tudo.

Commit `31399ac`:

4. `capacity.DetermineCollectionInterval` (cadência de coleta com backoff e piso
   de probe) extraído do Nexus.
5. `quota.HasMeasuredPercent` (vocabulário de status com percentual medido).
6. `runtime.EnhancedPATHForHomes` (PATH prioritário com múltiplos homes).

`go test ./...`, `go vet ./...` e `gofmt -l .` no SDK: verdes.

## Divergências de comportamento aceitas

| Tema | Antes (Nexus) | Depois (SDK) | Motivo |
|---|---|---|---|
| `providers/spec` aliases de usuário | flag de alias custom repetida era emitida duas vezes | `seenEmitted` deduplica também aliases de usuário | consistência com aliases nativos; testes de ambos os módulos verdes |
| `runtime.EnvSet` | dedupe + ordem de override aleatória | SDK ordena overrides; host reaplica dedupe da primeira ocorrência | determinismo sem perder a garantia do host contra `Path`/`PATH` duplicados |
| `quota` view | medições fora de faixa eram clampadas | observações inválidas são filtradas | já documentado em `DEV/VERIFY.md` |
| JSONL do Codex | linha > limite abortava a leitura (64 KB/1 MB/2 MB) | 4 MB por evento, 128 MB por stream, erro pegajoso | limite único e explícito |
| `AUTH_REQUIRED` | política do host | mantida no host (`applyAuthRequiredDiagnostic`) | credencial expirada não é capacidade |

## Etapa 3 — candidatos avaliados e não adotados

Cada um muda contrato ou persistência e precisa de revisão própria.

- `providers.ProfileService`/`AccountManager`: o Nexus tem lifecycle próprio
  (`internal/profile`). Migrar exige `ProfileStore` host e CAS de revisão.
- `providers.DedicatedQuota` (Codex): o adapter do Nexus não usa maintenance
  lock nem `CheckLoginStatus`; adotar muda autorização e concorrência.
- `lease`: a liderança do run/capacity monitor usa lease SQLite do host
  (`RunRepository.AcquireLease`); `lease.FileStore` mudaria persistência e
  failover. O próprio pacote exige `Store` durável compartilhado.
- `providers/process`: o Nexus não tem turno estruturado por adapter; cada
  adapter delega ao terminal/PTY do host. Adotar é capacidade nova, não
  substituição.
- `providers/gemini` + `providers/parsers/gemini`: o Nexus não tem adapter
  Gemini standalone (AGY é Antigravity) nem parseia buckets `remainingFraction`.
- `providers/conformance`: é vocabulário de teste por tentativa; o Nexus não
  possui suíte de conformidade por adapter. Adotar exige escrever os testes.
- `cost.CanReserve`/`Summarize`: o ledger do Nexus é SQLite com agregação
  própria; a política de orçamento é do host (limites + confirmação), não uma
  prova de headroom para fallback pago automático.
- `ui/react`: pacote privado, sem dependência no `web/`; adoção exige artefato
  imutável e paridade visual/E2E própria.

## Rollback

Reverter os arquivos alterados e remover a linha `replace` restaura o estado
anterior. O SDK pode voltar a `main` (`0c1c07a`) sem perda, pois os commits estão
em branch local. Nenhuma migração de dados foi executada.

## Evidência completa

Ver `DEV/VERIFY.md` (2026-12-03) e `DEV/WORKLOG.md`.