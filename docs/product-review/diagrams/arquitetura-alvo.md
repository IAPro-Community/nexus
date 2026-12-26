# TO-BE · Limites desejados

[Decisões propostas](../16-target-architecture.md). Blocos representam responsabilidades lógicas. Manter o processo local e o transporte existentes.

```mermaid
flowchart LR
  UI[Web CLI Desktop HUD] --> Adapter[Adaptadores tipados]
  Adapter --> Direct[Direct e retomada]
  Direct --> Host[Launcher e SessionHost]
  Adapter --> Consent[Plano e revisão confirmados]
  Consent --> Owner{Proprietário fixado}
  Owner -->|NEXUS| Local[Runner local existente]
  Local --> Host
  Owner -->|MAESTRO| Bridge[Bridge por capacidades]
  Bridge --> M[Maestro e worker]
  M --> Receipt[Recibo e estado externo]
  Local --> LocalState[Eventos operacionais]
  Receipt --> View[Projeção de trabalho]
  LocalState --> View
  View --> UI
  LocalState --> DB[SQLite]
  Direct --> DB
  Bridge -->|indisponível| Stop[Degradação visível]
```
