# Manager: novo visual — plano de implementação

> Execução: superpowers:executing-plans, na mesma sessão, tarefa por tarefa.

**Objetivo:** entregar em `/manager` o desenho aprovado, com temas, valores opcionais, gráficos e sem alarme falso.

**Arquitetura:** o servidor corrige a previsão. Na web, um modelo puro (`managerPaceModel.ts`) classifica cada conta uma única vez; telas e gráficos só exibem o resultado. Edição, relatórios e histórico atuais são reaproveitados.

**Spec:** `docs/superpowers/specs/2026-12-30-manager-visual-design.md`

## Restrições globais
- Janela maior que 24 h: mínimo de 12 h de histórico. Acima do ritmo: 10 pontos.
- Sem biblioteca nova, API nova ou mudança de banco. Aba Manager em Contas não muda.
- Cores só por tokens `--nx-*`. Textos em PT-BR, EN e ES.
- Commits locais; sem push.

## Foco de revisão (cada item tem teste na tarefa indicada)
1. Salvar com valores ocultos preserva custo, moeda e renovação (T4).
2. Conflito com valores ocultos não sobrescreve um valor mais novo (T4).
3. Conta sem leitura, sem login ou sem `pace` nunca aparece como folga (T2).
4. Reset já vencido ou além de 7 dias não entra no calendário (T2).
5. `?view=values` com valores desligados abre a Visão geral (T5).

### T1. Previsão semanal
Arquivos: `internal/core/quota/insight.go`, `internal/nexus/capacitymonitor/pace.go` e testes.
- [x] Testes: 7 dias com 30 min de amostras → nil; com 12 h → previsão; 5 h com 20 min → previsão. Semanal com 17% usado, 79% decorrido e `exhausts` → `ready`; 60%/47% → `attention`; 82% usado → `attention`.
- [x] Rodar e ver falhar; implementar `longWindowMinSpan = 12 * time.Hour` e a condição de `Pace`; rodar e commitar.

### T2. Modelo de ritmo
Criar `web/src/features/usage/managerPaceModel.ts` e teste.
- `paceAccounts(rows, now): PaceAccount[]` com `{ id, name, provider, row, used, elapsed, pace, reset, status, reason }`.
- `status`: `ok | attention | unknown`; `reason`: `limited | target | fast | low | stale | login`.
- `PACE_AHEAD = 10`; `usageBands`, `usageShare`, `weekCalendar(accounts, now)`, `teamGroups`.
- [x] Testes do foco 3 e 4, contagem que soma o total e casos do spec; implementar; commitar.

### T3. Preferência e drawer de aparência
Criar `managerPreferences.ts` (`useManagerCosts(): [boolean, (v: boolean) => void]`), `ManagerAppearanceDrawer.tsx` e `features/settings/ThemeGrid.tsx` (extraído de `ThemePicker`).
- [x] Testes: 20 temas, troca persiste, valores começam desligados; implementar; commitar.

### T4. Contas, relatórios e histórico com `showCosts` e `portal`
Modificar `ManagerAccountsPanel`, `ManagerReportsPanel`, `ManagerReportGroups`, `ManagerHistoryPanel`, `managerReportModel`, `ManagerManualSubscriptions`. Padrão das props mantém o comportamento atual.
- [x] Testes do foco 1 e 2, CSV sem as seis colunas de custo, filtro "risco" igual ao modelo; implementar; commitar.

### T5. Página e gráficos
Criar `useManagerData.ts`, `ManagerCharts.tsx`, `ManagerTeamsPanel.tsx`, `ManagerValuesPanel.tsx`; reescrever `ManagerOverviewPanel` e `ManagerPanelApp`; acrescentar dispersão, projeção e tendência em `ManagerUsagePanel`.
- [x] Testes: indicadores iguais às listas, estados vazios, navegação, foco 5; implementar; commitar.

### T6. Fechamento
- [x] Anúncio (revisão 10), tipos, eslint, stylelint, prettier, vitest, build e testes Go dos pacotes tocados.
- [x] Navegador: 20 temas, 390 px, teclado, console limpo, com dados de exemplo.
