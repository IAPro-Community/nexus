# Mission runtime and HUD hardening — 2026-12-26

## Estado e escopo

- Worktree compartilhada em `release/v1.0.0`, snapshot conferido em `cd65e7a091a072e48ba71793c847e3b224e0b7c2`.
- A branch avançou enquanto o trabalho estava em andamento e agora coincide com `origin/release/v1.0.0`. O commit `cd65e7a0` foi observado como alteração concorrente; não foi criado por esta execução e não foi revertido.
- As edições locais existentes foram preservadas. Esta execução não fez commit, push, merge, deploy nem instalação.
- A rodada tratou achados reproduzíveis em persistência de runtime por pacote paralelo, recuperação de execuções incertas e supressão de alertas do HUD.

## Correções

1. **Checkpoints paralelos do MissionRunner:** serializa gravações de runtime por pacote dentro do runner, relê a execução durável sob lease e valida proprietário/token/intenção antes de alterar apenas o pacote de destino. Isso impede que cópias antigas de pacotes irmãos sobrescrevam checkpoints novos.
2. **Mesclagem após execução paralela:** retorna ao run pai tanto o ID persistido pelo callback quanto `ExecutionResult.RuntimeID`, antes da tentativa de reload de merge. Se a leitura falha transitoriamente, os IDs conhecidos não são apagados na gravação de incerteza. O merge durável continua cercado por lease e identidade do dispatch.
3. **Falha após iniciar runtime:** uma violação de `AllowedFilePatterns` encontrada após o launch mantém o runtime ID, saída e falha no resultado, permitindo reconciliação posterior.
4. **Dispatch/review sem runtime ID durável:** faz preflight de todos os itens incertos antes de parar qualquer runtime conhecido. Um Agent ou workspace que ainda corresponde a sessão viva bloqueia recuperação, mas nunca é inferido como alvo de stop. Quando não há candidato vivo, o fluxo pode prosseguir com confirmação humana de resultado externo.
5. **Comparação de workspace:** preserva diferenças de maiúsculas/minúsculas em Linux; usa comparação sem distinção de caixa em Windows/macOS.
6. **HUD e watcher de alertas:** episódio novo não é marcado como consumido enquanto a categoria estiver opt-out/quiet ou o fallback estiver suprimido pelo NEX hub. Após uma tentativa permitida, a deduplicação continua evitando notificações repetidas.

## Evidências e validação

| Verificação | Resultado |
|---|---|
| `make quality GO_TAGS=gtk3` | PASS; `golangci-lint` 0 issues, `go test ./...`, Vitest 278 arquivos / 1.754 testes, contrato de versão 1.0.1 |
| `make security GO_TAGS=gtk3` | PASS; `No vulnerabilities found` |
| `go vet -tags=gtk3 ./internal/nexus/runner ./internal/nexus ./cmd/nexus-hud` | PASS |
| Race direcionado em runner, Nexus e HUD | PASS; cobre checkpoints de irmãos, falha transiente de leitura, fallback por `ExecutionResult.RuntimeID`, preflight de review e supressão de atenção |
| `git diff --check` | PASS |
| `node scripts/docs-verify.mjs --defer-visual-provenance` | PASS; 326 Markdown e 33 arquivos/assets requeridos antes deste relatório |
| `node scripts/docs-verify.mjs` | BLOCKED; proveniência visual stale e alterações visuais locais sem atestado exact-SHA |

Os testes focados novos incluem `TestParallelPackageRuntimeCheckpointsMergeWithoutLosingSiblings`, `TestParallelPackageRuntimeCheckpointsSurviveMergeReadFailure`, `TestParallelPackageRuntimeResultsSurviveMergeReadFailure`, `TestConfirmMissionRunRuntimesStoppedPreflightsUncertainReviewByAgentAndWorkspace`, `TestMissionRuntimeWorkspaceMatchingPreservesCaseOnLinux` e os casos de retry/deduplicação `TestHUDAttentionMonitor*`.

## Revisão independente via Nexus Claude

Claude revisou somente o escopo de runtime paralelo, recuperação de dispatch/review incerto e supressão do HUD. A revisão anterior destacou lacunas no teste do fallback de `ExecutionResult.RuntimeID` e no preflight específico para reviews. Foram acrescentados testes para ambos e executado novamente o caso de review com `-race`. O parecer final e sua saída bruta estão em [artefato Claude](../../.omx/artifacts/claude-runtime-hud-final-20261226.md).

## Limitações e gates restantes

- A proveniência visual padrão não certifica a worktree atual; capturas ou manifesto não foram inventados para contornar o gate.
- A confirmação humana continua necessária para dispatch sem identidade durável quando não existe runtime candidato vivo. Uma correspondência viva de Agent/workspace bloqueia mesmo que possa ser uma sessão não relacionada; essa política é deliberadamente fail-closed.
- Esta verificação não valida dispositivos iOS/Android, leitor de tela físico, APNs/FCM/VAPID/STT/provider real, tráfego de produção nem adoção por usuários.
- `make quality` e testes em ambiente local não equivalem a homologação visual exact-SHA ou validação comercial. Manter release/piloto como não aprovados até os gates externos.

## Referências

- [Claude: revisão final runtime/HUD](../../.omx/artifacts/claude-runtime-hud-final-20261226.md)
- [Claude: hardening final da missão](../../.omx/artifacts/claude-superpowers-final-mission-review-20261226.md)
- [Comandos e resultados correntes](../VERIFY.md)
- [Estado de retomada](../HANDOFF.md)
