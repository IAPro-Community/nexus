# Instalação do Nexus

A [v1.0.1](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1) foi publicada
em 11/12/2026 para **Linux amd64** sob exceção de certificação (waiver).
O [registro de release](../release-status.md) identifica o commit
`7e110c64456309a8a8eb59259165fb8c45a1996c` e os hashes da CLI e do DEB.
Windows e macOS ficaram fora desta versão. As 48 obrigações do Agent Workspace v1
continuam sem certificação.

| Quero… | Documento |
| --- | --- |
| DEB e matriz de artefatos | [Pacotes e artefatos](packages.md) |
| Rodar no Docker (CLI + Web) | [Docker compatibilidade](docker-compat.md) |
| Compilar o source como desenvolvedor | [Build](../../BUILD.md) |
| Ver a matriz de suporte | [Suporte de plataformas](../operations/platform-support.md) |

## Versão de teste para Windows, Mac e Linux

A `1.1.0-beta.2` sai no canal de teste, **sem assinatura digital** e sem certificação de plataforma.
Ela não se atualiza sozinha: para atualizar, baixe e instale de novo. Seus projetos e dados ficam.

| Seu computador | Arquivo |
| --- | --- |
| Windows 10 ou 11 (x64) | [**Baixar para Windows**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-windows-amd64-setup.exe) |
| Mac com chip Apple | [**Baixar para Mac**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-arm64.pkg) |
| Mac com Intel | [**Baixar para Mac Intel**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-intel.pkg) |
| Ubuntu 24.04+ ou Debian 13+ | [**Baixar .deb**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.deb) |
| Fedora | [**Baixar .rpm**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.rpm) |
| Outro Linux x86_64 | [**Baixar .tar.gz**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.tar.gz) |

Os hashes estão em [SHA256SUMS.txt](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/SHA256SUMS.txt).

### Windows

1. Abra o arquivo baixado. Se o navegador segurar o download, escolha **Manter**.
2. No aviso "O Windows protegeu o computador", clique em **Mais informações** e em **Executar assim mesmo**.
3. Siga o instalador. Se faltar o WebView2, ele oferece o instalador oficial da Microsoft.
4. Abra **IAPro Nexus** no Menu Iniciar.

Para remover, use **Configurações → Aplicativos**.

### Mac

1. Abra o `.pkg`. O macOS recusa da primeira vez.
2. Abra **Ajustes do Sistema → Privacidade e Segurança** e clique em **Abrir Assim Mesmo**.
   Em versões mais antigas, clique no arquivo com a tecla Control e escolha **Abrir**.
3. Siga o instalador e abra **IAPro Nexus** em **Aplicativos**.

Para remover, rode `sudo nexus-uninstall` no Terminal.

### Linux

Abra o `.deb` ou o `.rpm` pela central de programas, ou rode na pasta do download:

```bash
sudo apt install ./nexus-preview-linux-amd64.deb    # Ubuntu e Debian
sudo dnf install ./nexus-preview-linux-amd64.rpm    # Fedora
```

Depois abra **IAPro Nexus** no menu de aplicativos. Para remover: `sudo apt remove nexus` ou
`sudo dnf remove nexus`. O `.tar.gz` traz os programas sem instalador: extraia numa pasta vazia e rode
`./nexus web`.

## Instalação binária

Na [página da versão](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1),
abra **Assets**. Confira a arquitetura com `uname -m` (`x86_64`). Baixe o arquivo
adequado e compare o resultado de `sha256sum` com o SHA-256 da publicação e do
[registro local](../release-status.md). Interrompa se o arquivo ou a referência
estiver indisponível ou se houver divergência. O checksum verifica os bytes.
O instalador oficial também autentica o manifesto assinado.

| Uso no Linux amd64 | Arquivo da v1.0.1 |
| --- | --- |
| CLI em distribuição compatível com DEB | `nexus_1.0.1_linux_amd64.deb` |
| CLI independente com Web local | `nexus_Linux_x86_64.tar.gz` |
| Aplicativo Wails | `nexus-desktop_Linux_x86_64.tar.gz` |
| HUD | `nexus-hud_Linux_x86_64.tar.gz` |

Para o DEB, na pasta do download, confira primeiro o resultado de
`sha256sum nexus_1.0.1_linux_amd64.deb`. Após confirmar a correspondência, use
o gerenciador de pacotes da sua distribuição. Em um sistema compatível com APT, execute
`sudo apt install ./nexus_1.0.1_linux_amd64.deb`.

### Pacote DEB completo (próximas versões)

O DEB da v1.0.1 contém só a CLI. A partir da próxima versão publicada **com os
artefatos de Desktop e HUD liberados**, um único `nexus_<versão>_linux_amd64.deb`
traz CLI, Desktop, HUD e os atalhos no menu. Não é preciso instalar Go, Node nem
pacotes de desenvolvimento.

- Requisitos: Ubuntu 24.04 ou Debian 13, ou mais novos, em `x86_64`.
- Abra o arquivo com a Central de Aplicativos, ou rode, na pasta do download,
  `sudo apt install ./nexus_<versão>_linux_amd64.deb`. O gerenciador baixa as
  bibliotecas necessárias.
- Se você já usava uma instalação em `~/.local/bin`, rode antes o `uninstall.sh`
  dela, sem `--purge-data` para manter os dados. Não apague só os binários: os
  atalhos antigos têm prioridade sobre os do pacote e deixariam o menu quebrado.
  Se você usava o serviço ou a abertura automática do HUD, ative-os de novo
  depois de instalar o pacote (`nexus service install` para o serviço).
- Para atualizar, baixe o `.deb` da versão nova e instale da mesma forma: não há
  repositório APT, então `apt upgrade` não encontra versões novas.
- Quem usa o DEB da CLI no Ubuntu 22.04 ou Debian 12 deve passar para a CLI
  independente (`.tar.gz`): o DEB completo não instala nessas versões.
- Para remover: `sudo apt remove nexus`. Seus projetos e dados ficam.
- Em servidor sem interface gráfica, prefira a CLI independente: o DEB completo
  instala também o GTK e o WebKitGTK.

Para a CLI independente, confira `sha256sum nexus_Linux_x86_64.tar.gz`,
extraia o arquivo em uma pasta vazia e use `./nexus` a partir do diretório do binário.
Confira `nexus version --json` e inicie `nexus web`. Adicione uma pasta e abra
**Terminal do Projeto** sem conta de IA. O [guia rápido](../quick-start.md)
mostra como verificar o destino e retomar uma sessão ativa.

## Windows e macOS

A v1.0.1 publicada continua limitada a Linux amd64. O fluxo de release do source
agora exige evidência nativa e os quatro instaladores/plataformas no manifesto;
ele não aceita mais a exceção anterior que publicava somente Linux. A
[matriz de suporte](../operations/platform-support.md) continua marcando como
pendente qualquer plataforma cujo SHA não tenha passado pela certificação.

### Windows amd64

O instalador preparado pelo source é `nexus-setup-Windows_x86_64.exe`. A certificação exige
Authenticode válido, timestamp, build Wails nativo, testes ConPTY/Named Pipe
e validação da instalação, versão, diagnóstico e desinstalação.

### macOS arm64

O pacote preparado pelo source é `nexus-installer_Darwin_arm64.pkg`. Ele cobre
macOS Apple Silicon (arm64). A certificação exige
Developer ID, notarização Apple, stapling, Gatekeeper, build Wails nativo,
testes PTY/socket e validação do ciclo de instalação.

Para distribuir a versão seguinte, a release deve incluir esse PKG assinado e
notarizado. Depois de instalado, abra IAPro Nexus em **Aplicativos**; o endereço
local é exibido em **Bem-vindo → Sistema e versões**. A inicialização automática
é opcional e pode ser habilitada nessa mesma tela.

## O que o instalador verifica

A instalação é fail-closed:

```text
update-manifest.json
  + update-manifest.sig
          |
          v
Ed25519 com trust root embutida
          |
          v
SHA-256 do artifact
          |
          v
extração segura
          |
          v
nexus version --json
          |
          v
versão interna == versão solicitada
          |
          v
substituição do binário
```

Se assinatura, hash, artifact, extração ou versão interna divergirem, o binário
não é aceito.

A chave pública e o key ID usados pelo build de release são versionados em
`UPDATE_PUBLIC_KEY` e `UPDATE_KEY_ID`; o workflow de publicação falha quando
os secrets protegidos divergem desses contratos.

## Upgrade

```bash
nexus update check
nexus update
```

Para voltar à versão que estava instalada antes da última atualização:

```bash
nexus update rollback
```

O comando troca só o programa. Se a versão nova já tiver alterado o banco, a
anterior pode não mostrar alguns dados. Antes de alterar o banco, o Nexus guarda
uma cópia ao lado dele, e `nexus doctor` diz qual usar se ele não abrir.

Instalações gerenciadas por pacote não são sobrescritas silenciosamente pelo
self-updater.

Para migrar deliberadamente de beta para stable, use a versão stable pinada com
o instalador assinado ou `nexus update --channel stable` quando o cliente
suportar troca de canal.

## Desinstalação

O método depende do pacote que foi efetivamente instalado. Use o desinstalador fornecido e verificado com aquele release; **não use URLs presumidas de versões anteriores**. Consulte a documentação da distribuição certificada antes de remover dados.

## Desenvolvimento a partir do source

A branch de desenvolvimento pode conter mudanças posteriores à publicação.

Requisitos para o fluxo manual abaixo: Go 1.26.12, Node.js 22, Bun 1.3.9, Git e Make. No Windows, `install.ps1 -BuildFromSource` compila diretamente com Bun + Go e **não exige GNU Make**.

```bash
git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git
cd nexus
bun install --cwd web --frozen-lockfile
make build
./nexus version
./nexus doctor
```

Builds de desenvolvimento e o source integrado não transformam uma plataforma
em suportada. A matriz pública muda somente depois da evidência exact-SHA.

## Diagnóstico

```bash
nexus doctor --json
```

No Docker, probes de Desktop e runtimes nativos podem aparecer como N/A.

## Próximo passo

[Primeiro projeto local](../quick-start.md)


## Homologação do candidato da linha v1

Para executar as verificações automatizáveis localmente, use o comando abaixo.

```bash
./scripts/homologate-beta.sh
```

No Windows:

```powershell
.\scripts\homologate-beta.ps1
```

A evidência é gravada por SHA em
`DEV/validation/local-beta/<VERSION>/<SHA>/<plataforma>/`. O script também gera a
lista de checks manuais que não podem ser simulados com segurança.

### Pasta personalizada no Windows (instalador PowerShell)

O instalador PowerShell registra os arquivos instalados e seus SHA-256 em
`.nexus-owned-files.json`. Em `-InstallDir` personalizado, ele recusa sobrescrever
um arquivo existente que não corresponda àquele registro. O desinstalador
preserva executáveis de outros programas, arquivos alterados e dados remanescentes.
Remove do PATH de usuário apenas uma entrada literal que essa instalação registrou
ter acrescentado, e somente se não sobrou uma pasta em uso. Uma entrada anterior ao
Nexus ou uma entrada sem comprovante fica intacta.

Instalações antigas em pastas compartilhadas que tenham apenas `.nexus-managed`
não são apagadas automaticamente. Revise esses arquivos ou instale em uma nova
pasta dedicada; não crie ou edite o registro de propriedade manualmente.

Para trocar entre o instalador PowerShell e o NSIS, desinstale usando o
mesmo instalador original ou escolha uma pasta nova. Um método não assume
a propriedade dos arquivos instalados pelo outro.
