# Selección de cuentas

[🇬🇧 English](account-selection.md) | [🇧🇷 Português](account-selection.pt-BR.md) | **🇪🇸 Español**

Nexus elige una cuenta utilizable dentro del proveedor solicitado. La decisión considera autenticación, cooldown, cuota conocida, prioridad, vinculación del proyecto y estrategia configurada. La selección automática requiere cuota reciente `LIVE` o `CACHED` confiable. `UNKNOWN`, `ERROR`, `ESTIMATED` y `UNSUPPORTED` no autorizan una selección automática ni reciben capacidad inventada. Un perfil fijado, vínculo o predeterminado explícito sigue la política de selección explícita sin clasificarse como cuota medida.

Orden práctico: perfil explícito, vínculo del workspace, perfil predeterminado y selección automática. Las cuentas deshabilitadas, no autenticadas, en cooldown, agotadas o sin cuota confiable reciente se rechazan de la selección automática. El cambio automático entre cuentas está deshabilitado por defecto; actívelo explícitamente con `nexus config fallback enable` y desactívelo con `nexus config fallback disable`. La opción permite cambiar antes del inicio cuando un perfil está ocupado, sujeto a identidad y cuota reciente. Una vez iniciado el proceso del proveedor, Nexus no repite una operación por límite de cuota/tasa porque la salida y los efectos externos pueden ser ambiguos.

En Nexus, `nexus <provider>:balance` y `nexus <provider>:auto` rotan los nuevos inicios en orden round-robin entre perfiles elegibles con cuota reciente `LIVE`/`CACHED` confiable. El cursor se guarda por proveedor y se serializa entre procesos de Nexus. Se omiten cuentas deshabilitadas, no autenticadas, en cooldown, agotadas o sin evidencia confiable. El comando simple `nexus <provider>` mantiene la clasificación por capacidad verificada, y `nexus <provider>:<profile>` sigue fijado al perfil indicado.

Use `nexus explain <provider>` para ver la puntuación, `nexus usage` para capacidad y `nexus bind <provider>:<profile>` para una preferencia por proyecto. Los IDs y valores de `--json` permanecen estables.

## Cambio de cuenta, sesiones compartidas y espacio

Con el cambio automático activado, una sesión supervisada de Claude o Codex pasa a otra cuenta del mismo proveedor cuando la cuota de 5 horas o semanal llega a `switch_at_used_percent` (90 por defecto). Espera a que el agente termine el turno, sin aprobación pendiente ni texto escrito sin enviar. Un aviso de límite del proveedor cambia sin esperar el porcentaje. Requiere un ID de sesión demostrado por el proceso en ejecución, disponible solo en Linux.

Los nuevos lanzamientos cuentan las sesiones ya abiertas en cada cuenta y reparten el trabajo.

`nexus resume` lista las conversaciones de todas las cuentas y las reabre en una disponible; `--all` incluye ejecuciones de automatización.

`nexus codex resume` abre esa lista solo con Codex, y `nexus codex resume --last` reabre la conversación más reciente del proyecto, sea de la cuenta que sea. Indica una cuenta (`nexus codex:trabajo resume`) para elegirla tú. Desde Codex 0.168, el `/resume` escrito dentro de Codex oculta las conversaciones creadas por otras cuentas; ahí usa `/resume <nombre o id>`.

Una conversación solo queda ligada a una cuenta mientras está abierta en ella, cuando varias cuentas la continuaron por separado o si Codex exige a quien la creó. Nexus lo avisa.

Cada cuenta mantiene su propia carpeta de Codex hasta que ejecutes `nexus sessions unify`. Muestra la vista previa de unirlas, con sus objetivos (`/goal`), en `~/.codex`; `--apply` lo hace, con todos los Codex cerrados, y `--undo` devuelve las carpetas. Las carpetas anteriores se renombran, nunca se borran. Solo en Linux, y nunca con el preset `strict`.

Claude guarda las sesiones en segundo plano por cuenta. `nexus claude agents` muestra las de todas las cuentas, y `nexus claude attach|logs|stop|rm|respawn <código>` actúa en la correcta. `nexus claude --continue` reabre la conversación donde se está ejecutando; si esa cuenta no tiene cuota, o si pides otra, Nexus pregunta antes de detenerla y continuar en otro lugar. Para el panel propio de Claude, indica la cuenta: `nexus claude <cuenta> agents`.

`nexus storage` muestra el disco usado por cuenta. `nexus storage clean` muestra la vista previa y `--apply` la ejecuta: elimina cachés de herramientas de una lista fija, omite cuentas en uso y une con enlaces duros los binarios idénticos de Claude.
