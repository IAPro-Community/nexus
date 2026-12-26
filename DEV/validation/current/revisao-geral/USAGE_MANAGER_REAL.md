# Usage Manager 14 — prova com provedor

Data: 2026-12-21 (UTC). Nenhuma credencial, identificador de conta ou prompt é registrado aqui.

## Pré-condições

- Nexus em `release/v1.0.0`, HEAD `df5127ccacd9e19e79d30580abd385ead50eb30f` (árvore de código testada `74eaa63e`, commit seguinte apenas `docs/assets/**`), árvore local suja preservada.
- SDK `v0.0.0-20261221125803-a871489849f4` (PR #34 mesclado em `main`).
- Sessões e reservas existentes não foram limpas, paradas ou reutilizadas.
- Nenhum gasto foi forçado e nenhum prompt foi enviado nesta reavaliação.

## Leitura oficial (somente leitura)

Comando: `nexus usage --refresh --json` (exit 0; 19 registros) e `nexus explain codex --json`. Leitura de 2026-12-21T15:37Z.

| Perfil lógico | Projeção | Janela 5h | Janela semanal | Elegível |
|---|---|---:|---:|---|
| `ia` | LIVE | — | 46% restante | sim |
| `kiver.omegasistemas` | RATE_LIMITED | 0% restante (100% usado) | 54% restante | não |
| `kivergmail` | RATE_LIMITED | 0% restante (100% usado) | 16% restante | não |

`nexus runtime ps --json` listou 7 runtimes `RUNNING` (três de `codex:ia`, um de `agy:kiveromegasistemas` e três de Claude). As duas identidades Codex naturalmente limitadas não são elegíveis para lançamento, e a única identidade Codex elegível tem sessões ativas. Também existem identidades Claude elegíveis, mas nenhuma com esgotamento natural e sessão descartável autorizada. Portanto não havia conta elegível e inativa com limite naturalmente observado para iniciar a sessão descartável e provar a troca automática.


## Leitura oficial 2 (somente leitura) — 2026-12-21T16:59Z

Comandos: `nexus usage --refresh --json` (exit 0; 19 registros) e `nexus explain codex --json`; sem prompt e sem forçar gasto.

| Perfil lógico | Projeção | Janela 5h | Janela semanal | Elegível |
|---|---|---:|---:|---|
| `ia` | LIVE | — | 46% restante | sim |
| `kiver.omegasistemas` | RATE_LIMITED | 0% restante (reset 18:01Z) | 54% restante | não |
| `kivergmail` | LIVE | 100% restante (reset 21:59Z) | 16% restante | sim |

A janela de 5h de `kivergmail` foi restaurada; a conta agora está elegível e **sem runtime ativo** (`nexus runtime ps --json`: 7 runtimes, nenhum de `kivergmail`). `nexus explain codex --json` confirmou `ia` e `kivergmail` elegíveis e `kiver.omegasistemas` inelegível. Isso remove a ausência de identidade elegível e inativa, mas não cria o esgotamento natural: `ia` tem 46% semanal e `kivergmail` 16% semanal, e esgotar qualquer uma exigiria consumo forçado, proibido pelo plano.

**Estado da pré-condição:** identidade elegível e inativa existe; limite naturalmente observável continua indisponível.

## Leitura oficial 3 (somente leitura) — 2026-12-21T20:14Z

Comandos: `nexus usage --json`, `nexus runtime ps --json`; nenhum prompt, nenhuma sessão criada, nenhuma reserva limpa.

| Provedor/Perfil | Projeção | Elegível | Janelas | Runtime |
|---|---|---|---|---|
| `codex:kivergmail` | CACHED | sim | 5h 100%, semanal 16% | nenhum |
| `codex:ia` | ESTIMATED | não (`UNKNOWN_QUOTA`) | semanal 46% | 2 RUNNING |
| `codex:kiver.omegasistemas` | ESTIMATED | não (`UNKNOWN_QUOTA`) | 5h 89%, semanal 52% | 1 RUNNING |
| `claude:ia1` | CACHED | não (`EXHAUSTED`) | 5h 0% (reset 22:40Z), semanal 72% | 1 RUNNING |
| `claude:ia8` | ESTIMATED | não (`UNKNOWN_QUOTA`) | 5h 12%, semanal 88% | 2 RUNNING |
| demais Claude (`ia3` etc.) | CACHED/ESTIMATED | parcial | quota positiva | nenhum |

**Análise:** `claude:ia1` está naturalmente esgotado na janela 5h, mas tem runtime ativo (não é sessão descartável) e a retomada exigiria uma segunda identidade Claude elegível — existem (`ia3` CACHED, etc.). `codex:kivergmail` é a única identidade Codex elegível e inativa, sem esgotamento. Não há sessão descartável autorizada nem evento de esgotamento observado durante uma sessão descartável; forçar consumo é proibido. T14 permanece **EXTERNO/PARCIAL**.

## O que falta para o aceite integral

1. Sessão descartável explicitamente autorizada, iniciada em uma identidade elegível e inativa.
2. Esgotamento natural observado durante a sessão, sem forçar gasto.
3. Troca automática para uma segunda identidade elegível, com retomada do mesmo contexto e nova interação autorizada.
4. Eventos sanitizados de pedido, substituição e retomada registrados por ID, sem credenciais.

## Condição de retomada

Quando existir uma conta elegível, inativa e com quota confirmada — e um esgotamento natural observável — e houver **autorização explícita** para uma sessão descartável real, repetir apenas um prompt mínimo em sessão descartável. O PTY sintético da tarefa 13 não substitui esta prova real.

## Alternativas tentadas

- Três sondas somente leitura (15:37Z, 16:59Z, 20:14Z) com `nexus usage --json`/`--refresh --json`, `nexus explain codex --json` e `nexus runtime ps --json`: nunca houve, ao mesmo tempo, sessão descartável autorizada e esgotamento natural observado durante ela.
- Inspeção do registro local de runtimes (`~/.local/share/ai-manager/runtimes.json`) em 2026-12-21T20:45Z: os runtimes ativos pertencem a sessões de trabalho do operador (`claude:ia1`, `claude:ia8`, `codex:ia`, `codex:kiver.omegasistemas`, `agy:kiveromegasistemas`); reutilizá-los é proibido pelo critério e nenhum deles é sessão descartável.
- PTY sintético da tarefa 13 reproduz a mecânica com provedor falso e não substitui a prova real, conforme o próprio critério.
- Esgotar uma identidade elegível (`codex:kivergmail`, 5h 100%, semanal 16%) exigiria consumo forçado, proibido pelo plano; a decisão anterior do responsável foi manter o bloqueio externo.

## Resultado

**EXTERNO/PARCIAL (atualizado 2026-12-22T00:35Z).** O responsável autorizou a sessão descartável em 2026-12-22T00:26Z (“faca”), mas a sonda somente leitura mostra todas as identidades autenticadas com quota positiva — nenhuma está naturalmente esgotada. Fabricar o esgotamento exigiria consumo deliberado, proibido pelo plano. Falta apenas o esgotamento natural observado com troca/retomada reais em sessão descartável; T14 permanece `EXTERNO/PARCIAL`.

## Leitura oficial 4 (somente leitura) — 2026-12-22T00:35Z

Comandos: `nexus usage --refresh --json`; nenhum prompt enviado. Todas as identidades autenticadas têm quota positiva: `codex:kivergmail` 5h 100%/semanal 16%, `codex:ia` semanal 45%, `codex:kiver.omegasistemas` 5h 96%/semanal 42%, `claude:ia1` 5h 41%/semanal 64%, `claude:ia3` 5h 100%/semanal 100%, `claude:claude` 5h 85%/semanal 98%, `claude:ia8` 5h 96%/semanal 87%, além de AGY com quota alta. Nenhuma identidade está naturalmente esgotada neste instante.

O responsável autorizou a ação em 2026-12-22T00:26Z (“faca”), inclusive para o commit/push que destravou T27. Para T14, porém, o critério continua exigindo **esgotamento natural observado** durante sessão descartável; fabricá-lo exigiria consumo deliberado, proibido pelo plano. Sem evento natural disponível, T14 permanece **EXTERNO/PARCIAL**.

## Resultado anterior (2026-12-21T20:14Z)

**EXTERNO/PARCIAL (atualizado 20:14Z).** Leitura oficial de três identidades Codex e das identidades Claude comprovada. Existe identidade elegível e inativa (`codex:kivergmail`) e há uma identidade Claude naturalmente esgotada (`claude:ia1`, 5h 0%), porém ela tem runtime ativo e não há sessão descartável autorizada. Falta o esgotamento natural observado durante uma sessão descartável com troca e retomada reais — forçá-lo exigiria consumo deliberado, proibido pelo plano. Não há aprovação falsa nem conversão da prova sintética em real.