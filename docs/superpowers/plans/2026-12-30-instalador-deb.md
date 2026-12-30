# Instalador .deb Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (ou subagent-driven-development) tarefa a tarefa. Passos com `- [ ]`.

**Goal:** um `.deb` único que entrega CLI, Desktop e HUD prontos para uso por quem não programa.

**Architecture:** o `nfpms` do GoReleaser passa a incluir os binários nativos já compilados pelo job `desktop-linux`, preparados em `.release-native/` antes do empacotamento. O processo completa o próprio PATH na partida.

**Tech Stack:** Go, GoReleaser v2.18.0 (nfpm), GitHub Actions, bash.

**Spec:** `docs/superpowers/specs/2026-12-30-instalador-deb-design.md`

## Global Constraints
- Branch `release/v1.0.0`, Conventional Commits.
- Somente linux/amd64; glibc >= 2.39; build nativo com `-tags production,gtk3`.
- `Depends` exatos: `libc6 (>= 2.39)`, `libgtk-3-0t64 | libgtk-3-0`, `libwebkit2gtk-4.1-0`, `libsoup-3.0-0`, `libx11-6`.
- Binários em `/usr/local/bin`, com `.nexus-deb`.
- Sem anúncio em `featureAnnouncements.ts`: empacotamento e PATH não criam superfície na interface.

## Review Focus
1. Máquina com `~/.local/bin/nexus` antigo: o usuário continua rodando o antigo; a documentação diz como remover.
2. Ubuntu 22.04 / Debian 12: o `apt` recusa a instalação, em vez de instalar algo que não abre.
3. Remover o pacote com o serviço ativo: a unidade é ignorada, sem laço (Tarefa 2).
4. `nvm` com várias versões: vale a mais nova (Tarefa 1).
5. Instalado por `.deb`, Desktop e HUD não se autoatualizam (Tarefa 3).

---

### Task 1: PATH das CLIs do usuário

**Files:** Create `internal/runtime/path.go`, `internal/runtime/path_test.go`; Modify `cmd/nexus/main.go`, `cmd/nexus-desktop/main.go`, `cmd/nexus-hud/main.go`.

**Interfaces — Produces:** `AugmentedPath(home, current string) string`; `EnsureCLIPath()` (aplica ao `PATH` do processo).

O SDK (`runtime.LookPath`) já acha as CLIs fora do PATH, mas os processos filhos herdam um PATH sem `node`, e CLIs npm começam com `#!/usr/bin/env node`.

- [ ] Teste `TestAugmentedPathAppendsExistingUserDirs`: home temporário com `.local/bin`, `.bun/bin`, `.nvm/versions/node/v9.0.0/bin` e `v22.17.0/bin`; `current="/usr/bin"`. Espera `/usr/bin` primeiro, depois as pastas existentes; do nvm só `v22.17.0`; pastas ausentes (`.opencode/bin`) fora.
- [ ] Teste `TestAugmentedPathIsIdempotent`: `AugmentedPath(home, AugmentedPath(home, p))` é igual a `AugmentedPath(home, p)`.
- [ ] `go test ./internal/runtime/` → FAIL (função inexistente).
- [ ] Implementar. Pastas: `.local/bin`, `.bun/bin`, `.opencode/bin`, `.cargo/bin`, `.npm-global/bin`, nvm mais nova (comparação numérica). Só acrescenta ao fim. Home = `service.RealHomeDir()`, ou parâmetro se houver ciclo de import.
- [ ] Chamar `EnsureCLIPath()` no início dos três `main`.
- [ ] `go test ./internal/runtime/ ./cmd/...` → PASS. Commit `fix(infra): completa o PATH com as pastas de CLIs do usuário`.

### Task 2: unidade do systemd após desinstalação

**Files:** Modify `internal/service/service.go` (`RenderSystemdUserUnit`); Test `internal/service/service_test.go`.

- [ ] Teste: a unidade gerada com `BinaryPath="/usr/local/bin/nexus"` contém `ConditionFileIsExecutable=/usr/local/bin/nexus` dentro de `[Unit]`.
- [ ] `go test ./internal/service/` → FAIL. Implementar. → PASS.
- [ ] Commit `fix(infra): serviço não reinicia em laço sem o binário`.

### Task 3: conteúdo do pacote

**Files:** Create `scripts/stage-linux-native.sh`, `scripts/verify-deb.sh`, `packaging/linux/com.iapro.nexus.desktop.desktop`, `packaging/linux/iapro-nexus-hud.desktop`; Modify `.goreleaser.yaml` (`nfpms`), `.gitignore`, `internal/update/installation_test.go`.

**Interfaces — Produces:** `scripts/stage-linux-native.sh <dir-com-tar.gz>` preenche `.release-native/` com `nexus-desktop`, `nexus-hud`, `nexus-icon-256.png`, `nex-hud-icon-256.png`. `scripts/verify-deb.sh <arquivo.deb>` sai 0 se o pacote está completo.

- [ ] Escrever `verify-deb.sh` (com `dpkg-deb`): exige os três binários em `./usr/local/bin/`, o marcador, os dois `.desktop` em `./usr/share/applications/`, os ícones em `./usr/share/icons/hicolor/256x256/apps/` e os `Depends` das Global Constraints.
- [ ] Rodar contra o `.deb` atual (`goreleaser release --snapshot --clean`) → FAIL por falta de `nexus-desktop`.
- [ ] `.desktop`: conteúdo igual ao que `install.sh:796-815` e `install.sh:95-115` geram, com `Exec=/usr/local/bin/...` e ícone por nome. `.gitignore`: `.release-native/` e `native-artifacts/`.
- [ ] `nfpms`: acrescentar `contents` e `dependencies`; escrever `stage-linux-native.sh`.
- [ ] Teste em `installation_test.go`: `nexus-desktop` e `nexus-hud` numa pasta com `.nexus-deb` são detectados como `MethodDEB` (se já passar, fica como proteção).
- [ ] `make build-desktop-wails build-hud-wails`, montar os `tar.gz`, preparar, gerar o snapshot e rodar `verify-deb.sh` → PASS.
- [ ] Commit `build(release): inclui Desktop e HUD no pacote deb`.

### Task 4: CI, release e homologação

**Files:** Modify `.github/workflows/ci.yml` (jobs `snapshot`, `package-smoke-deb`), `.github/workflows/release.yml`, `scripts/homologate-beta.sh:221-245`.

- [ ] `snapshot`: baixar `desktop-linux-${{ github.sha }}` e chamar `stage-linux-native.sh` antes do GoReleaser; depois rodar `verify-deb.sh`.
- [ ] `release.yml`: mover "Promote exact-SHA Linux desktop artifact" para antes do GoReleaser e preparar em seguida.
- [ ] `homologate-beta.sh`: compilar e preparar os nativos antes do `goreleaser release`.
- [ ] `package-smoke-deb` (`ubuntu:24.04`): `apt-get install -y "$deb"` (sem `dpkg -i`); `nexus version`; `ldd` de `nexus-desktop` e `nexus-hud` sem `not found`; `desktop-file-validate` nos dois atalhos; remoção apaga os três binários.
- [ ] Validar o YAML e rodar localmente o mesmo smoke num contêiner `ubuntu:24.04`, se houver Docker; senão, registrar que só a CI valida.
- [ ] Commit `ci(release): empacota e testa o deb completo`.

### Task 5: documentação e aceite

**Files:** Modify `README.md` (instalação no Linux).

- [ ] Instruções: baixar o `.deb`, abrir com a Central de Aplicativos ou `sudo apt install ./nexus_*_amd64.deb`; requisitos (Ubuntu 24.04+); remover cópia antiga em `~/.local/bin`.
- [ ] Aceite em Ubuntu limpo (VM): instalar com dois cliques, abrir Nexus e HUD pelo menu, iniciar uma CLI instalada via nvm, desinstalar. Sem VM, marcar NO_GO e não declarar o instalador homologado.
- [ ] Commit `docs(release): instalação pelo pacote deb`.
