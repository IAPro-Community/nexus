<p align="center">
  <img src="nexus-logo.png" alt="IAPro Nexus" width="320">
</p>

<h1 align="center">IAPro Nexus</h1>

<p align="center"><strong>Retome o trabalho no projeto certo e confira o resultado no terminal.</strong></p>

<p align="center">
O Nexus organiza terminais locais e agentes de programação por projeto.
Você pode começar sem conta de IA e conectar um provedor quando precisar.
</p>

<p align="center">
  <a href="docs/TLDR.md">TL;DR</a> ·
  <a href="docs/quick-start.md">Quick Start</a> ·
  <a href="docs/product/how-it-works.md">Como funciona</a> ·
  <a href="docs/README.md">Documentação</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a>
</p>

## Baixar

Versão de teste `1.1.0-beta.1`, **sem assinatura digital**: o Windows e o Mac avisam antes de abrir
([como liberar](docs/getting-started/installation.md#versão-de-teste-para-windows-mac-e-linux)). Não se atualiza sozinha.

| Seu computador | Arquivo |
| --- | --- |
| Windows 10 ou 11 | [**Baixar para Windows**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-windows-amd64-setup.exe) |
| Mac com chip Apple | [**Baixar para Mac**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-arm64.pkg) |
| Mac com Intel | [**Baixar para Mac Intel**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-macos-intel.pkg) |
| Ubuntu 24.04+ ou Debian 13+ | [**Baixar .deb**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.deb) |
| Fedora | [**Baixar .rpm**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.rpm) |
| Outro Linux x86_64 | [**Baixar .tar.gz**](https://github.com/IAPro-Community/nexus/releases/download/channel-preview/nexus-preview-linux-amd64.tar.gz) |

Depois de instalar, abra o **IAPro Nexus**, escolha uma pasta, escolha a IA e use-a no terminal.

## TL;DR

Prefere a versão estável anterior, só para Linux? [**Baixe a v1.0.1 para Linux amd64**](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1)
ou siga o [guia de instalação](docs/getting-started/installation.md) para conferir o pacote DEB ou a CLI.
A publicação de 11/12/2026 (`7e110c64`) teve uma exceção de certificação (waiver).
Windows e macOS ficaram de fora. A certificação das 48 obrigações do Agent Workspace v1
continua pendente. Veja o [status da release](docs/release-status.md).

## Primeiro projeto sem conta de IA

1. Com a CLI instalada, execute `nexus web` e abra o endereço local exibido.
2. Adicione a pasta de um projeto e abra **Terminal do Projeto**.
3. Confira a pasta com `pwd`. Em um repositório Git, execute `git status --short --branch`.
4. Recarregue a página com o processo ativo. Retome o terminal e confira a saída antes de repetir qualquer comando.

Uma sessão encerrada precisa ser aberta de novo. Para usar IA, escolha **Abrir IA no terminal**
com um provedor configurado. O uso pode gerar cobrança. Composer, Flow e Missions
são recursos opcionais. Veja o [passo a passo](docs/quick-start.md).

### Compilar a versão em desenvolvimento

Use Go 1.26.12, Node.js 22, Bun 1.3.9, Git e Make. A branch de desenvolvimento
pode conter mudanças posteriores à distribuição publicada. Confira o commit com
`git rev-parse HEAD` e consulte o [guia de compilação](BUILD.md).

```bash
git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git
cd nexus
bun install --cwd web --frozen-lockfile
make build
./nexus version --json
./nexus web
```

A interface Web usa loopback. Mantenha o endereço de acesso em sigilo.
A edição de `/etc/hosts` é opcional e desativada por padrão.

![Visão geral do Nexus v1](docs/assets/diagrams/nexus-v1-overview.svg)

## Veja o produto

> **Captura histórica:** a imagem foi produzida em fixture sintética de SHA anterior às últimas modificações visuais. Para homologação, siga [recaptura de evidências](docs/operations/visual-evidence.md).

![Workspace real do Nexus em fixture sintética](docs/assets/screenshots/workspace-overview.png)

O [tour visual](docs/product/visual-tour.md) contém as principais superfícies
capturadas automaticamente. Screenshots reais e diagramas conceituais têm
classificações diferentes e não substituem certificação de plataforma.

## Como escolher o modo de trabalho

| Situação | Modo | Requisito |
| --- | --- | --- |
| correção pequena, debugging, exploração | **Direct** (Core padrão) | Ativo por padrão (sem flags adicionais) |
| planejamento estruturado / intenção | **Composer** (Avançado) | ligado; Configurações → Recursos |
| revisão de etapas e dependências | **Flow** (Avançado) | ligado; Configurações → Recursos |
| execução supervisionada com gates | **Mission** (Avançado) | ligado; Configurações → Recursos |
| metodologia, skills e gates externos | **Maestro** (Sidecar) | Opcional (runtime Maestro v1) |

### Recursos ligados por padrão

Os recursos gerais vêm ligados. Em **Configurações → Recursos**, cada um tem a sua chave, e a escolha vale para o Nexus inteiro.

- **Composer, Flow e Missions:** planejar, revisar em etapas e executar com vários agentes. Trabalham juntos: sem um deles, os três saem do menu.
- **Parallel Challenge e Comparison Lab:** a mesma tarefa para mais de um agente ou provedor, para comparar.
- **Voice Actions:** ditado e comandos de voz.
- **NEX Proactivity:** sugestões do NEX no HUD.
- **Design Inspect, Visual Diff e Device Preview:** ferramentas do navegador do Nexus.
- **Smart Layouts:** organização automática das janelas.
- **Nex 2.0:** o HUD nativo do Desktop. Não tem chave na tela; para desligar, inicie o Nexus com `NEXUS_FEATURE_NEX_V2=false`. A validação visual em Windows e macOS ainda está pendente.

Quem inicia o Nexus pode fixar a escolha: `NEXUS_FEATURE_<NOME>=true` ou `=false` vence a tela, e `NEXUS_FEATURES_ENABLED=false` desliga todos. O estado de cada um também sai em `GET /api/v1/system/features`.

![Fluxo ponta a ponta](docs/assets/diagrams/nexus-v1-flow.svg)

## O modelo da v1

### Agent ≠ provider

Um **Agent** é uma identidade persistente. Codex, Claude, AGY, OpenCode
e outros executores são recursos que podem ser selecionados conforme
capacidade, policy e disponibilidade.

```text
Agent
 ├─ AgentSpec
 ├─ AgentRevision
 └─ RuntimeGeneration
      └─ ProviderSession
```

Isso evita acoplar o papel do trabalhador a um provider específico.

### WorkPlan é a fonte de verdade

Composer transforma intenção em um artefato estruturado. O **WorkPlan** é o
plano semântico/versionado. O **Flow** é a projeção visual e editável desse
mesmo plano.

Não existe um segundo scheduler ou um segundo formato de plano escondido na UI.

### GO é um boundary real

**GO** autoriza uma revisão específica do plano. A partir daí, a Mission executa
essa revisão sob políticas, isolamento, gates e evidência.

### Mission conclui por evidência

O runtime não aceita “done” textual como sucesso. Uma Mission pode exigir:

- testes;
- verificações;
- review independente;
- artifacts;
- critérios de aceite;
- ausência de intervenção pendente;
- Definition of Done global.

O estado final é `COMPLETED_VERIFIED`.

## Coordenação entre Agents

Agents podem solicitar contexto, artifact, revisão ou trabalho auxiliar por um
protocolo fechado:

- `NEED_INFO`;
- `ARTIFACT_REQUEST`;
- `REVIEW_REQUEST`;
- `DELEGATE`.

Toda coordenação passa pelo `MissionRunner`. O Nexus tenta memória/receipts
antes de criar outra execução e bloqueia replay quando não consegue provar
segurança.

![Coordenação entre Agents](docs/assets/diagrams/nexus-v1-agent-coordination.svg)

→ [Como funciona a coordenação](docs/product/agent-coordination.md)

## Segurança e guardrails

A v1 opera com **fail closed**:

- push/deploy não são permissões implícitas;
- reviewers/investigators são read-only por padrão;
- escrita paralela usa worktrees isolados;
- dispatch externo desconhecido não é repetido cegamente;
- ausência de evidência não vira sucesso;
- retries e no-progress são limitados;
- mudanças materiais podem exigir intervenção humana.

→ [Guardrails](docs/architecture/guardrails.md) ·
[Segurança](docs/security.pt-BR.md)

## Nexus e Maestro

```text
Nexus   → execução, Agents, runtimes, providers, workspaces, UX e evidência
Maestro → metodologia, skills, risco, gates e políticas de verificação
```

O [Orquestrador Maestro](https://github.com/IAPro-Community/Orquestrador-Maestro)
é opcional. Sem ele, Direct, Agents, Composer, Flow e Mission continuam sendo
capacidades do Nexus.

## Mascote oficial: NEX

O mascote oficial do IAPro Nexus é **NEX**: robô frontal, flutuante, com visor expressivo, núcleo luminoso e quatro módulos orbitais, em **pixel art retrofuturista 32-bit-inspired**. A arte Compact da linha v1 está integrada à apresentação nativa Mascote do HUD, preservando o logotipo Nexus como marca principal.

O componente `NexPixelSprite.tsx` é a fonte editável do desenho; o build web também exporta SVGs estáticos (`/nex/nex-{idle,working,warning,offline}.svg`) a partir da mesma arte para documentação e divulgação. A versão visual **Standard/Hero** permanece uma evolução de asset, não uma funcionalidade prometida na v1.

→ [Direção visual oficial de NEX](docs/design/NEX_32BIT_VISUAL_CONTRACT.md) · [HUD / status e homologação](docs/product/hud-guardian-v1.md)

## Nexus HUD

> **Introduzido na linha beta.7 e integrado ao source beta.10.** O HUD não é
> anunciado como feature multiplataforma certificada sem evidência nativa do SHA de publicação.

**Seu Nexus, sempre visível.** O Nexus HUD projeta o estado operacional já
mantido pelo Core — Capacity Monitor, ResourceScheduler, Cost Intelligence,
Agents e Missions — em duas superfícies:

- **Web HUD:** barra/widget persistente no Nexus Web OS, com adaptação mobile;
- **Desktop HUD:** gadget nativo Wails independente da janela principal.

O HUD é uma projeção, não um segundo monitor. Ele não executa provider probes,
não recalcula routing no frontend, não estima custo sem evidência e não usa LLM.

```text
Capacity + Scheduler + Cost + Agents + Missions
                    ↓
              HUD Projection
               ↙          ↘
        Desktop HUD      Web HUD
```

Rollout inicial: feature flag `hud`, desligada por padrão. Consulte
[produto e limitações](docs/product/hud.md).
## Superfícies

| Superfície | Uso principal |
| --- | --- |
| **Web** | operação visual local, Projects, Agents, Composer, Flow e Missions |
| **Desktop** | shell nativo quando a plataforma possui evidência correspondente |
| **CLI** | automação, diagnóstico, scripting, execução headless e terminal |

A v1.0.1 inclui CLI, desktop Wails e HUD para Linux amd64. A certificação
nativa nas três plataformas segue pendente. Veja [Suporte de plataformas](docs/operations/platform-support.md).

## Documentação

| Quero… | Documento |
| --- | --- |
| usar agora | [Quick Start](docs/quick-start.md) |
| entender o produto inteiro | [Como funciona](docs/product/how-it-works.md) |
| ver interfaces reais | [Tour visual](docs/product/visual-tour.md) |
| entender Composer | [Composer](docs/product/composer.md) |
| entender Flow | [Flow](docs/product/flow.md) |
| entender Missions | [Missions](docs/product/missions.md) |
| entender Agents | [Agents](docs/product/agents.md) |
| entender coordenação dinâmica | [Coordenação entre Agents](docs/product/agent-coordination.md) |
| entender arquitetura | [Arquitetura](ARCHITECTURE.md) |
| operar/diagnosticar | [Operação](docs/operations/README.md) |
| consultar CLI | [CLI](docs/cli/README.md) |
| verificar funcionalidades | [Matriz](docs/reference/feature-matrix.md) |
| contribuir | [CONTRIBUTING](CONTRIBUTING.md) |

A entrada canônica é [docs/README.md](docs/README.md).

## Honestidade operacional

O Nexus diferencia estados como `LIVE`, `CACHED`, `ESTIMATED`,
`UNKNOWN`, `VERIFIED` e `UNVERIFIED`. Documentação, UI e release gates não
devem transformar ausência de evidência em um resultado positivo.

Capturas reais do produto ficam em `docs/assets/screenshots/` com manifesto.
Diagramas conceituais ficam em `docs/assets/diagrams/`.

## Status de release

As seções técnicas descrevem o código em desenvolvimento. Confira os artefatos
e as exceções de cada versão antes de escolher o que instalar.

→ [Status autoritativo](docs/release-status.md)

## Comunidade, open source e financiamento

**Visão:** Nexus Community completo, aberto e independente, com Composer,
Flow, Missions, agentes e terminal sem limites artificiais de assinatura.
Doações, patrocínios, hospedagem opcional e suporte empresarial poderão
sustentar o projeto; provedores externos de IA podem cobrar pelo uso.

**Licença vigente:** [Apache License 2.0](LICENSE) — desde 2026-12-08. Forks,
modificações e uso comercial são permitidos nos termos da Apache-2.0; contribuições
passam a ser licenciadas sob a mesma licença.

- [Plano para migração open source](docs/legal/OPEN_SOURCE_TRANSITION.md)
- [Licenciamento vigente](docs/legal/LICENSING.md)
- [Como participar e contribuir](CONTRIBUTING.md)
- [Forks e melhorias upstream](docs/community/FORKS_AND_UPSTREAM.md)
- [Governança e revisões](GOVERNANCE.md)
- [Identidade e marca](docs/legal/TRADEMARK_POLICY.md)
- [Financiamento voluntário](docs/community/FUNDING.md)
- [Licenças de terceiros](docs/legal/THIRD_PARTY_NOTICES.md)

Abertura jurídica, publicação de código e distribuição certificada são
processos distintos: [checklist de publicação](docs/PUBLICATION_CHECKLIST.md).
