# Experiência de trabalho no celular e no computador — evidências de 27/12/2026

Base `9448d9f2`. Código homologado localmente em `318504091c09`; os commits
seguintes mudam só capturas e documentos. Decisão de navegação:
[ADR](../architecture/ADR-phone-navigation.md).

## Veredictos

| Escopo | Veredicto | Motivo |
|---|---|---|
| Técnico local | **GO com ressalvas** | testes e gates da web e do Go passam; os pacotes desktop não compilam nesta máquina (faltam GTK/WebKit de desenvolvimento) e 2 de 30 suítes E2E falham, ver abaixo |
| UX automatizada | **GO** | 23/23 jornadas; 18/18 objetivos cegos que a bancada permite atingir |
| E2E remoto controlado | **NÃO VERIFICADO** | exige ambiente externo autorizado |
| Aparelho físico e WebKit | **NÃO VERIFICADO** | só Chromium emulado |
| Distribuição | **BLOCKED** | nada foi publicado; falta homologação nativa |

## Diagnóstico e correções

| Prioridade | Defeito | Situação |
|---|---|---|
| P1 | O cartão de decisão não dizia qual agente perguntava; um avaliador aprovou o pedido errado | corrigido |
| P1 | "Parar" era confirmado com o agente vivo depois de uma troca manual de conta | corrigido, RED/GREEN em `agent_stop_handoff_test.go` |
| P1 | A lista de agentes sumia com erro ou lentidão do servidor | corrigido: fica na tela, marcada como desatualizada |
| P1 | O chat não aceitava imagem, arquivo nem áudio | corrigido, bytes conferidos no processo do agente |
| P2 | Escolha automática de conta sem saída quando o limite não foi medido | corrigido: oferece até 3 contas que servem |
| P2 | "Cota atualizada com sucesso" sem leitura alguma | corrigido |
| P2 | Link de conversa antiga abria outra conversa | corrigido |
| P2 | Repetir o envio descartava arquivo novo; áudio não tocava; arquivo removido ficava no servidor | corrigido |
| P2 | Sem busca global, filtros e parada no telefone | corrigido |
| P3 | Vários áudios longos podiam exceder o tamanho de um argumento do sistema | corrigido |

## Baterias de teste

**Jornadas determinísticas** (`npm --prefix web run test:e2e:work-journeys`):
servidor, SQLite, Git e PTY reais, 12 projetos e 32 agentes, CLIs de teste.

| Jornadas | Resultado | Observação |
|---|---|---|
| J01–J18, J20–J24 | PASS | J18 confere só a tela, com papel simulado; a autorização é coberta pelos testes Go |
| J19 atualização do PWA | PASS | em `test:e2e:pwa-lifecycle` |
| Resposta ao toque | PASS | p95 de 64 ms com 30 agentes |

Acessibilidade: nenhuma violação crítica ou séria do axe no início e na busca (320,
360, 820 e 844 px), na busca do computador e no chat (320 px). Estouro horizontal:
zero no início nessas larguras e no chat em 320 e 390 px.

O mesmo roteiro no binário de base dá 0/23. **Esse número não compara
produtos**: o roteiro usa controles que a base não tem e uma falha derruba as
seguintes. A comparação válida é a dos avaliadores cegos, na tabela do ADR. O
binário avaliado por eles é anterior a três ajustes finais de tela: repetir a
resposta enviada no cartão, nome do agente em duas linhas e texto neutro quando
falta escolher a conta.

**Demais suítes E2E locais:** 27 de 29 passam.

- `browser-design-inspect` falha também na base. Ele encolhe a janela até 390 px
  com um navegador aberto dentro de Terminais, e no telefone essa aba é a tela de
  terminal.
- `docs-search` precisa do site de documentação no ar. Não verificado.
- `remote-access` não foi executada: exige ambiente externo.
- Três suítes tinham expectativas vencidas e foram ajustadas ao comportamento
  atual: `capacity`, `attention-radar-process-api-focus` e `mobile-flow`.

## Gates

| Comando | Saída |
|---|---|
| `make web-verify` | 0 |
| `vitest run` (3 partes) | 0, 1818 testes |
| `go test ./...` | 1: só `cmd/nexus-desktop`, `cmd/nexus-hud` e `internal/desktop`, que não compilam aqui; os demais 78 pacotes com teste passam |
| `golangci-lint`, sem os três pacotes acima | 3 avisos, corrigidos; repetido nos dois pacotes afetados: 0 |
| `govulncheck`, sem os três pacotes acima | 0, nenhuma vulnerabilidade |
| `node scripts/docs-verify.mjs` | 0 |
| `make quality`, `make security` | não concluem nesta máquina, pelos mesmos três pacotes |

## Limites conhecidos

- Nenhum provedor de IA real foi chamado: a recepção de arquivos foi provada com
  CLIs de teste que leem os bytes e devolvem o hash.
- `web/dist` tem 7999,3 KB de 8000 KB. A próxima mudança na web precisa liberar
  espaço ou revisar o limite.
- Começar conversa em outro projeto ainda pede a troca de projeto antes.
- `:global(...)` aninhado em SCSS Modules não funciona neste build. Há usos
  antigos sem efeito em `UsageDiagnosticsPanel`, `AccessCodeGate`,
  `ComposerSurface`, `DirectorAgentPanel` e `NexusShell`.

## Como reproduzir

```bash
npm --prefix web run build
go build -trimpath -o nexus ./cmd/nexus
NEXUS_E2E_BINARY=$PWD/nexus npm --prefix web run test:e2e:work-journeys
```

Avaliação cega: `node web/scripts/usability-driver.mjs serve <pasta> phone <0|1|2>`
abre a bancada; quem avalia usa só `look`, `tap`, `type` e `report`.
