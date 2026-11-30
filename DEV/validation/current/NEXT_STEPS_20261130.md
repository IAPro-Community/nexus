# Fechamento NEXT_STEPS — 2026-11-30

## Calango — PR #235

- Consulta ao GitHub: [PR #235](https://github.com/IAPro-Community/calango/pull/235) está `closed` e `merged` em `develop`.
- Head `d25b9536bc178760f4d95f15514a20f481408374`; merge commit `a84befb208d382e72845b1a796c4abe036895917`.
- A lista de reviews não contém `APPROVED` (há somente um `COMMENTED` do autor), mas o merge já está concluído; não havia merge pendente para executar.

## Nexus — build, instalação e CLI

- Branch `release/v1.0.0`, source SHA `fdf85dbbafcf26db4e46124ea5b8e719aecbd52d`.
- `go build -o /home/desenvolvedor/bin/nexus ./cmd/nexus` passou com `GOCACHE=/tmp/nexus-go-build`. O cache padrão falhou com `permission denied`; o código não foi alterado.
- O binário foi movido para `/home/desenvolvedor/.local/bin/nexus`. SHA-256: `051d45b46f28781d35925c514f532421877269d79b4a5616dcd9dd1acea7f28b`.
- Backup do binário anterior: `/home/desenvolvedor/.local/state/nexus-install-backups/nexus-before-calango-next-steps-20261130T211127Z`.
- `nexus version --json`: Linux/amd64, Go 1.26.11, versão `dev`, commit `unknown` (build direto, sem ldflags de release).
- `command -v nexus` resolve para `/home/desenvolvedor/.local/bin/nexus`. `.profile` e `.bashrc` já incluem esse diretório; `.zshrc` carrega o script de PATH existente. Nenhuma configuração de shell precisou mudar.

## Quota e roteamento AGY

- `NEXUS_REAL_HOME=/home/desenvolvedor nexus usage --refresh --json` terminou com exit 0. O refresh consulta os providers configurados; o resumo aqui é somente AGY. Os três snapshots AGY foram `CACHED`/`CLI_OUTPUT` e recentes.
- Perfil AGY 1: Gemini semanal 1%, 5h 100%; grupo Claude/GPT semanal 0%, sem janela 5h.
- Perfil AGY 2: Gemini semanal 0%, sem janela 5h; Claude/GPT semanal 74%, 5h 99%.
- Perfil AGY 3: Gemini semanal 0%, 5h 100%; Claude/GPT semanal 0%, sem janela 5h.
- `nexus agy:balanced --version` terminou com exit 1 e falhou fechado: nenhum perfil tem evidência 5h para todos os grupos de modelos conhecidos. Não houve prompt nem geração; rotação Gemini não foi comprovada.

## Claude

- `nexus claude:claude --version` passou (exit 0), selecionou o perfil explícito e retornou Claude Code `2.1.332`.
- Foi validado o caminho explícito do perfil sem enviar prompt. Não foi feita uma geração nem um ensaio de fallback durante uma execução AGY.

## Gate Go complementar

- `make lint:go` não existe neste checkout; o alvo definido é `make lint-go`.
- `make lint-go` não terminou: o `golangci-lint` falhou ao carregar `unsafe` (`package unsafe is not in std (/home/desenvolvedor/.local/go/src/unsafe)`). O build direto do CLI passou; lint permanece sem verificação.

## Estado

- Passos de build, instalação, PATH, refresh de quota e resolução explícita de Claude executados.
- Balanceamento AGY permanece bloqueado até as consultas do provider fornecerem evidência 5h atribuível para cada grupo de modelos. Release permanece **NO_GO**.
- Nenhum commit, push ou alteração de código foi feito.
