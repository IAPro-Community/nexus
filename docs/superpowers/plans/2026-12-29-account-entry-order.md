# Ordem de entrada das contas: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** CLI e web usam a mesma ordem de contas por provider e mostram essa ordem numerada.

**Architecture:** A regra fica só em `scheduler.Selector`, codificada no `Score` (os consumidores atuais de `Score` continuam valendo). Um carregador em `internal/nexus` monta os candidatos como o lançamento da CLI e alimenta `explain` e o endpoint `recommend`. A web apenas exibe.

**Tech Stack:** Go 1.26, React + TypeScript, SCSS Modules, react-i18next, Vitest.

**Spec:** `docs/superpowers/specs/2026-12-29-account-entry-order-design.md`

## Global Constraints

- Ordem: vínculo do projeto (com o piso atual) > prioridade > menos sessões abertas > maior quota restante (janela mais apertada) > conta padrão > nome.
- "Renova logo" não influencia a ordem. IAPro-SDK não muda.
- `nexus.RecommendResources` não muda (missões, delegação, continuidade).
- Textos da UI em PT-BR, EN e ES; SCSS Modules; sem estilo inline; sem `!important`.
- Trabalho direto em `release/v1.0.0`; Conventional Commits.

## Review Focus

- Conta sem quota medida: livre, ela passa à frente das ocupadas, mas fica atrás das livres medidas (Task 1).
- Muitas sessões numa conta (50+): nunca fura prioridade nem vínculo (Task 1).
- Dois perfis da mesma conta: uma só posição; o outro aparece fora da fila, não some (Task 2).
- Nenhuma conta elegível: ordem vazia, sem `recommended`, tela mostra os motivos (Tasks 2 e 3).
- Quota desatualizada na web: fora da fila com o motivo, nunca com posição inventada (Task 2).

---

### Task 0: Commit da correção de leases já pronta

**Files:** `internal/core/scheduler/reservation*.go`, `internal/core/profilepolicy/process_gone.go`

- [ ] **Step 1:** `go test ./internal/core/scheduler/ ./internal/core/profilepolicy/ ./internal/app/` → `ok`.
- [ ] **Step 2:** `git commit -m "fix(quota): reclaim launch leases left by dead processes"` com esses arquivos.

### Task 1: Regra de ordem no scheduler

**Files:**
- Modify: `internal/core/scheduler/scheduler.go` (constantes, bloco de score, `SelectionResult`), `internal/core/scheduler/rotation.go`
- Create: `internal/core/scheduler/entry_order_test.go`

**Interfaces:**
- Produces: `SelectionResult.Order []string` (`json:"order"`), nomes dos perfis elegíveis na ordem; `Order[0] == SelectedProfile.Name`.
- Produces: `CandidateEvaluation.OpenSessions int` (`json:"open_sessions"`), `CandidateEvaluation.RemainingPercent *float64` (`json:"remaining_percent,omitempty"`, nil sem medição).

- [ ] **Step 1: Testes que falham** (usar `newOrderFixture`/`f.add` e `SetSessionLoad`)

```go
// TestFreeAccountBeatsBusyOneWithMoreQuota: alpha 98 com 1 sessão, beta 71 livre
want Order = []string{"beta", "alpha"}
// TestResetSoonDoesNotReorder: alpha 98 (reset em 4 dias), beta 82 (reset em 2h), livres
want Order = []string{"alpha", "beta"}
// TestManySessionsNeverBeatPriority: cfg.Priorities alpha=1, alpha com 60 sessões, beta livre
want Order = []string{"alpha", "beta"}
// TestUnmeasuredFreeAccount: opaca livre, medida livre 10, medida ocupada 99
want Order = []string{"measuredFree", "opaque", "measuredBusy"}
// TestDefaultOnlyBreaksTies: alpha 87, zeta 87 (padrão), mid 87.5
want Order = []string{"mid", "zeta", "alpha"}
// TestBalancedFollowsSameOrder: SelectNextBalancedProfile com os dados do 1º teste
want SelectedProfile.Name = "beta"
```

- [ ] **Step 2:** `go test ./internal/core/scheduler/ -run 'FreeAccount|ResetSoon|ManySessions|Unmeasured|DefaultOnly|BalancedFollows'` → FAIL.
- [ ] **Step 3: Implementar.** Constantes: `busyBand = 200`, `maxBusy = 40`, `priorityBand = 10000`, `bindingBand = 100000000`, `defaultBoost = 0.001`. `score = 100 + (maxBusy - min(busy, maxBusy))*busyBand + tierRemaining` (0 sem medição), depois prioridade, vínculo e padrão. Remover o uso de `SchedulingPointsAt`, o fator `resets_soon` e as penalidades `opaque_quota`/`unknown_quota` no score (os fatores continuam). `Order` sai de `eligible` já ordenado. Em `SelectNextBalancedProfile`, usar sempre o caminho `SelectBestProfile` + `rotateLoadAwareSelection` (o caminho sem sessões ordena pelo SDK, com bônus de renovação).
- [ ] **Step 4:** `go test ./internal/core/scheduler/ ./internal/app/` → `ok`. Testes antigos que fixam o bônus de renovação ou pontos do SDK são atualizados para a regra nova; qualquer outra falha é bug.
- [ ] **Step 5:** `git commit -m "feat(quota): order accounts by free sessions then remaining quota"`

### Task 2: Ordem compartilhada no `explain` e na API

**Files:**
- Create: `internal/nexus/entry_order.go`, `internal/nexus/entry_order_test.go`
- Modify: `internal/control/web/handlers_resources.go:157`, `internal/app/app.go` (`explainCmd`), `internal/app/explain_render.go`, chaves `explain.*` em `internal/localization`

**Interfaces:**
- Consumes: Task 1.
- Produces:

```go
type EntryOrderItem struct {
	Provider         string   `json:"provider"`
	Profile          string   `json:"profile"`
	Position         int      `json:"position"` // 1..n; 0 = fora da fila
	OpenSessions     int      `json:"open_sessions"`
	RemainingPercent *float64 `json:"remaining_percent,omitempty"`
	ReasonCode       string   `json:"reason_code,omitempty"`
	Reason           string   `json:"reason,omitempty"`
}
func AccountSelection(ctx context.Context, provider, workspace string) (*scheduler.SelectionResult, []model.Profile, error)
func EntryOrder(res *scheduler.SelectionResult, profiles []model.Profile) []EntryOrderItem
```

`AccountSelection` monta candidatos e contas como `runProviderCmd` (`profile.List`, `GetAccountInfo`, `PeekUsageSnapshot`, `claude.WithBackgroundLoad(registry.DefaultRegistry().SessionLoad())`) e chama o selector via `SelectReserved`. `runProviderCmd` não muda.

- [ ] **Step 1: Testes que falham** para `EntryOrder` com `SelectionResult` montado no teste:
  `Order={"b","a"}` → b=1, a=2; inelegível `c` → `Position 0` com `ReasonCode`; perfil `d` presente em `profiles` e ausente das avaliações (mesma conta de outro) → `Position 0`, `ReasonCode "same_account"`; `Order` vazio → todos 0.
- [ ] **Step 2:** `go test ./internal/nexus/ -run EntryOrder` → FAIL.
- [ ] **Step 3: Implementar** o arquivo novo. Na API: o corpo aceita `workspace` opcional; a resposta ganha `entry_order []EntryOrderItem` (todos os providers com contas); `recommended` mantém o provider escolhido por `RecommendResources` e troca a conta pela de `Position 1` desse provider (nil se não houver). `explain` usa `AccountSelection`, lista `1.`, `2.`, … na ordem, fora da fila ao final com o motivo; `--json` traz `order`.
- [ ] **Step 4:** Teste do handler: `entry_order` presente e `recommended.account.profile` igual ao de `Position 1`. `go test ./internal/nexus/ ./internal/control/web/ ./internal/app/` → `ok`.
- [ ] **Step 5:** `git commit -m "feat(web): expose the CLI account entry order"`

### Task 3: Ordem na interface web

**Files:**
- Modify: `web/src/types.ts`, `web/src/nexus/api.ts:1661`, `web/src/features/usage/{accountRowModel.ts,AccountsArea.tsx,AccountLimitRow.tsx}`, `web/src/features/work/{DirectSessionLauncher,PhoneSessionLauncher}.tsx`, `web/src/i18n/locales/{pt-BR,en,es}.ts`, `web/src/features/work/featureAnnouncements.ts`
- Test: `web/src/features/usage/accountRowModel.test.ts` e os testes de `featureAnnouncements`, `tourTargets`, `featureReveal`

**Interfaces:**
- Consumes: `entry_order` e `workspace` da Task 2.
- Produces: `buildAccountRows(accounts, recommended, now, entryOrder?: EntryOrderItem[])`; `AccountRow.position: number`, `AccountRow.outReason?: string`.

- [ ] **Step 1: Testes que falham:** com posições b=1, a=2, c=0, as linhas saem `['b','a','c']` dentro do provider, providers em ordem alfabética, `c.position === 0` com `outReason`; sem `entryOrder` (resposta antiga ou `null`), mantém a ordenação atual.
- [ ] **Step 2:** `npm --prefix web run test -- accountRowModel` → FAIL.
- [ ] **Step 3: Implementar.** Selo `t('usage.entryOrder.position', { position })` ("1º na fila") com `data-tour="usage-entry-order"`; fora da fila, `usage.entryOrder.out.<reason_code>` com `reason` como alternativa. Os dois lançadores enviam `workspace` = caminho do projeto. Anúncio `account-entry-order`, revision 1, surface `resources`, com título e descrição nos três idiomas, avisando que o vínculo de um projeto pode mudar a ordem dentro dele.
- [ ] **Step 4:** `npm --prefix web run test && npm --prefix web run typecheck && npm --prefix web run lint && npm --prefix web run lint:styles && npm --prefix web run check:styles && npm --prefix web run format:check && npm --prefix web run build` → tudo passa.
- [ ] **Step 5:** Capturar a tela de uso em celular, tablet e desktop e inspecionar (AGENTS.md, IAPro Design). Sem captura, registrar como pendente.
- [ ] **Step 6:** `git commit -m "feat(web): show the account entry order"`

### Task 4: Conferência e instalação

- [ ] **Step 1:** Com o mesmo cache, comparar `nexus explain claude` com a resposta de `recommend`: mesma ordem.
- [ ] **Step 2:** `make install-local LOCAL_BIN=<bin do usuário>`. Neste ambiente o desktop não compila sem `gtk+-3.0`; relatar o que não foi atualizado.
