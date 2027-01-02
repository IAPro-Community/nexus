# IAPro Nexus

**Return to the right project and verify your work in the terminal.**

Nexus groups local terminals and coding agents by project. Start without an AI account and connect a provider when you need one.

<p align="center"><a href="README.md">Português</a> · <strong>English</strong> · <a href="README.es.md">Español</a></p>

## Download

Test version `1.1.0-beta.2`, **not digitally signed**: Windows and macOS warn before opening it
([how to allow it, in Portuguese](docs/getting-started/installation.md#versão-de-teste-para-windows-mac-e-linux)). It does not update itself.

| Your computer | File |
| --- | --- |
| Windows 10 or 11 | [**Download for Windows**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-windows-amd64-setup.exe) |
| Mac with Apple chip | [**Download for Mac**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-arm64.pkg) |
| Mac with Intel | [**Download for Intel Mac**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-intel.pkg) |
| Ubuntu 24.04+ or Debian 13+ | [**Download .deb**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.deb) |
| Fedora | [**Download .rpm**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.rpm) |
| Other x86_64 Linux | [**Download .tar.gz**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.tar.gz) |

On Windows choose **More info → Run anyway**. On a Mac open **System Settings → Privacy & Security → Open Anyway**.

## TL;DR

Prefer the previous stable release, Linux only? [**Download v1.0.1 for Linux amd64**](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1)
or follow the [installation guide](docs/getting-started/installation.md) to verify the DEB or CLI archive.
The December 11, 2026 release (`7e110c64`) shipped under a certification waiver.
Windows and macOS were excluded. Certification of the 48 Agent Workspace v1 obligations
remains pending. See [release status](docs/release-status.md).

## Start with a local terminal

1. With the CLI installed, run `nexus web` and open the private local URL it prints.
2. Add a project folder and open **Project Terminal**.
3. Check the folder with `pwd`. In a Git repository, run `git status --short --branch`.
4. Reload the page while the shell is running. Return to the terminal and check its output before repeating a command.

An exited shell requires a new session. **New AI Session** is optional and requires
a configured provider that may charge for usage. Composer, Flow and Missions are opt-in.

### Build the development branch

Use Go 1.26.12, Node.js 22, Bun 1.3.9, Git and Make. The branch may contain changes
since the published release. See [build instructions](BUILD.md).

```bash
git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git
cd nexus
bun install --cwd web --frozen-lockfile
make build
./nexus version --json
./nexus web
```

![IAPro Nexus workspace](docs/assets/screenshots/workspace-overview.png)

<p align="center"><img src="docs/assets/promo/promo-nexus-hero.png" alt="IAPro Nexus — local workstation for coding agents" width="720"></p>

## Web, Desktop and CLI

| Surface | Best for |
| --- | --- |
| **Nexus Web** | Local browser control, observation and administration. |
| **Nexus Desktop** | Native Wails shell when the target platform has matching build/runtime evidence. |
| **Nexus CLI** | Scripting, diagnostics, headless operation and terminal workflows. |

See the [platform support matrix](docs/operations/platform-support.md) before treating a native capability as supported.

## Explore

- [Documentation map](docs/README.md)
- [Getting started index](docs/getting-started/README.md)
- [Signed native install](docs/getting-started/installation.md)
- [Packages and native artifacts](docs/getting-started/packages.md)
- [Docker compatibility](docs/getting-started/docker-compat.md)
- [Visual tour](docs/product/visual-tour.md)
- [Direct workflow](docs/product/direct.md)
- [Composer](docs/product/composer.md)
- [Flow](docs/product/flow.md)
- [Desktop](docs/desktop/overview.md)
- [Architecture](docs/architecture/overview.md)
- [Troubleshooting](docs/operations/troubleshooting.md)

The [Maestro integration](docs/product/maestro.md) is optional for the Direct path. Claims about support, usage and continuity are evidence-bound; planned or experimental capabilities are labeled as such.

## Community

[TL;DR](docs/TLDR.md) · [Docs](docs/README.md) · [Security](SECURITY.md) · [Support](SUPPORT.md) · [Governance](GOVERNANCE.md) · [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) · [Apache-2.0 License](LICENSE) · [Licensing guide](docs/legal/LICENSING.md)

**Current license:** [Apache License 2.0](LICENSE) — effective since 2026-12-08.
Forks, modifications, redistribution and commercial use are permitted under the
license terms; contributions sent to the project are licensed under Apache-2.0.

**Community direction:** a fully functional, local Nexus Community with Composer, Flow, agents and Missions, funded voluntarily and eventually through optional managed services and enterprise support—not paywalls on core functionality. External AI providers may charge their own fees.

[Open-source transition plan](docs/legal/OPEN_SOURCE_TRANSITION.md) · [Current licensing terms](docs/legal/LICENSING.md) · [Contributing](CONTRIBUTING.md) · [Forks and upstream](docs/community/FORKS_AND_UPSTREAM.md) · [Trademark/branding](docs/legal/TRADEMARK_POLICY.md) · [Funding](docs/community/FUNDING.md) · [Third-party notices](docs/legal/THIRD_PARTY_NOTICES.md).
