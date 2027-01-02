# Seleção de contas

[🇬🇧 English](account-selection.md) | **🇧🇷 Português** | [🇪🇸 Español](account-selection.es.md)

O Nexus escolhe uma conta utilizável dentro do provedor solicitado. A decisão considera autenticação, cooldown, quota conhecida, prioridade, vínculo do projeto e estratégia configurada. Seleção automática exige quota recente `LIVE` ou `CACHED` confiável. `UNKNOWN`, `ERROR`, `ESTIMATED` e `UNSUPPORTED` não autorizam escolha automática nem recebem capacidade inventada. Um perfil fixado, vínculo ou padrão explícito segue a política de seleção explícita sem ser ranqueado como quota medida.

Ordem prática: perfil explícito, vínculo do workspace, perfil padrão e seleção automática. Contas desabilitadas, sem autenticação, em cooldown, esgotadas ou sem quota confiável recente são rejeitadas da seleção automática. A troca automática entre contas vem desabilitada por padrão; habilite explicitamente com `nexus config fallback enable` e revogue com `nexus config fallback disable`. O opt-in permite troca antes da execução quando o perfil está ocupado, sujeita à identidade e quota recente. Depois que um processo provider inicia, o Nexus não repete uma operação por quota/rate limit, pois saída e efeitos externos podem ser ambíguos.

Para distribuir novas sessões entre contas com quota recente verificada em ordem round-robin, use `nexus agy:balance` ou `nexus agy:auto` (`nexus run agy:balance` também funciona). A posição é persistida por provedor e protegida contra seleções simultâneas em processos diferentes. Contas sem evidência `LIVE`/`CACHED` confiável são ignoradas. A seleção por rotação não escolhe a maior quota restante e não altera `nexus agy:<perfil>`, que continua fixando exatamente esse perfil. A forma simples `nexus agy` mantém o ranqueamento por capacidade verificada.

Use `nexus explain <provider>` para ver a pontuação, `nexus usage` para capacidade e `nexus bind <provider>:<profile>` para uma preferência por projeto. Os IDs e valores exibidos em `--json` permanecem estáveis.

## Troca de conta, sessões compartilhadas e espaço

Com a troca automática ligada, uma sessão supervisionada do Claude ou do Codex passa para outra conta do mesmo provedor quando a quota de 5 horas ou semanal chega a `switch_at_used_percent` (padrão 90). Ela espera o agente terminar o turno, sem aprovação pendente nem texto digitado e não enviado. Um aviso de limite do provedor troca sem esperar o percentual. Isso exige o ID de sessão comprovado pelo processo em execução, disponível apenas no Linux.

Novas aberturas contam as sessões já abertas em cada conta, distribuindo o trabalho.

`nexus resume` lista as conversas de todas as contas e as reabre em uma disponível; `--all` inclui execuções de automação.

`nexus codex resume` abre essa lista só com o Codex, e `nexus codex resume --last` reabre a conversa mais recente do projeto, seja de que conta for. Informe uma conta (`nexus codex:trabalho resume`) para escolher você mesmo. Desde o Codex 0.168, o `/resume` digitado dentro do Codex esconde as conversas criadas por outras contas; ali, use `/resume <nome ou id>`.

A conversa só fica presa a uma conta enquanto está aberta nela, quando contas a continuaram separadamente ou se o Codex exigir quem a criou. O Nexus avisa.

Cada conta mantém a própria pasta do Codex até você rodar `nexus sessions unify`. Ele mostra a prévia de juntar tudo, inclusive os objetivos (`/goal`), em `~/.codex`; `--apply` executa, com todos os Codex fechados, e `--undo` devolve as pastas. As pastas anteriores são renomeadas, nunca apagadas. Só no Linux, e nunca com o preset `strict`.

O Claude guarda as sessões em segundo plano por conta. `nexus claude agents` lista as de todas as contas, e `nexus claude attach|logs|stop|rm|respawn <código>` age na conta certa. `nexus claude --continue` reabre a conversa onde ela está rodando; se essa conta estiver sem cota, ou se você pedir outra, o Nexus pergunta antes de encerrá-la e continuar em outro lugar. Para abrir o painel do próprio Claude, informe a conta: `nexus claude <conta> agents`.

`nexus storage` mostra o disco usado por conta. `nexus storage clean` mostra a prévia e `--apply` executa: remove caches de ferramentas de uma lista fixa, pula contas em uso e une por hard link os binários idênticos do Claude.
