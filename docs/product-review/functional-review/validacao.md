# Homologação local e reprodução

Código `fa961b0c`, Linux amd64. [Execuções selecionadas, duração em segundos, testes pulados e axe](gates.json). Os tempos medem este ambiente com processos concorrentes. Não representam um benchmark do produto.

| Gate | Resultado e evidência |
|---|---|
| Build e execução local | PASS. `finalBuild`, `finalNative`, `acceptLocalBuild`, `acceptLocalVersion`. Web servido pela CLI. Desktop e HUD compilados. |
| Qualidade, tipagem e arquitetura de estilos | PASS. `finalQuality` e `finalStyle`. Formatação, ESLint, Stylelint, TypeScript, lint Go, contrato de versão, allowlist e tokens. |
| Suítes | PASS no escopo executado. 231 arquivos Vitest com 1.374 testes. 80 pacotes Go com resultado ok, 3.483 PASS de primeiro nível e 23 SKIP. O Go reutiliza cache. Avisos de act em testes React continuam presentes. |
| Concorrência | PASS. `finalRace` cobre quatro pacotes com seleção abaixo. Sem extrapolar para todos os testes do repositório. |
| Segurança e dependências | PASS nos controles executados. `finalVet`, `finalMod`, `finalLock` verificaram vet, govulncheck, integridade dos módulos e bun audit. As varreduras não apontaram vulnerabilidades no escopo analisado. |
| Integridade funcional e UX | PASS nos 12 roteiros locais `accept-*` listados no comando. Primeiro acesso, preferências, projeto, PTY, sessão móvel, controles de contas, resets simulados, isolamento, snapshots, configurações, Composer e Flow. |
| Acessibilidade | PASS no limite definido por local-first. Oito estados verificados sem violações sérias ou críticas. Três estados com alerta moderado de região e verificações inconclusivas requerem inspeção manual. |
| Recuperação | PASS. `acceptRestore` testou banco temporário com WAL e backup do esquema 44 até o 57. [Contagens e tempos](restauracao.json). |
| Evidência visual local | PASS. `acceptCapture` gerou dez capturas sintéticas. [Manifesto](../../assets/screenshots/manifest.json) preserva a proveniência própria da captura nativa. Os testes de identidade NEX-ID-v1 indicam FROZEN. A política de entrega registra quatro gates aprovados e sete dispensas. Isso não comprova paridade visual ou autorização de publicação. |
| Instalação e compatibilidade externas | BLOCKED. Sem execução nativa em Windows/macOS, testes de dois clientes reais, credenciais de provedores ou instalador assinado neste SHA. [Limites da release](../evolution/quality.md). |
| Publicação | BLOCKED. Sem SHA publicado autorizado ou E2E visual sobre esse SHA. Nenhuma alteração no site, produção ou identidade NEX. |

Os testes com perfis e saldos sintéticos validam controle local e recuperação. O [ensaio de aprovação](../../../web/scripts/e2e-maestro-review.mjs) observou revisão 2 com cinco tarefas, prévia 200, tentativa sem consentimento 403 e invalidação por alteração de orçamento. Nenhuma submissão, execução ou agente foi criado nesse cenário. A validação de entrada do chat usa HTTP local e SQLite temporário. A autorização e a contabilização em um serviço externo permanecem fora dessa prova.

## Falhas intermediárias

1. Em `ac43df43`, `make quality` falhou em `TestWorkspaceChatPromotionRequiresConsentAndIsIdempotent`. O teste leu o resultado terminal antes do turno. CH3 passou quatro repetições junto à nova injeção de falha, depois passou na suíte final.
2. Ao reduzir uso de disco, usei temporários em `/dev/shm`. O [controle de caminhos](../../../internal/control/web/handlers_projects.go) rejeita a raiz `/dev`. Go 1.26 também usa GOTMPDIR para t.TempDir. A criação de projetos de teste devolveu HTTP 400. Voltei a diretórios comuns descartáveis para os projetos, sem alterar a guarda. Repeti o build, a suíte e o detector de corrida. O comando de uma rodada tinha ainda o nome do script Maestro grafado incorretamente. Executei o roteiro correto separadamente.
3. A documentação anterior apontava para código Web antigo. A captura foi refeita depois das mudanças e a validação do manifesto passou. As capturas locais não substituem certificação externa.

## Como repetir

Usar ambiente Linux descartável, sem credenciais nem CLIs de provedores configuradas. [Ferramentas e preparação](../evolution/quality.md) incluem Go 1.26.12, Bun 1.3.9, Node 22.17, Chrome 159, GTK3 e WebKitGTK 4.1. O ensaio de restauração requer histórico local incluindo `7e110c64`. Na execução usei dependências Web já instaladas com lock inalterado. Em cópia nova, instalar com lock congelado. Executar os comandos na raiz de uma cópia isolada da release, pois alguns E2Es gravam artefatos DEV.

```bash
set -eu
export TMPDIR="$(mktemp -d /var/tmp/nexus-review.XXXXXXXX)"
unset GOTMPDIR
export NEXUS_LOCAL_USAGE=off
export PLAYWRIGHT_EXECUTABLE_PATH="$(command -v google-chrome)"
(cd web && bun install --frozen-lockfile)
make build build-desktop build-hud
./nexus --version
make quality
npm --prefix web run check:styles
make vet security
go mod verify
(cd web && bun audit)
go test -tags=gtk3 -race -count=1 ./internal/control/web ./internal/nexus ./internal/nexus/store ./internal/nexus/resets -run 'Test(GitMutations|HandleProjectGitCheckout|WorkspaceChat(Run|Answer|Promotion)|ChatPromotionSynthesis|MissionSchedules|NexMemory|NexPersonalMemory|ImportMaestroUsage|CostObservation|ResetExclusion|ResetDisable|ResetUnrelated)'
python3 -I scripts/test-store-restore.py
for suite in first-run-import local-first onboarding-accounts agent-terminal-follow resets mobile-flow workspace-snapshots surface-isolation hardening-verify composer-workspace composer-execution-spine maestro-review
do
  SKIP_BUILD=1 NEXUS_E2E_TIMEOUT_MS=50000 NEXUS_E2E_ARTIFACTS_DIR="$TMPDIR/$suite" node "web/scripts/e2e-$suite.mjs"
done
make docs-verify
(cd docs/product-review && sha256sum --quiet -c evidence/SHA256SUMS)
(cd docs/product-review/evolution && sha256sum --quiet -c SHA256SUMS)
(cd docs/product-review/functional-review && sha256sum --quiet -c SHA256SUMS)
```

Para regenerar evidências em cópia descartável do commit de código, disponibilizar o ffmpeg do Playwright e executar `SKIP_BUILD=1 npm --prefix web run docs:capture`. Para conferir os arquivos entregues, executar somente a verificação documental. O SHA de código antecede os commits de evidências.
