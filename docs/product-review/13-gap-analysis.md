# 13 · Distância entre o Nexus e a direção escolhida

**Escolha proposta** — evolução incremental em direção à [ALT-B, com entrada ALT-A](12-greenfield-challenge.md). O produto de entrada precisa compensar o custo de abandonar uma rotina que já funciona. Retomar um terminal é demonstrável. A vantagem de recuperar uma tarefa de IA e decidir se o resultado merece aceite continua hipotética.

## Lacunas em ordem de uso

| Necessidade | Situação observável | Destino e decisão |
|---|---|---|
| Decidir instalar | [Release Linux](../release-status.md) e README divergem. O Hub introduz conceitos opcionais antes do projeto | Redesenhar a entrada e substituir o texto de disponibilidade por uma matriz derivada de artefatos verificados. REV-01, 05 |
| Abrir projeto e iniciar | [Projeto real sem provedor](evidence/telas/projeto.png), Direct FUN-049, perfis FUN-051 e quota FUN-052 | Reaproveitar o registro de projeto e shell. Reduzir configurações iniciais, conservar informação desconhecida e consentimento. REV-05 |
| Intervir sem tomar controle | O follow fica encoberto em [UX-01](06-ux-ui-audit.md). O controle de clique e a posse de entrada têm efeitos distintos | Ajustar barra e preservar leases. Reavaliar o fluxo móvel no controle c22f6c8e. REV-03 |
| Saber onde e como voltou | [Shell após reload](evidence/telas/reload.png), [dois ramos](evidence/telas/ramo.png), snapshots por projeto | Preservar restauração do runtime vivo. Reutilizar parcialmente identificação, explicitar modalidade de retomada e destino. REV-04, 06 |
| Decidir se terminou | Há [evidência em cenário simulado](evidence/telas/mission-attention-opened-mission.png), sem demonstração equivalente em uma retomada Direct com provedor real | Validar FUN-082 com protótipo reduzido sobre dados existentes. Não criar novo histórico. REV-06 |
| Delegar se necessário | [Contrato incompatível](evidence/eng-maestro.md) e confirmação incompleta | Substituir o mapeamento de fronteira e adiar expansão do recurso. Preservar executor independente. REV-02 |
| Operar e manter | [Concentração de estado](08-code-quality-audit.md), pouca [margem CSS](11-performance-costs.md), contrato amplo de aceite | Refatoração localizada e revisão de manutenção por superfície. Retirar só a rota experimental FUN-081 após prova de paridade. REV-07 a 10 |

## Cinco estratégias avaliadas para o mesmo resultado

Esforço relativo à equipe enxuta assumida. Curto significa primeiro incremento demonstrável sem migrar dados. Médio requer contratos ou execução lado a lado. Longo exige reconstrução de várias jornadas. Não são estimativas em calendário.

| Estratégia | Esforço e tempo até valor | Risco, compatibilidade e usuário | Manutenção, oportunidade e reversão |
|---|---|---|---|
| 1. Incremental | S–M por entrega, curto | Baixo a médio. Preserva dados, CLI e rotina. Diferenças de apresentação podem confundir | Mantém dívida localizada, libera piloto cedo. Reverter cada fatia isolada |
| 2. Refatoração estrutural | L, médio | Alto em concorrência e recuperação. Mesmo contrato público se houver paridade | Pode reduzir custo de alteração, adia aprendizagem se vier primeiro. Reverter por adaptador após comparar eventos |
| 3. Substituição gradual | M–L por módulo, médio | Médio a alto. Conservar uma única autoridade de escrita. Usuários podem ver duas versões | Custo temporário duplo. Justificável em interfaces incompatíveis. Voltar ao adaptador anterior sem reexecutar tarefas |
| 4. Reimplementação parcial | L–XL, médio a longo | Alto. Exige reproduzir arquivos, sessões e aprovações. Pode demandar reconfiguração | Paga novamente por casos raros e adia distribuição. Reversão difícil após gravações incompatíveis |
| 5. Reescrita completa | XL, longo | Muito alto. Risco de perder PTY, integrações e dados. Exige migração, treino e suporte paralelo | Captura capacidade disponível sem testar demanda. Reversão depende de manter versão anterior e ponte de dados |

Usar 2 apenas no caminho cuja mudança continua cara após caracterização. Usar 3 para um adaptador com falha reproduzida quando correção menor não bastar. Não há bloqueio demonstrado que justifique 4 ou 5. Se os [experimentos](19-validation-strategy.md) falharem, reduzir o investimento antes de mudar a arquitetura.
