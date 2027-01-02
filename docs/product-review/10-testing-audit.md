# 10 · Testes e paridade

**NO_GO para homologação integral.** O conjunto principal de engenharia passou. Um E2E adicional falhou de maneira reproduzível, a admissão delegada falhou em caracterização e não há prova completa das 48 obrigações. Trata-se de avaliação do SHA auditado, sem modificar o status histórico de publicação.

[Ambiente e reprodução](evidence/testes.md) · [comandos, códigos de saída e contagens](evidence/execucao.txt) · [roteiro UX](06-ux-ui-audit.md).

## Resultados

| Verificação | Resultado e alcance |
|---|---|
| make quality, segunda execução | Passou em 277 s após recuperação do ambiente. 78 linhas Go de pacotes ok, 15 em cache, 3.419 PASS e 20 SKIP de nível superior no log. Os SKIP incluem helpers e casos opcionais. Não interpretar como contagem de jornadas. |
| Go sem cache em conjunto reduzido | 68 pacotes ok com `-count=1` em go-core2. Vet, security, builds desktop e HUD com gtk3 passaram. Nenhum símbolo vulnerável reportado em Go. [Bun](evidence/dependencias.txt) reportou 1 alto e 3 moderados, zero no recorte de produção. |
| make e2e GO_TAGS= | Passou em 468 s com race em terminal, protocolo, host e servidor Web. Race adicional em security, session, quota, scheduler e runner passou. attention-e2e passou. Não se executou race em toda combinação de plataforma. |
| make web-verify e estilos | Passaram formatação, tipos, lint, stylelint, arrays nulos, testes, i18n, build, sincronização e marcadores. check:styles e build:check-budget passaram. |
| npm --prefix web run test | 14 testes Node e 1.289 Vitest em 211 arquivos, incluindo anúncios, reveal e alvos de tour. Mesmo com essas verificações verdes, o botão do tour cobriu uma ação. |
| Contrato de admissão | [Overlay em banco descartável](evidence/eng-maestro.md) reproduziu 400 e 409. A aprovação dos dois testes de caracterização significa que reproduziram a falha esperada. |

## Matriz de jornadas do navegador

Entradas referem-se a scripts e2e-NOME.mjs em [web/scripts](../../web/scripts). Resultados na base, salvo indicação.

| NOME e capacidade | Observação | O que continua em aberto |
|---|---|---|
| hardening-verify · FUN-050 | Passou na base e na tag. [390 na tag](evidence/telas/tag-v1.0.1-390.png) e [390 na base](evidence/telas/base-390.png). Sete larguras de 320 a 1440 e menus via Escape | Guia aberto na primeira visita falha em axe. Navegador móvel real, leitores de tela e todos os presets |
| onboarding-accounts, first-run-import · FUN-049–052 | Passaram com provedores e contas de fixture. Configuração e cancelamento exercitados | Autenticação, transcript e consumo de provedor real |
| terminal-split-grid, surface-isolation, workspace-snapshots · FUN-001/054 | Passaram após ajuste de ambiente. Split testa CSS. Shell supervisionado manteve identidade, restauração não relançou encerrado | Queda da máquina e reconexão durante atuação simultânea |
| agent-terminal-follow · UX-01 | Duas falhas em 35 s por execução. [linha 155](../../web/scripts/e2e-agent-terminal-follow.mjs#L155) e [captura](evidence/telas/agent-terminal-follow-failure.png). WebSocket de provedor controlado | Passos após o clique não foram executados. Proibido mascarar com clique forçado |
| composer-workspace, composer-execution-spine, mission-attention · FUN-061–063 | Passaram com flags e simulações. A cadeia de preparação registrou cinco passos e ready=false | Não comprova GO, execução externa, custo ou aceite |
| capacity, stale-chunk-recovery, browser-design-inspect | Passaram nos cenários de capacidade, recarga e envio explícito ao alvo sem autoexecução | Indisponibilidade real, navegação compartilhada e revogação entre aparelhos |
| mobile-flow · apenas c22f6c8e | [Lista móvel](evidence/telas/delta-c22f6c8e.png), 24 combinações de tamanho, idioma e tema. Uma resposta sob guarda do servidor. Estados de atenção controlados | Não generalizar para a base ou pareamento pela internet |

**Controle posterior c78c2111.** [mobile-flow](evidence/telas/phone-c78c2111.png) passou com devolução de controle e recuperação em leitura. Follow voltou a falhar. O orçamento CSS foi excedido. No controle final 2bbbf509, o tamanho voltou ao limite e a falha de clique persistiu. [Resultados](evidence/testes.md).

## Estratégia de regressão

- **Preservar:** identidade do runtime, ordem de saída, isolamento de projeto, distinção ler/escrever, cancelamento explícito e ausência de relançamento na restauração. Gravar traços sintéticos com dois clientes antes de tocar no handler.
- **Corrigir:** converter ENG-01 em teste positivo do contrato serializado e negativos de autorização. Unir teste de sobreposição ao fluxo de leitura. Abrir o guia no teste de acessibilidade e verificar interação conforme [padrão de abas W3C](https://www.w3.org/WAI/ARIA/apg/patterns/tabs/).
- **Redesenhar:** comparar configuração sem CLI, com uma e com várias contas. Observar aceite e esforço em [EXP-02 a 04](19-validation-strategy.md). Não congelar textos ou coordenadas por screenshot.
- **Retirar:** remover o experimento FUN-081 só após provar equivalência das jornadas úteis, ausência de dependência e alternativa para links antigos. Manter dados.
- **Por alteração:** teste unitário da regra, contrato nas duas pontas e E2E do caminho afetado. Antes de alegar suporte, renovar evidência no SHA distribuído, exercitar restauração, recusa e atualização, com matriz de plataforma. [Aceite vigente](../product/agent-workspace-v1-acceptance.md) e [política de homologação](../release-status.md).
