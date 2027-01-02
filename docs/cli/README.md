# Referência da CLI

## TL;DR

Use `nexus --help` para a fonte de verdade da versão instalada. A CLI aceita
`--json` nos comandos indicados para automação; não faça parsing de tabelas
humanas quando houver saída JSON.

```bash
nexus --help
nexus doctor --json
nexus providers status --json
```

## Comandos por objetivo

| Grupo | Sintaxe | Uso |
| --- | --- | --- |
| workspace Web | `nexus`, `nexus web`, `nexus web open` | abre ou reabre a workstation local |
| provider interativo | `nexus <provider> [flags]` | inicia a CLI oficial com seleção de perfil |
| provider supervisionado | `nexus <provider> --supervised` | usa SessionHost e controles Nexus |
| runtimes | `nexus start`, `stop`, `ps`, `attach`, `handoff`, `continue` | controla execuções supervisionadas |
| providers e perfis | `providers`, `profiles`, `add`, `remove`, `rename`, `login`, `logout`, `use`, `status`, `inspect` | registra e opera perfis locais |
| projetos e agents | `projects`, `agents`, `plan` | trabalha com entidades persistentes do Nexus |
| sessões e bindings | `sessions`, `workspaces`, `current`, `bind`, `unbind`, `bindings` | consulta continuidade e preferências locais |
| diagnóstico | `doctor`, `security`, `history`, `stats`, `export`, `issue-report`, `config` | investiga e exporta dados locais |
| sistema | `update`, `maestro`, `completion`, `version`, `release`, `tunnel` | manutenção e integrações opcionais |

## Índice de comandos de topo

O índice abaixo foi verificado contra `nexus --help`. Flags específicas podem
variar por subcomando e versão; confirme com `nexus <subcomando> --help` antes
de automatizar.

| Sintaxe | Descrição |
| --- | --- |
| `nexus` | abre a Web Workspace OS padrão |
| `nexus web [flags]`, `nexus web open` | inicia ou reabre a Web local |
| `nexus tunnel` | opera o acesso remoto/tunnel conscientemente |
| `nexus control [subcmd]` | controla runtimes supervisionados (`nexus ui` é alias) |
| `nexus start <provider> [flags]` | inicia runtime supervisionado e anexa |
| `nexus stop <runtime-id>` | encerra um runtime |
| `nexus ps`, `nexus running` | lista runtimes ativos |
| `nexus attach <runtime-id>` | anexa ao terminal do runtime |
| `nexus handoff <id> <target>` | transfere contexto entre contas do mesmo provider |
| `nexus continue <id> --with <provider>` | transfere contexto entre providers |
| `nexus run "<goal>"` | classifica, roteia e executa um objetivo Nexus em foreground até a Mission concluir, falhar ou exigir intervenção |
| `nexus <provider> [flags]` | abre provider com seleção inteligente |
| `nexus <provider> --supervised` | abre provider via SessionHost |
| `nexus <provider>:<profile> [flags]` | pede um perfil específico |
| `nexus <provider>:auto [flags]` | pede seleção automática explícita |
| `nexus resume [id] [provider:name]` | retoma sessão com sintaxe nativa |
| `nexus providers [--json]` | lista instalações/capacidades de providers |
| `nexus providers status [--json]` | mostra registro e ciclo de vida de providers |
| `nexus providers register <provider> [--profile <name>] [--no-login]` | registra um provider/perfil |
| `nexus profiles [--json]` | lista perfis locais |
| `nexus paths` | mostra diretórios Nexus efetivos |
| `nexus add <provider> [name]` | adiciona perfil de autenticação |
| `nexus remove <provider> <name>` | remove perfil |
| `nexus rename <provider> <old> <new>` | renomeia perfil |
| `nexus login`, `nexus logout <provider> <name>` | executa login/logout oficial |
| `nexus use <provider> <name>` | define perfil padrão |
| `nexus status [provider[:profile]]` | mostra saúde/plano do perfil |
| `nexus usage [--json] [--refresh]` | consulta quota/capacidade |
| `nexus inspect <provider> <name>` | inspeciona configuração de perfil |
| `nexus projects [list\|add\|prune]` | lista, registra ou remove workspaces sem evidência de uso |
| `nexus agents [project-id]` | lista Agents persistentes de um projeto |
| `nexus plan [list\|create\|show\|compile\|run]` | gerencia WorkPlans |
| `nexus sessions [search] [--json]` | consulta índice universal de sessões |
| `nexus cost summary\|analytics [--days N] [--project-id <id>] [--json]` | custo local sobre o ledger de observações (mesmo schema de `/api/v1/cost/analytics`) |
| `nexus workspaces [--json]` | mostra workspaces, histórico e bindings |
| `nexus current` | mostra provider/perfil ativo |
| `nexus bind`, `unbind`, `bindings` | gerencia preferências por workspace |
| `nexus explain <provider>` | explica a decisão de seleção |
| `nexus doctor [--json\|--bundle]` | gera diagnóstico local |
| `nexus doctor terminal [--json\|--recover]` | diagnostica e recupera o estado do terminal |
| `nexus security [profile] [--json]` | audita isolamento e compartilhamento |
| `nexus history`, `stats`, `export` | consulta/extrai dados locais |
| `nexus issue-report` | cria relatório diagnóstico |
| `nexus config <show\|validate>` | lê ou valida configuração |
| `nexus update [check\|rollback] [--channel beta\|stable]` | verifica/aplica update do Nexus ou volta à versão anterior; mudança de canal é explícita |
| `nexus maestro <status\|doctor\|update>` | administra a integração Maestro opcional |
| `nexus completion <bash\|zsh\|fish>` | gera completion de shell |
| `nexus version [--json]` | mostra versão e plataforma |
| `nexus release` | orienta bump, build, instalação e validação de release |

Para execução autônoma iniciada pela CLI, o processo permanece proprietário do worker canônico até a Mission atingir um estado estável (`COMPLETED_VERIFIED`, falha, pausa ou `BLOCKED_NEEDS_USER`). A CLI não cria um segundo runner nem abandona uma goroutine ao encerrar. No Web, a execução continua assíncrona porque o processo servidor permanece vivo e `RecoverMissionRuns` restaura trabalho durável após restart.

Para projetos usados com Missions autônomas, `--isolation worktree` é o
default recomendado quando você quer que Agents sem configuração própria
herdem isolamento seguro:

```bash
nexus projects add /caminho/do/repo --name "Meu Projeto" --isolation worktree
```

Ele não é mais um requisito global. Steps `AUTO`/`CREATE` podem executar em
um projeto cujo default é `project`, porque o runtime reutiliza apenas Agents
com isolamento efetivo `worktree` ou cria um Agent isolado. Steps `EXISTING`
continuam bloqueados se o Agent fixado não for worktree-safe.

O nome posicional legado continua aceito; `--isolation` aceita `project`,
`worktree` ou `none`.

Lançar um harness (`nexus codex`, `nexus agy`, ...) **não** registra o diretório
atual como projeto: a sessão só reutiliza um workspace já adicionado. Fora de um
projeto registrado, o Browser MCP fica sem project scope e o `STICKY_LEAD` (só com
`--lead`) cai para o TTY nativo com um aviso; adicione o diretório com `nexus projects add .`
para ter ambos.

### Limpeza de projetos sem evidência

```bash
nexus projects prune                  # dry run: lista o que seria removido
nexus projects prune --json           # mesma lista em JSON
nexus projects prune --apply          # remove os candidatos
nexus projects prune --apply --include-opened   # inclui projetos já abertos
```

Um projeto só é candidato quando nunca foi aberto na interface **e** não tem
Agents, layout salvo nem eventos. Cada linha é re-verificada imediatamente antes
da remoção, então nada com uso real é apagado. `GET /api/v1/projects/prune-candidates`
expõe a mesma lista (somente leitura) para a interface.

## Sintaxe de provider

```bash
nexus codex
nexus codex:work
nexus codex:auto
nexus agy --supervised
```

`<provider>:<profile>` pede um perfil específico; `:auto` torna a seleção
automática explícita. O provider continua responsável pela autenticação
oficial. Verifique disponibilidade antes com `nexus providers status --json`.

### Aliases canônicos

| Alias Nexus | Significado | Descrição e Comportamento |
| --- | --- | --- |
| `--yolo` / `-y` | Execução autônoma sem prompts | Pede bypass de aprovações e confirmações interativas ao provider quando suportado |
| `--lead` | Agente Lead Interativo (`STICKY_LEAD`) | Vincula a sessão ao projeto registrado e ao papel Lead persistente; promove tarefas para WorkPlans estruturados. Sem a flag, a sessão é de escopo `provider` e fica fora do dashboard |
| `--continue` | Continuidade da sessão anterior | Continua a sessão mais recente no mesmo workspace (AGY/Claude também aceitam `-c`) |
| `--resume <id>` / `-r <id>` | Retomada por ID | Retoma uma sessão existente pelo seu identificador único de histórico |
| `--print` / `-p` | Saída não-interativa | Executa em modo pipeline/print (AGY/Claude aceitam `-p`; Codex reserva `-p` para `--profile`) |
| `--effort <low\|med\|high>` | Nível de raciocínio | Ajusta o esforço cognitivo / reasoning budget do modelo (quando suportado) |
| `--plan` | Modo de planejamento | Inicia a sessão em modo de formulação de plano antes de qualquer modificação de código |

> **Nota sobre o Codex**: No provider Codex, `-c` representa `--config` e `-p` representa `--profile`. Para aliases canônicos do Nexus, use explicitamente `--continue` e `--print`.

## Execução Autônoma & Conductor

### `nexus run "<goal>"`
O comando de execução de maior nível do Nexus. Recebe um objetivo em linguagem natural, aciona o Conductor para classificação e decomposição, gera o DAG do WorkPlan e coordena a equipe virtual de agentes até a verificação final:

```bash
nexus run "Adicionar suporte a exportação de métricas em formato Prometheus no endpoint /metrics"
```

- **Pipeline Executado**: Análise de intenção → WorkPlan estruturado → Execução isolada em sandboxes → Testes automatizados → Relatório de evidências (`COMPLETED_VERIFIED`).
- **Segurança**: Pausa imediatamente e solicita intervenção humana se detectar risco destrutivo ou alteração fora dos guardrails.

### `nexus conductor dispatch "<goal>"`
Dispara explicitamente a camada de decomposição sem execução imediata:
```bash
nexus conductor dispatch "Refatorar camada de persistência para isolamento multitenant"
```

---

## Controle Supervisionado de Runtimes (`nexus control` / `nexus ui`)

O Nexus SessionHost permite iniciar, pausar, inspecionar e alternar entre sessões de agentes executando em segundo plano:

| Comando | Descrição |
| --- | --- |
| `nexus start <provider> [flags]` | Inicia um novo runtime supervisionado e anexa o terminal |
| `nexus stop <runtime-id>` | Encerra um runtime ativo |
| `nexus ps` ou `nexus running` | Lista todos os runtimes supervisionados em execução |
| `nexus attach <runtime-id>` | Anexa a sessão de terminal a um runtime em background |
| `nexus handoff <id> <target>` | **Handoff intra-provider**: transfere o contexto ativo para outra conta do mesmo provedor |
| `nexus continue <id> --with <provider>` | **Handoff cross-provider**: resume o contexto e histórico convertendo para um provedor diferente |

---

## Quotas, Inteligência de Custos & Diagnósticos

### `nexus usage`
Exibe a tabela interativa e pesquisável de consumo de quotas em tempo real:
```bash
nexus usage
nexus usage --json        # Ideal para integrações e dashboards
nexus usage --refresh     # Força chamada ativa às APIs/CLIs para atualizar cache
```

As contas aparecem agrupadas por provedor, com as prontas primeiro. Leituras
vencidas ficam abaixo de qualquer conta pronta e mostram a causa da falha. Em
terminais largos, o painel ao lado traz ritmo, previsão, minigráfico, origem e
próxima ação; em terminais estreitos, cada conta ocupa duas linhas.

| Tecla | Ação |
|---|---|
| `espaço` | recolhe ou abre o grupo do provedor |
| `o` | alterna a ordem das contas |
| `w` | abre o Manager no navegador |
| `R` / `r` | atualiza todas as contas / a selecionada |
| `l` | faz login na conta selecionada |

- **Ritmo:** % usado menos % do tempo decorrido. `+11%` indica consumo acima do
  sustentável até o reset.
- **Histórico:** toda leitura real aceita é gravada; nenhuma consulta extra é
  feita. O Manager (`/manager?view=usage`) mostra os gráficos.
- **JSON:** cada conta traz o campo adicional `insight`, com o mesmo estado,
  ritmo e previsão do terminal e do Manager.

### Tokens locais
Com o servidor aberto, o Nexus conta os tokens dos registros locais do Claude
Code e do Codex. Vem **ligado por padrão**. São guardados por 90 dias contagens,
modelo, nome da pasta do projeto, data e identificadores com hash, nunca
mensagens ou caminhos completos. Para desligar e apagar, use Configurações →
Inteligência de custos. `NEXUS_LOCAL_USAGE=off` impede a leitura neste processo.

### `nexus cost summary` e `nexus cost analytics`
Custo local sobre o ledger canônico de observações (somente leitura; mesmo
schema de `GET /api/v1/cost/analytics`):
```bash
nexus cost summary [--days 7] [--project-id <id>] [--json]
nexus cost analytics [--days 7] [--project-id <id>] [--json]
```

- `--days` segue a validação do endpoint (1..365); `--project-id` é opcional.
- `--json` emite o `CostAnalyticsReport` integral (`source`, `total`,
  `by_day`, `by_model`, `models_truncated`), idêntico ao endpoint Web.
- Custos reportados, equivalentes e desconhecidos nunca são mesclados em uma
  "fatura"; evidência sem custo classificável é exibida como contagem, não
  como zero fabricado.

### `nexus explain <provider>`
Explica detalhadamente por que uma determinada conta/perfil foi selecionada, expondo a matriz de pontuação (pesos de quota, janelas de 5h e 7 dias, latência e histórico de rate limits):
```bash
nexus explain agy
nexus explain codex
```

### `nexus doctor`
Audita a integridade do ambiente de execução, terminais e dependências:
```bash
nexus doctor
nexus doctor terminal             # Audita modos TTY, PTY/ConPTY e gerações de terminal
nexus doctor terminal --recover   # Restaura modos crus (raw mode) e limpa flags travadas
nexus doctor --bundle             # Gera pacote diagnóstico sanitizado para suporte
```

### `nexus security`
Audita limites de isolamento, variáveis de ambiente e compartilhamento de arquivos:
```bash
nexus security
nexus security <profile> --json
```

---

## Exemplos validados contra o help

```bash
nexus providers status --json
nexus profiles --json
nexus projects list
nexus agents <project-id>
nexus plan list
nexus ps --json
nexus doctor --bundle
nexus completion zsh
```

Cada subcomando pode ter opções adicionais. Confirme antes de automatizar:

```bash
nexus <subcomando> --help
```

## Saída e erros

- Use `--json` quando o help do comando o oferecer.
- Preserve códigos de saída em scripts e trate `UNKNOWN`, falta de autenticação
  e quota limitada como estados distintos de sucesso.
- Não inclua tokens, cookies ou paths pessoais em logs/issue reports.

## Tunnel

`nexus tunnel` é uma operação de acesso remoto separada da Web loopback padrão.
Confirme status com `nexus tunnel status` e siga a política de segurança local
antes de iniciar ou compartilhar uma URL.

O transporte segue o ambiente:

- Sem `NEXUS_TUNNEL_TOKEN` e `NEXUS_TUNNEL_HOSTNAME`, o comando usa o Quick
  Tunnel: a URL pública é sorteada e **muda a cada execução**.
- Com as duas variáveis, o comando sobe um Named Tunnel e publica o hostname
  configurado, que é o mesmo a cada execução. Isso mantém válido um app
  instalado no celular. A porta local precisa ser fixa, porque a regra de
  ingress do dashboard aponta para um `http://localhost:<porta>` específico.
- A opção privada (`NEXUS_REMOTE_ORIGIN`, tailnet do Tailscale ou DNS
  interno) é servida por `nexus web --remote`, não por `nexus tunnel`: ela
  publica um endereço de rede privada e dispensa o túnel do Cloudflare.

O token chega ao `cloudflared` pela variável de ambiente do processo filho e
nunca aparece na linha de comando.

## Manager LAN (`--manager-internal`)

`nexus web --listen 192.168.1.10 --manager-internal --manager-allow-cidr 192.168.1.0/24`
abre a página `/manager` sem login apenas para clientes dentro dos CIDRs
informados. Troque `192.168.1.10` pelo IP privado real do servidor, que também
precisa pertencer ao CIDR permitido. Sem `--listen`, o bind fica em loopback
`127.0.0.1` e não atende os outros computadores da rede. Não há bind público
nem túnel automático. A requisição só passa se o IP direto estiver no CIDR e o
cabeçalho `Host` coincidir com o IP:porta do listener (`localhost:porta` só
em bind loopback); `X-Forwarded-Host` não é confiado. Requisições cross-site
(`Sec-Fetch-Site: cross-site`) e escritas sem `Origin` exato, JSON e CSRF do
processo são recusadas.

Nesse modo o processo é passivo: não inicia monitores de quota/capacidade,
limpeza de hosts, reconciliação de runs de chat nem publicação do endpoint
Browser. Dados históricos continuam visíveis com a idade/frescor exibida na
interface; sem o monitor de capacidade ativo não há poda das amostras de pace,
e com ele ativo a retenção fica limitada a 90 dias. Rotas de bootstrap, pairing, desktop bootstrap, observações
compartilhadas, Browser MCP, Workspace e leituras de capacidade/custo sem
consumidor não são montadas (404/403).

Confirme o acesso de um peer autorizado com
`curl -H 'Host: <ip-do-listener>:<porta>' http://<ip-do-listener>:<porta>/api/v1/manager/access`
→ `{"access_mode":"internal-network"}`. Qualquer dispositivo do CIDR pode ler
e alterar alocações sem autenticação e o tráfego é HTTP em claro; mantenha o
modo restrito à rede privada e não o exponha por túnel.
