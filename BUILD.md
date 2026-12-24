# Build and release checks

[Release v1.0.1](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1)
shipped for **Linux amd64** on December 11, 2026, from
`7e110c64456309a8a8eb59259165fb8c45a1996c` under a native certification waiver.
Windows and macOS were excluded. Certification of the 48 Agent Workspace v1
obligations remains pending. See [release status](docs/release-status.md) and
[installation instructions](docs/getting-started/installation.md) for the published artifacts.

## Build the development branch

Use Go 1.26.12 (`go.mod` toolchain), Node.js 22 (`.nvmrc`), Bun 1.3.9
(`web/package.json`), Git and Make. The Go language directive is `go 1.25.0`.
Record the commit alongside the version because the development branch can
include changes after a release with the same version number.

```bash
git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git
cd nexus
git rev-parse HEAD
go version
node --version
bun --version
bun install --cwd web --frozen-lockfile
make version-check
make build
./nexus version --json
./nexus web
```

Open the private URL printed by the local Web server. Add a folder and open
**Project Terminal**. Check `pwd`, reload the page while the shell is running
and confirm the same session is available. No AI account is required.

| Target | Result |
| --- | --- |
| `make web` | Web assets ready to embed |
| `make build` | CLI at `./nexus` including the Web bundle |
| `make build-desktop` | Wails desktop app with native dependencies |
| `make build-hud` | Native HUD with platform dependencies |
| `make release-dry-run` | Local build and version checks only |

See the [platform matrix](docs/operations/platform-support.md) for native requirements.

## Version contract

`VERSION` is the canonical source version. The build injects the version,
commit and build date through `internal/buildinfo` linker flags.
[The verifier](scripts/verify-version-contract.go) compares `VERSION` with
`web/package.json` and the Git tag when present. It checks that Wails v3
and its Web runtime agree and rejects legacy per-app `wails.json` metadata.

## Release checks

```bash
make quality-full
node scripts/verify-release-docs.mjs
make docs-verify
make release-dry-run
```

`make quality-full` runs formatting, lint, type checks, Go and frontend tests,
version checks, race detection and security checks. Keep release evidence
tied to the exact commit. Review the [release workflow](.github/workflows/release.yml)
for CI, platform certification, signing and publication requirements.
A successful local build alone cannot certify a target.

## Troubleshooting

- If the version check fails, compare `VERSION`, the Web package version and
  the checked-out tag. Check Wails pins before changing a dependency.
- If Web compilation fails, confirm Node.js 22 with `node --version` and
  reinstall with the frozen Bun lockfile from the repository root.
- For Go failures, compare `go version` with the toolchain pin and run
  `go mod verify` to check cached modules.
