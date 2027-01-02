# Agentes digitados no terminal: plano de implementação

> Execução: superpowers:executing-plans, na mesma sessão, tarefa por tarefa.

**Objetivo:** digitar `claude` ou `codex` num terminal de projeto mostra o agente, o estado e os avisos, e oferece continuar a conversa com uma conta do Nexus.

**Arquitetura:** o `SessionHost` do shell lê em `/proc` o grupo em primeiro plano e guarda o agente reconhecido nas etiquetas da sessão. O detector de atenção aceita o OSC 7501 só desse agente. A troca é um comando do host, que conhece o processo, o rascunho e o terminal.

**Spec:** `docs/superpowers/specs/2027-01-01-agentes-digitados-no-terminal-design.md`

## Restrições globais
- Comando, login, opções e configuração da pessoa ficam intactos. A troca nunca é automática.
- Só Linux, só `claude` e `codex` interativos, só shell com projeto.
- Do ambiente do processo: apenas `HOME`, `CLAUDE_CONFIG_DIR`, `CODEX_HOME`; nunca em log, registro ou API.
- SIGTERM e espera de até 10 s; nunca SIGKILL.
- Textos em PT-BR, EN e ES; SCSS Modules; tokens `--nx-*`; sem `!important`.
- Commits diretos na `release/v1.0.0`. Não tocar em `web/src/nex-v2` nem em `nexV2.*` (outra sessão).

## Ajuste em relação ao spec
`foreground_agent` continua sendo o campo da API, mas é **gravado em `labels`** (`nexus.foreground_agent`). Terminais abertos com a versão anterior regravam `runtimes.json` inteiro e descartam campos que não conhecem; etiquetas eles preservam.

## Foco de revisão (cada item tem teste na tarefa indicada)
1. Agente fechado e outro aberto em menos de 2 s: o estado do novo não se perde nem herda o do antigo (T2).
2. Agente que sai no meio do trabalho não gera "terminou" quando outro é aberto no mesmo terminal (T2).
3. Modelo com caracteres especiais (`opus[1m]`) chega intacto ao comando e valor perigoso é recusado (T4).
4. Dois cliques ou duas telas pedindo a troca: só uma acontece (T4).
5. Host de versão anterior recebe o pedido de troca: a tela explica que é preciso reabrir o terminal (T4).

### T1. Reconhecer, guardar e limpar
Criar `internal/control/registry/foreground_agent.go`, `internal/control/driver/typed_agent.go`, `typed_agent_linux.go`, `typed_agent_other.go`, `internal/control/host/foreground.go` e testes. Alterar `host.go`, `session_proof_linux.go`, `handlers_api.go`.
- Produz: `registry.ForegroundAgent{ProviderID, ProviderSessionID, StartedAt, Login}`; `(RuntimeSession).Foreground() (ForegroundAgent, bool)`; `(RuntimeSession).AgentProvider() string`; `(*Registry).SetForegroundAgent(id string, agent *ForegroundAgent) error`.
- Produz: `driver.FindTypedAgent(shellPID int) (TypedAgent, bool)`; `TypedAgent{ProviderID, PID, Start, StartedAt, Login, Args}` com `SessionID() string`, `Idle() bool`, `Running() bool`; `driver.ShellInForeground(shellPID int) bool`.
- Produz: `(*SessionHost).refreshForeground()`.
- [x] Testes do reconhecimento com `/proc` simulado: direto, via `node`, script que chama o agente, `claude -p`, `codex exec`, `nexus claude`, shell parado, outro grupo; ID provado só com horário de início igual; login `nexus` quando a pasta é de uma conta do Nexus.
- [x] Testes do registro: gravar, ler, limpar; sessão encerrada não tem agente; gravação por versão antiga preserva; JSON da API traz `foreground_agent` sem pasta nem ambiente.
- [x] Teste do host com PTY real e programa simulado: aparece ao abrir, some ao sair.
- [x] Ver falhar, implementar, ver passar, `golangci-lint`, commit `feat(terminal): reconhece claude e codex digitados no terminal`.

### T2. Estado e avisos
Alterar `attention.go`, `osc7501_probe.go`, `quota_pattern.go` (ponto de observação), `hud_runtime_attention.go`, `agent_finish.go`, `push_attention.go`, `handlers_agent_summary.go`.
- Produz: `(*AttentionDetector).SetForeground(providerID string)`; vazio limpa a atenção e volta a `RUNNING`.
- [x] Testes: sem agente não responde à pergunta; com agente responde; sinal de outro `app` ignorado; pergunta vira `NeedsYou()`; sair limpa; título do terminal não muda; texto da tela não é interpretado; focos 1 e 2; aviso diz "Claude" e não "Shell"; agente fora do Nexus silencioso.
- [x] Implementar, ver passar, commit `feat(terminal): avisa quando o agente digitado precisa de você`.

### T3. Tela
Criar `web/src/shared/runtimeAgent.ts` (`agentProvider(runtime): string`, `foregroundAgent(runtime)`, `isPlainShell(runtime): boolean`). Trocar por ele as comparações com `'shell'` em `agentInboxModel.ts`, `AttentionNotificationManager.tsx`, `NexusWorkspaceSession.tsx`. Mostrar "Claude · login deste computador" no cabeçalho do terminal e na linha de Sessões.
- [x] Testes: shell comum continua fora das listas; com agente entra com o nome certo; sem estado não inventa estado; sair remove.
- [x] Implementar com i18n nos três idiomas; commit `feat(web): mostra o agente digitado no terminal`.

### T4. Troca de conta
Criar `internal/control/driver/typed_agent_command.go`, `internal/control/host/foreground_switch.go`, `internal/control/web/handlers_typed_agent.go`, `web/src/features/sessions/UseNexusAccountDialog.tsx` e testes. Alterar protocolo, `api`, `featureAnnouncements.ts`, `docs/product/terminals.md`, `docs/product/remote-access.md`.
- Produz: `(TypedAgent).SwitchCommand(profile, sessionID string) (string, error)` e `(TypedAgent).ReturnCommand(sessionID string) (string, error)`; `protocol.CmdTypedAgent` (consulta) e `protocol.CmdSwitchTypedAgent` com `{profile_id, started_at}`.
- Rota `GET` e `POST /api/v1/runtimes/<id>/typed-agent`, sob `authMiddleware` (sessão, controle e CSRF).
- Códigos: `AGENT_CHANGED`, `AGENT_BUSY`, `AGENT_DRAFT`, `CONVERSATION_UNPROVEN`, `ACCOUNT_UNAVAILABLE`, `AGENT_DID_NOT_EXIT`, `SWITCH_IN_PROGRESS`, `TERMINAL_OUTDATED`.
- [x] Testes de cada código, do comando gerado (Claude e Codex, modo e modelo mantidos, texto inicial descartado) e dos focos 3 a 5.
- [x] Diálogo com conta sugerida, lista, comando e volta ao login anterior; roteiro de navegador; capturas em celular, tablet e desktop.
- [x] Commit `feat(terminal): continua a conversa digitada com uma conta do Nexus`.

### T5. Verificação final
- [ ] Uso real com Claude e Codex em terminal e dados temporários.
- [ ] `make quality` e `make web-verify`; revisão da diferença inteira; avisar a outra sessão do SHA antes e depois do envio.
