# Revisão dos alertas do CodeQL — 31/12/2026

Base: PR #275, commit `413a462e`, 247 alertas abertos (230 `go/path-injection`,
13 `go/allocation-size-overflow`, 3 em testes JS e 1 de cookie).

## Falhas reais corrigidas

| Falha | Efeito | Correção |
|---|---|---|
| `ProfileRoot` aceitava qualquer nome e `ValidateProfileName` aceitava `..` | Remover a conta `codex:..` apagava as contas de todos os provedores | `config.IsPathElement` em provedor, conta, runtime, checkpoint e linhagem (`ec2edf46`) |
| Erro de `ProfileHome` ignorado em 12 pontos | O agente poderia usar a pasta relativa `home` | O erro volta a quem chamou (`ec2edf46`) |
| `auto-configure` lia `api_key_file` antes de recusar | Quem tinha sessão, inclusive remota, descobria quais arquivos existem | Recusa antes de ler |
| `HostLogPath` usava o ID sem conferir | Leitura de `*.log` fora da pasta de logs | Mesma regra de nome |

Depois do primeiro commit, restaram 56 alertas. Um deles (`host_log.go`) foi
corrigido em seguida. Os outros 55 foram lidos um a um e dispensados.

## Dispensados

| Qtd. | Arquivos | Motivo registrado no GitHub | Alertas |
|---|---|---|---|
| 1 | `server.go` | Set only for a direct loopback request, which is plain HTTP on 127.0.0.1, where Secure would drop the cookie. HttpOnly and SameSite=Strict are set; other cookies use cookieSecure(). | 341 |
| 1 | `nexus.go` | The path is resolved with EvalSymlinks and must be inside the project root (filepath.Rel) before this stat; anything else falls back to the root. | 339 |
| 3 | `e2e-nex-research.mjs`, `e2e-nex-sources.mjs` | Assertion of a browser test over text on the screen. It makes no security decision about the URL. | 309, 310, 311 |
| 1 | `evidence.go` | Paths come from git, absolute and parent paths are skipped, and the content is only hashed. | 299 |
| 3 | `handlers_git.go` | dir is a project registered by the owner on loopback. Only .git/HEAD is read, and only a branch name or a short commit hash is returned. | 287, 288, 289 |
| 1 | `files.go` | Lstat used as a guard: it refuses symlinks and paths that are not filepath.IsLocal. | 286 |
| 1 | `factory.go` | api_key_file is refused by config validation and, since this review, by auto-configure before any read. Only a value written by the owner in the local config file gets here. | 279 |
| 4 | `launcher.go` | EndpointPath checks the runtime ID with config.IsPathElement and uses a fixed name otherwise (ec2edf46, TestEndpointNeverLeavesTheSocketFolder). | 266, 267, 268, 269 |
| 5 | `canonical_path.go`, `filesystem_identity_unix.go`, `launcher.go`, `project_application.go`, `sandbox.go` | Existence check (stat) of the workspace the owner registered or picked on loopback. No content is read or returned; callers refuse what is not a directory. | 48, 49, 199, 258, 265 |
| 7 | `browser_auto_mcp.go`, `tui_lock.go` | Path built from the isolated profile home. Provider and profile pass config.IsPathElement in ProfileRoot (ec2edf46), so it cannot leave the profile folder. | 84, 172, 193, 194, 195, 196, 264 |
| 1 | `composer_application.go` | Reached only after the session row with this exact ID was deleted; IDs are minted by the server. os.Remove on a folder works only when it is empty. | 257 |
| 13 | `conductor.go`, `delegation.go`, `intent_router.go`, `mission_executor.go`, `review.go`, `run_application.go`, `runtime.go` | Capacity hint: len() of slices or maps already in memory plus a small constant. It cannot overflow a 64-bit int before memory runs out. | 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 187 |
| 14 | `handlers_fs.go` | Folder picker of the owner: choosing any folder is the feature. Needs a session and is refused to remote devices (projectRegistrationAllowed). Returns names and git/tech hints, never file contents. mkdir also needs isWithinAllowedRoots. | 40, 41, 42, 43, 44, 45, 46, 47, 149, 150, 151, 152, 153, 154 |

O alerta 26 (`host_log.go`) continuou aberto após a correção e foi dispensado:
`HostLogPath` já confere o ID e usa um nome fixo quando ele é inválido
(`TestHostLogPathStaysInTheLogFolder`).
