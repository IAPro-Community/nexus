# Usage Manager — failover diante de perfil ocupado (2026-12-21)

## Reprodução e causa

Ao iniciar `codex:ia` pela TUI de `nexus usage`, a admissão recusou o lançamento porque há runtimes Codex ainda ativos para `ia`, mas sem `account_scope` registrado. A conta atual tem geração verificável; por segurança, Nexus não presume que os runtimes antigos pertencem à geração atual. Nenhuma reserva foi limpa e nenhum runtime foi parado.

O seletor de lançamento tentava outro perfil somente para `codex.ErrTUIBusy`. A recusa tipada `profilepolicy.ErrProfileBusy`, produzida pela admissão por geração antiga/ambígua ou reserva, era propagada imediatamente, mesmo nos caminhos de seleção automática e `:balance`. Como os runtimes ativos não têm `account_scope`, a mensagem anterior também os chamava incorretamente de runtimes "de outra geração".

## Correção

- O failover automático agora também trata `profilepolicy.ErrProfileBusy` como candidato indisponível, exclui esse perfil e solicita outra seleção.
- `:balance` pode tentar outro candidato mesmo com a preferência geral de fallback desligada, pois o comando pede rotação explicitamente.
- A ação de executar conta escolhida no `nexus usage` tenta primeiro a linha selecionada e, se a admissão recusar, faz fallback pontual para outra conta elegível. Isso não altera a configuração global.
- O comando nominal `nexus codex:ia` continua exato; não troca silenciosamente o perfil pedido.
- A admissão continua recusando o perfil `ia` enquanto os runtimes legados ativos não tiverem uma geração que possa ser verificada.
- A recusa agora distingue runtime com geração desconhecida, geração atual desconhecida e geração efetivamente diferente.

## Validação

- Testes de regressão focados de failover, seleção balanceada e opt-in de fallback: PASS.
- Teste de rota da TUI e pool de candidatos (`TestUsageSelectedProfileFallsBackAfterAdmissionBusy`, `TestLaunchableProfilesKeepCandidatesForUsageSelectionFallback`): PASS.
- `go test ./internal/app -count=1`: PASS.
- `go test ./internal/core/profilepolicy -count=1`: PASS; `go test -race ./internal/core/profilepolicy -run TestAdmissionExplainsUnknownActiveRuntimeGeneration -count=1`: PASS.
- `go test ./internal/core/profilepolicy ./internal/control/launcher ./internal/app -run 'TestLaunchWithBusyFailoverSkipsProfileWithUnresolvedRuntimeGeneration|TestBalancedRequestSkipsBusyProfileWithoutAutomaticFallbackSetting|TestAdmission|TestLaunch.*Admission' -count=1`: PASS nos casos selecionados; o pacote launcher informou `[no tests to run]` para esse filtro.
- Build CLI com `trimpath` e metadados da release: PASS.
- Instalação local: `/home/desenvolvedor/.local/bin/nexus`, versão `1.0.1`, commit base `dd2b5910`, build `2026-12-21T15:06:16Z`, SHA-256 `521b0a6a753a80a4047a6fca7aaa4b8ab913cbe59a53ab4e13f1f67d6ea0125c`. A versão anterior está em `/tmp/nexus-usage-failover-20261221/nexus.before-usage-candidate-pool-fix`.

## Limite externo

Esta rodada não iniciou uma sessão de provedor. A última sonda documentada em 14:05Z encontrou contas Codex com quota, mas os perfis elegíveis estavam em runtimes ativos; a conta limitada não era elegível. T14 continua EXTERNO/PARCIAL até existir conta elegível e inativa para uma prova real de continuidade. A rotação agora tenta os perfis seguintes e termina de forma fechada se nenhum puder ser admitido.
