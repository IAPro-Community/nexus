# AS-IS · Nexus 8b6eb504

[Rastreamento e referências](../07-architecture-audit.md). As linhas tracejadas mostram o caminho previsto após a barreira observada no teste [ENG-01](../evidence/eng-maestro.md).

```mermaid
flowchart LR
  CLI[CLI e TUI] --> Core[Nexus Go]
  UI[Web e superfícies Wails] --> HTTP[Servidor e sessão]
  HTTP --> Core
  HTTP --> WS[Terminal WebSocket e broker]
  WS <-->|IPC| Host[SessionHost e PTY]
  Core --> Launcher --> Host
  Host --> Provider[Processo de provedor]
  Launcher --> Registry[Registro de runtimes]
  Core --> Runner[MissionRunner local]
  Runner --> Exec[Executor local] --> Launcher
  Core --> Store[Store SQLite]
  Runner --> Store
  Core --> SDK[IAPro SDK em processo]
  HTTP --> Submit[Admissão Flow bloqueada]
  Submit -.-> Bridge[Cliente Bridge]
  Bridge -.-> Maestro[Fila e worker Maestro]
```
