# IAPro Nexus

**Retoma el trabajo en el proyecto correcto y comprueba el resultado en la terminal.**

Nexus organiza terminales locales y agentes de programación por proyecto. Puedes empezar sin cuenta de IA y conectar un proveedor cuando lo necesites.

<p align="center"><a href="README.md">Português</a> · <a href="README.en.md">English</a> · <strong>Español</strong></p>

## Descargar

Versión de prueba `1.1.0-beta.1`, **sin firma digital**: Windows y macOS avisan antes de abrirla
([cómo permitirla, en portugués](docs/getting-started/installation.md#versão-de-teste-para-windows-mac-e-linux)). No se actualiza sola.

| Tu computadora | Archivo |
| --- | --- |
| Windows 10 u 11 | [**Descargar para Windows**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-windows-amd64-setup.exe) |
| Mac con chip Apple | [**Descargar para Mac**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-arm64.pkg) |
| Mac con Intel | [**Descargar para Mac Intel**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-intel.pkg) |
| Ubuntu 24.04+ o Debian 13+ | [**Descargar .deb**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.deb) |
| Fedora | [**Descargar .rpm**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.rpm) |
| Otro Linux x86_64 | [**Descargar .tar.gz**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.tar.gz) |

En Windows elige **Más información → Ejecutar de todas formas**. En Mac abre **Ajustes del Sistema → Privacidad y seguridad → Abrir de todos modos**.

## TL;DR

¿Prefieres la versión estable anterior, solo para Linux? [**Descarga la v1.0.1 para Linux amd64**](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1)
o consulta la [guía de instalación](docs/getting-started/installation.md) para verificar el DEB o el archivo de la CLI.
La publicación del 11/12/2026 (`7e110c64`) tuvo una excepción de certificación (waiver).
Windows y macOS quedaron fuera. Sigue pendiente la certificación de las 48 obligaciones
de Agent Workspace v1. Consulta el [estado de la versión](docs/release-status.md).

## Empieza con una terminal local

1. Con la CLI instalada, ejecuta `nexus web` y abre la dirección local privada que aparece.
2. Añade una carpeta de proyecto y abre **Terminal del Proyecto**.
3. Comprueba la carpeta con `pwd`. En un repositorio Git, ejecuta `git status --short --branch`.
4. Recarga la página mientras el proceso siga activo. Vuelve a la terminal y revisa la salida antes de repetir un comando.

Si el proceso terminó, abre otra sesión. **Nueva Sesión IA** es opcional y requiere
un proveedor configurado que puede cobrar por el uso. Composer, Flow y Missions se activan por separado.

### Compilar la rama de desarrollo

Usa Go 1.26.12, Node.js 22, Bun 1.3.9, Git y Make. La rama puede incluir cambios
posteriores a la publicación. Consulta la [guía de compilación](BUILD.md).

```bash
git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git
cd nexus
bun install --cwd web --frozen-lockfile
make build
./nexus version --json
./nexus web
```

![Espacio de trabajo de IAPro Nexus](docs/assets/screenshots/workspace-overview.png)

## Web, Desktop y CLI

| Superficie | Mejor para |
| --- | --- |
| **Nexus Web** | Control, observación y administración local desde el navegador. |
| **Nexus Desktop** | Shell nativo Wails cuando existan evidencias de build y runtime para la plataforma. |
| **Nexus CLI** | Scripts, diagnóstico, operación headless y flujos de terminal. |

Consulta la [matriz de plataformas](docs/operations/platform-support.md) antes de considerar soportada una capacidad nativa.

## Explora

- [Mapa de documentación](docs/README.md)
- [Getting started (índice)](docs/getting-started/README.md)
- [Instalación nativa](docs/getting-started/installation.md)
- [Paquetes nativos](docs/getting-started/packages.md)
- [Docker (compatibilidad)](docs/getting-started/docker-compat.md)
- [Tour visual](docs/product/visual-tour.md)
- [Flujo directo](docs/product/direct.md)
- [Composer](docs/product/composer.md)
- [Flow](docs/product/flow.md)
- [Desktop](docs/desktop/overview.md)
- [Arquitectura](docs/architecture/overview.md)
- [Troubleshooting](docs/operations/troubleshooting.md)

La [integración con Maestro](docs/product/maestro.md) es opcional para el camino Direct. Las afirmaciones sobre soporte, uso y continuidad dependen de evidencias; las capacidades planeadas o experimentales están marcadas.

## Comunidad

[TL;DR](docs/TLDR.md) · [Documentación](docs/README.md) · [Seguridad](SECURITY.md) · [Soporte](SUPPORT.md) · [Gobernanza](GOVERNANCE.md) · [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) · [Apache-2.0](LICENSE)

**Licencia vigente:** [Apache License 2.0](LICENSE) — efectiva desde el
08/12/2026. Forks, modificaciones, redistribución y uso comercial están
permitidos según la licencia; las contribuciones al proyecto se licencian
bajo Apache-2.0.

**Objetivo comunitario:** Nexus Community completo, local, sin límites artificiales en Composer, Flow, Agents o Missions; financiación futura por donaciones, servicios opcionales y soporte empresarial. Los modelos/proveedores externos pueden tener costes propios.

[Plan de transición open source](docs/legal/OPEN_SOURCE_TRANSITION.md) · [Licenciamiento actual](docs/legal/LICENSING.md) · [Contribuciones](CONTRIBUTING.md) · [Forks y upstream](docs/community/FORKS_AND_UPSTREAM.md) · [Marca](docs/legal/TRADEMARK_POLICY.md) · [Financiación](docs/community/FUNDING.md) · [Avisos de terceros](docs/legal/THIRD_PARTY_NOTICES.md).
