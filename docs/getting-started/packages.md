# Pacotes e artefatos nativos

A distribuição estável do Nexus v1 publica somente artefatos **Linux amd64**.
Windows, macOS e Linux arm64 permanecem fora da matriz suportada até existir
certificação nativa correspondente.

## Linux amd64 — DEB

O GoReleaser gera DEB via [`.goreleaser.yaml`](../../.goreleaser.yaml).

- artefato: `nexus_*_linux_amd64.deb`;
- binário: `/usr/local/bin/nexus`;
- CI instala o DEB em Ubuntu, executa `nexus version`, remove o pacote e
  verifica que o comando desapareceu;
- o DEB da v1.0.1 contém só a CLI. Nas próximas versões com Desktop e HUD
  liberados, o mesmo DEB traz os três e exige Ubuntu 24.04 / Debian 13 ou mais
  novo; veja [Instalação](installation.md).

### Debian / Ubuntu

```bash
sudo apt install ./nexus_*_linux_amd64.deb
nexus version
```

## Archive de CLI

A v1 publica:

- Linux amd64: `nexus_Linux_x86_64.tar.gz`.

O instalador assinado valida manifesto Ed25519, SHA-256 e a versão embutida no
binário antes da substituição.

→ [Instalação por script](installation.md)

## Desktop nativo

Os artefatos nativos Linux x86_64 previstos para a distribuição v1 são:

- Linux x86_64 Desktop: `nexus-desktop_Linux_x86_64.tar.gz`;
- Linux x86_64 HUD companion: `nexus-hud_Linux_x86_64.tar.gz`.

O instalador assinado valida os dois artefatos pelo mesmo manifesto e os coloca
lado a lado no diretório de instalação, pois o Desktop inicia o HUD vinculado
a partir desse local.

Windows e macOS possuem implementação no source, porém seus artefatos não são
publicados como parte da v1 estável.

→ [Suporte de plataformas](../operations/platform-support.md)

## Targets deferidos

Estes targets não fazem parte da promessa da v1:

- Linux arm64;
- Windows amd64/arm64;
- macOS amd64/arm64;
- RPM;
- NSIS;
- winget;
- DMG.

Arquivos preparatórios podem existir no source. Isso não é evidência de
distribuição.

## Regra de evidência

A presença de `packaging/*`, scripts de instalação ou de uma configuração de
build não prova suporte. A fonte de verdade é a combinação do workflow da
revisão, artifact gerado, smoke da mesma revisão e a matriz oficial de
[suporte de plataformas](../operations/platform-support.md).
