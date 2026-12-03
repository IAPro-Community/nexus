# Lane 03 — Produto

Objetivo: organizar capacidades pós‑V1 sem colocá-las no caminho crítico da Community.

## P2 — Backlog

- [ ] Secure relay para acesso remoto sem pré-requisito de SSH.
- [ ] Fleet multi-máquina com transporte seguro e localização de runtime.
- [ ] Sincronização e backup em cloud.
- [ ] Jobs agendados sempre ativos.
- [ ] Colaboração de equipe e políticas compartilhadas.
- [ ] Registry privado de skills para organizações.
- [ ] Aprovações remotas.
- [ ] Analytics avançado e histórico de inteligência por modelo/provedor.

## Programa transversal — IAPro SDK (P2)

- [ ] [Nexus #235](https://github.com/IAPro-Community/nexus/issues/235): extrair incrementalmente contratos de providers, quotas, troca de contas, runtime, coordenação entre agentes, AI Control e HUD para biblioteca compartilhada versionada (`IAPro-Community/IAPro-SDK`).
- [ ] [Calango #128](https://github.com/IAPro-Community/calango/issues/128): integrar primeiro slice e validar paridade entre consumidores.

### Convergência Nexus → SDK (2026-12-03)

- [x] HUD, quota view, capacidade, parser Claude e helper de runtime consumindo o SDK pinado; código morto removido (`DEV/plans/2026-12-02-iapro-sdk-convergence.md`).
- [x] Paridade publicada no SDK (PR #38: `f914630`, `09f043a`): shim npm `.cmd`, diagnósticos/resets do classifier, flags repetidas, cadência de coleta, percentual medido, PATH multi-home.
- [x] Etapa 2 executada: `internal/runtime/executable.go` reduzido a delegação, normalizador de flags e regexes do classifier removidos, JSONL do Codex sobre o framer do SDK, vocabulário de custo como alias.
- [x] SDK pinado como pseudo-version imutável (`v0.0.0-20261203141325-09f043af536e`); `replace` local removido — o grafo de módulos resolve em CI.
- [ ] Candidatos com contrato novo (avaliados, não adotados): ProfileService/AccountManager, DedicatedQuota Codex, `providers/process` + parsers estruturados, `cost.CanReserve`/`Summarize`, `lease`, `providers/conformance`, `ui/react`.

Lane 03 coordena a extração; Lane 01 fornece evidência nativa de runtime e Lane 02 valida regressão e UX. SDK independente dos produtos; sem duplicação permanente, serviço obrigatório ou mudança de defaults. Aceite e sequência S0–S6 na issue #235.

## Guardrails

- Acesso remoto suportado hoje continua sendo por SSH/VPN.
- Não adicionar hospedagem pública, proxy central de tokens, IDE completa ou RBAC empresarial sem uma decisão arquitetural específica.
- Antes de cada item, definir ameaça, isolamento, autorização e estratégia de rollback.

