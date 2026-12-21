# Resource routing

`ResourceScheduler`/`RecommendResources` continua sendo o alocador canônico
de provider/profile. `AgentMatcher` decide **quem** executa; o scheduler
decide **com qual recurso**. O novo `ExecutionTarget` é uma projeção desse
processo, não uma segunda implementação de scheduler.

## Elegibilidade e evidência de capacidade

`quota.EvaluateEligibility` aplica os gates de autenticação, saúde,
cooldown, indisponibilidade, rate limit e exaustão conhecida. Quota e
capacidade operacional são dimensões distintas:

- `LIVE`/`CACHED` com medida confiável e recente podem sustentar seleção automática.
- `UNKNOWN`, `ERROR`, `ESTIMATED` e `UNSUPPORTED` não autorizam escolha automática nem podem virar porcentagem zero.
- `ESTIMATED` ou `UNSUPPORTED` não autorizam seleção automática; uma seleção
  explicitamente vinculada pelo usuário pode seguir sem ranking de capacidade,
  mantendo a evidência `UNKNOWN` ou `OPAQUE`.
- `PIN` é um requisito do usuário, não uma preferência flexível; `PREFER`
  admite alternativas elegíveis.
- Só selecionar provider mais barato **depois** de satisfazer especialidade,
  requisitos e risco de execução.

A seleção automática não usa quota desconhecida ou expirada, mesmo quando
existe um default ou workspace binding. A seleção explícita por perfil segue
um caminho separado e não transforma ausência de medição em capacidade.
Contas com quota medida esgotada ou explicitamente indisponível também não são
escolhidas automaticamente. A paridade entre seleção automática, balanceada e
continuidade continua sujeita à validação integrada.

O Nexus não impõe um limite local de sessões simultâneas por provider/profile.
Chamadas da mesma geração verificada podem executar em paralelo, cada uma com
sua própria reserva; quando o launcher instala contenção, cada processo também
tem sua prova de encerramento independente. Quota e eventuais limites de
concorrência do serviço upstream continuam sendo decididos pelo provider.
Admissão local ainda bloqueia perfil em modo somente monitoramento, reservas
de outra geração e runtimes cuja identidade não pode ser vinculada à geração
atual; mudanças de identidade e ativação de monitoramento também aguardam os
trabalhos ativos.

Quando o lançamento informa um modelo, os seletores automático e balanceado
exigem capacidade medida no grupo correspondente. A continuidade aplica a
mesma verificação ao modelo preservado na sessão; capacidade de outro grupo não
autoriza a troca. Sem modelo informado, permanece a hierarquia padrão. Grupos
não reconhecidos em provedores com múltiplos pools não são presumidos válidos.

## ExecutionTarget, CapacityDomain e ModelCatalog (beta.10)

`internal/nexus/execution_target.go` acrescenta:

| Estrutura | Responsabilidade |
| --- | --- |
| `ExecutionTarget` | Projeção do backend, profile, identidade de conta, modelo, capabilities, saúde e evidência de capacidade |
| `CapacityDomain` | Identificar a capacidade upstream compartilhada, preferindo `AccountScope` verificado a labels de profile |
| `ModelCatalog` | Catálogo de modelos observados/configurados, com origem, validade e deduplicação; **não descobre modelos por suposição** |
| `ResolveExecutionTarget` | Resolver preferências pela política de routing existente e retornar a projeção selecionada |

Um nome de modelo solicitado com `AffinityPin` que não existe no
`ModelCatalog` resulta em erro explícito. Na ausência de modelos observados,
é possível resolver um recurso elegível **sem inventar nome de modelo**.

`BuildExecutionTargets` materializa as opções para contas e modelos conhecidos.
Contas distintas que compartilham o mesmo `AccountScope` verificado devem ser
tratadas como o mesmo domínio de capacidade para prevenir failover ilusório.

Na seleção automática e balanceada, perfis com o mesmo `AccountScope`
verificado contam como uma vaga. O representante deve ser elegível; entre
aliases aptos, binding válido e observação recente precedem desempate estável.
O cursor balanceado persiste a identidade junto do último perfil, permitindo
manter a alternância quando o representante muda. Exclusões por indisponibilidade
se propagam aos aliases antes de remover candidatos no failover. Continuidade
carrega hashes dos escopos já tentados entre saltos e migra nomes legados
enquanto suas contas ainda podem ser resolvidas. Perfis sem identidade
verificada continuam distintos; email de apresentação não os agrupa.
Uma exaustão medida ou limitação explícita mais recente prevalece sobre
capacidade positiva mais antiga de outro alias; uma medição positiva posterior
pode restabelecer o domínio. A hierarquia de pools é recalculada após remover
aliases superados, para não esconder capacidade auxiliar atual. Cooldowns
persistidos são projetados na descoberta e mantidos por escopo verificado
entre saltos até seu prazo expirar.

## Preferências de especialistas

`internal/nexus/agent_modes.go` representa
`SpecialistExecutionPreferences` com destinos `TargetPreference`, traits
desejados, preferência de custo e nível de raciocínio. O
`DefaultProvider` legado é convertido em preferência suave (`PREFER`), não
em `PIN`. Sugestões de modelo específicas de frontend só são consideradas
quando existe evidência no catálogo; não são garantia de disponibilidade.

A escolha não pode sobrescrever `PIN` explícito. A presença da API de
`ModelCatalog` no source **não prova** descoberta automática de todos os
modelos em cada provider ou integração em todas as superfícies.

## Evidência e homologação

- Código: `internal/nexus/execution_target.go`,
  `internal/nexus/agent_modes.go`, `internal/nexus/runtime_routing.go`.
- Testes cadastrados: `internal/nexus/execution_target_test.go`,
  `internal/nexus/agent_modes_test.go`.
- Pendente: testes executados no SHA final, provider/model catalog real,
  roteamento sem regressão com contas indisponíveis e smokes nativos.

Veja [Agent routing](agent-routing.md),
[quota](usage-quota.md) e
[continuidade](session-continuity.md).
