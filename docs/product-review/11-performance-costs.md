# 11 · Desempenho e custo de entregar trabalho

## Medições locais

Cinco processos novos do Core sem CLI de IA, cinco contextos novos no mesmo Chrome e um recarregamento por contexto. Perfil temporário, PT-BR, 1366 × 768, loopback, CPU compartilhada com outros testes. A leitura da URL inclui a espera do processo e uma sondagem local a cada 30 ms mais o tempo do comando. Resultados em [JSONL](evidence/medicoes.jsonl), [programa de medição](evidence/bench.mjs.txt) e [ambiente](evidence/testes.md).

| Indicador | Mediana | Intervalo observado |
|---|---:|---:|
| Processo até URL disponível | 295 ms | 275–379 ms |
| Processo até guia visível | 1.454 ms | 1.376–1.490 ms |
| Processo até Hub após Escape automático | 1.476 ms | 1.393–1.513 ms |
| Recarregar e visualizar Hub | 1.074 ms | 546–1.442 ms |
| RSS do servidor após recarregar | 52.116 KiB | 51.604–53.448 KiB |
| Bytes de recursos transferidos, primeira visita | 552.647 | 460.332–552.669 |
| Bytes de recursos transferidos após reload | 9.280 | 9.260–9.313 |

Os campos first e warm registram quantidade de entradas, transferSize e decodedBodySize do Resource Timing 800 ms depois do Hub. Excluem o HTML de navegação. A variação é compatível com reaproveitamento de cache. Atribuir a melhora exclusivamente ao service worker exigiria desativá-lo em controle separado. Perfil novo não esfria o cache do sistema operacional. O processo do servidor consumiu 0 a 1 tick de CPU em janelas ociosas de três segundos a 100 Hz. Resolução insuficiente para estimar energia ou custo contínuo. Navegador, filhos e GPU estão fora do RSS.

| GET local autenticado | n | Mediana em ms | Mín.–máx. em ms |
|---|---:|---:|---:|
| /api/v1/projects | 20 | 8,45 | 5,1–30,9 |
| /api/v1/providers | 20 | 9,10 | 6,4–25,6 |
| /api/v1/resources | 20 | 8,65 | 5,8–26,8 |
| /api/v1/session | 20 | 9,50 | 5,9–29,5 |

Todas responderam 200. Quatro chamadas sequenciais por rota e processo, incluindo o cliente Playwright. A [auditoria de novembro](../evolution/02-PERFORMANCE-AND-USABILITY-AUDIT.md) relata sondagens de CLIs instaladas. Esta amostra sem provedores não permite declarar a regressão resolvida. Não houve perfil SQL representativo. Antes de mudar índices, repetir listagem, retomada, busca e migração com históricos anonimizados de diferentes tamanhos, medir tempo de bloqueio, plano de consulta e RSS sob concorrência.

## Peso distribuído

| Fonte compilada | dist em KB | CSS em KB | JS de entrada em KB |
|---|---:|---:|---:|
| v1.0.1 | 7.343,4 | 448,5 | 185,0 |
| 8b6eb504 | 7.835,9 | 494,3 | 185,1 |
| c22f6c8e, controle adicional | 7.855,9 | 499,2 | 185,2 |
| c78c2111, segundo controle | 7.884,9 | 504,6 | 185,2 |
| 2bbbf509, controle final | 7.875,0 | 490,7 | 185,6 |
| Limite vigente | 8.000 | 500 | 220 |

[Saídas de build](evidence/execucao.txt) e [política](../../web/scripts/build.mjs#L277). O tamanho da pasta incorporada ao binário não é o tráfego inicial. O incremento observado do CSS entre a tag e a base é 45,8 KB. Em c22f6c8e restam aproximadamente 800 bytes. Em c78c2111 o CSS excede o limite em 4,6 KB e build:check-budget falha. A mudança de estilo envolve [PhoneTerminal.module.scss](https://github.com/IAPro-Community/nexus/blob/c78c2111/web/src/features/mobile/PhoneTerminal.module.scss). A contribuição exata exige medir a saída minificada. O controle do commit 2bbbf509 volta a passar com margem de 9,3 KB. Não elevar limites antes de atribuir os maiores incrementos. Medir por módulo, verificar repetição e carregar estilos de superfícies opcionais sob demanda apenas se os ganhos superarem o risco de quebra da ordem da cascata. Comparar primeiro quadro, abertura subsequente e temas.

## Economia de cada tarefa

[Custos](../../internal/nexus/cost_application.go), [testes de confirmação](../../internal/nexus/cost_application_test.go), [seleção de recursos](../../internal/nexus/scheduler.go) e [uso e quota](../product/providers-and-usage.md) são pontos de auditoria. Os testes de atribuição e revalidação de aprovação tratam de contabilização. Não provam precisão contra faturas.

- Separar tokens de entrada, cache, saída, reprocessamento de contexto e tentativas por provedor, modelo e versão de tarifa. Não somar preço equivalente de API com uma assinatura já paga como se fossem duas cobranças. Conservar desconhecido em falha parcial de observação.
- Para cada grupo comparável, dividir custos observados de **todas** as tentativas pelo número de entregas aceitas. Publicar junto a proporção com custo conhecido, minutos humanos de supervisão e retrabalho. Sem aceitações, razão indefinida. Reportar custo marginal e rateio de assinaturas separadamente.
- Avaliar no mesmo conjunto versionado de tarefas curtas, retomadas e trabalhos com revisão. Alternar CLI, Direct e delegação quando habilitada, fixar versão, limite, contexto autorizado e testes ocultos. Registrar fallback, consentimento, falhas e aceite independente. Medir ganho líquido e qualidade após correção.
- Usar Git para diferença, testes para verificações repetíveis e regras para elegibilidade antes de gastar inferência. Modelo só para decisões que exigem interpretação. Não transferir histórico entre provedores sem consentimento. Invalidar cache ao mudar revisão, política ou autorização.
- Infraestrutura local transfere custo ao dispositivo. Distribuição, assinatura, suporte e adaptação por versão de CLI continuam a cargo do projeto. Medir horas de manutenção por integração, incidentes por versão, custo de CI e horas de suporte por piloto. [Modelo de sustentabilidade](04-product-strategy.md).

**Não validado:** preço por operação, confiabilidade de modelo, tokens economizados, taxa de acerto de roteamento, faturamento, retenção, carga sustentada e capacidade de múltiplos usuários. Nenhuma chamada paga foi usada.
