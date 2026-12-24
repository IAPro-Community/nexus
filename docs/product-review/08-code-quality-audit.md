# 08 · Qualidade de código

SHA 8b6eb504. O problema prioritário é um contrato quebrado entre duas implementações tipadas. Tamanho e complexidade ajudam a escolher onde colocar testes antes de refatorar.

## Varredura reproduzível

[Método, exclusões e comandos](evidence/eng-metodo.md) · [Medições](evidence/eng-metrics.json). Contagem por árvore sintática em todas as plataformas. Tamanhos físicos incluem comentários e linhas em branco.

| Recorte | Arquivos | Linhas | Acima de 400 linhas | Acima de 1.000 |
|---|---:|---:|---:|---:|
| Go, cmd e internal | 717 | 161.417 | 109 | 22 |
| TS/TSX, web/src | 411 | 98.557 | 56 | 11 |

Dos 5.345 corpos Go examinados, 243 excedem 20 na aproximação ciclomática, 30 excedem 200 linhas e 18 alcançam seis níveis de controle. Os três maiores arquivos TS são catálogos de tradução. Separá-los só pelo tamanho oferece pouco benefício. No Go, os dois diretórios maiores são internal/nexus e internal/control/web, com 36 e 37 dependências internas distintas respectivamente. O grafo de imports estáticos não captura dependências comportamentais.

## ENG-01 · Fronteira React e Go, alta prioridade

A [prévia](../../internal/control/web/handlers_maestro_route_preview.go#L26) reutiliza a atribuição do [Bridge](../../internal/control/handoff/maestro_routing_preview.go#L19) em camelCase. O [envio](../../internal/control/web/handlers_maestro_runs.go#L23) redeclara a atribuição em snake_case. O [cliente](../../web/src/nexus/api.ts#L1203) reutiliza o tipo da prévia sem conversão. Depois, uma estrutura virada JSON cedo demais perde a semântica de coleção. As duas falhas foram reproduzidas em [teste do handler](evidence/eng-maestro.md). A compilação de cada linguagem isolada não detecta essas incompatibilidades.

**Decisão sugerida, M, risco alto.** Mapear explicitamente o corpo HTTP e manter a lista tipada até serializar para o Maestro. Descartar um segundo cliente e a flexibilização global do decoder. Exigir teste da serialização real, casos de IDs repetidos, faltantes, extras e trocados, revisão obsoleta, custo e repetição de envio. Ver [proteção de consentimento](09-security-audit.md).

## ENG-03 · Concentração de estado no terminal

[HandleWebSocket](../../internal/control/web/handler_terminal.go#L126) tem 650 linhas, índice de ramificações 129 e profundidade 7. Coordena aquisição do escritor, replay, promoção para agente, tratamento de entrada e mudança de tamanho na mesma função. Alterar uma condição requer raciocinar também sobre as goroutines e o encerramento da conexão. [Launch](../../internal/control/launcher/launcher.go#L143) tem 540 linhas e índice 125. O mesmo risco se estende ao contrato entre início do host e primeira anexação.

**Proposta, M por fatia, alto risco de regressão.** Caracterizar primeiro a sequência de quadros de dois clientes, perda de conexão, recusa de aquisição, replay, entrada UTF-8 e resize. Extrair o despacho de mensagens preservando a exclusividade de escrita, a ordem e o protocolo. Manter o loop de vida responsável por fechar recursos. Evitar um novo servidor de terminais. Comparar traços de antes e depois, executar com race detector e manter retorno por reversão isolada. O tamanho não prova perda de dados.

[Update da TUI](../../internal/tui/usage_table.go#L1304), líder do índice com 208 em 675 linhas, e [ExecuteNextStep](../../internal/nexus/runner/runner.go#L202), com 83 em 342 linhas, justificam testes de transição quando forem alteradas. Sem incidência observada, adiar divisão completa. O custo de mudar fluxos de execução supera o benefício de reduzir índices.

## ENG-04 · Fronteiras e estado do frontend

- [NexusWorkspaceSession](../../web/src/app/NexusWorkspaceSession.tsx#L735) tem 1.956 linhas e combina abertura de sessão, sincronização da rota, voz, renderização de superfícies e atenção. O custo atual é a quantidade de estados locais a considerar para alterar navegação. Risco futuro de reaplicar eventos no projeto errado. Separar primeiro a tradução entre rota e intenção de navegação em função pura, testando volta, recarga, troca de projeto e sessão encerrada. Manter o estado no proprietário atual enquanto não houver prova favorável a uma store global. M, risco médio.
- Há 16 referências diretas entre internals de features, em desacordo com os [limites documentados](../engineering/WEB_ENGINEERING_STANDARDS.md). Exemplo em [AgentsSurface L45](../../web/src/features/agents/AgentsSurface.tsx#L45). Há três grupos cíclicos incluindo tipos. Ao ignorar declarações exclusivamente de tipo, resta [ContextDrawer L5](../../web/src/design-system/primitives/ContextDrawer.tsx#L5) e [index L392 e L546](../../web/src/design-system/primitives/index.tsx#L392). O componente consome IconButton do agregador que o reexporta duas vezes. Extrair a dependência simples e preservar a exportação pública. Usar entradas públicas por feature ou mover utilitário efetivamente neutro ao shared. S por grupo, risco baixo a médio. Verificar o grafo, build, foco e testes dos consumidores.
- Dezesseis módulos não foram alcançados a partir das duas entradas pelo grafo relativo. [ComposerConversation](../../web/src/features/work/ComposerConversation.tsx) e [TerminalView](../../web/src/components/TerminalView.tsx) merecem rastrear referências em scripts, testes e histórico. [resources.ts](../../web/src/i18n/resources.ts) é usado pelos [testes de anúncios](../../web/src/features/work/featureAnnouncements.test.ts#L5). A ausência no grafo não basta para exclusão. S por candidato, risco variável. Eliminar apenas após confirmar ausência de consumidores e passar build, testes e comparação da jornada.

## Duplicação e dependências

[Análise textual](evidence/eng-duplicacao.py.txt), executável com python3 na raiz do SHA, encontrou [27 janelas distintas](evidence/eng-duplicacao.txt) de 20 linhas sobrepostas com mais de 500 caracteres após aparar espaços, repetidas entre arquivos. Dez pertencem ao par [escrita de memória](../../internal/control/handoff/maestro_memory.go#L335) e [consulta de contexto](../../internal/control/handoff/maestro_project_context.go#L180). Compartilham inicialização do subprocesso, encerramento, enquadramento e limites. A diferença de autorização é deliberada. Extrair só o transporte se houver mudança comum, mantendo a negociação e a mutação na mesma instância do processo. M, risco alto. Testar timeout, respostas incompletas e ausência de capacidade, verificando encerramento sem nova tentativa de escrita. Não converter janelas sobrepostas em percentual de código duplicado.

O [inventário de dependências](evidence/dependencias.txt) orienta atualizações. Scripts, ferramentas de qualidade e integrações opcionais impedem classificar uma dependência como dispensável apenas pela ausência em web/src. Não há nesta amostra justificativa para troca da stack.
