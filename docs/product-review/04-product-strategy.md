# 04 · Estratégia de produto

**Recomendação estratégica provisória — REPOSITION. Confiança média na necessidade de foco e baixa na demanda do nicho.** Testar o Nexus como ferramenta para retomar e conferir trabalho local interrompido. Público inicial de desenvolvedores Linux que mantêm sessões de CLIs diferentes. A proposta anterior de workstation continua válida como descrição técnica.

## Por que alguém mudaria de hábito

O [Direct](../product/direct.md) permite começar sem planejar uma Mission. A [política de funcionalidades](../architecture/optional-feature-flags.md) e o [código](../../internal/nexus/feature_flags.go) reservam Composer, Flow e Missions para ativação explícita. A [issue #232](https://github.com/IAPro-Community/nexus/issues/232) já reconhece a prioridade da sessão. Promover uma promessa avançada em primeiro lugar dificulta a avaliação do pacote padrão. A mudança proposta é dar ao usuário um motivo verificável para preferir essa sessão ao terminal atual.

**Demonstração candidata.** Abrir projeto descartável com uma CLI compatível, pedir uma alteração pequena e perder a conexão do cliente. Ao voltar, identificar o projeto e distinguir sessão viva, retomada solicitada ou contexto transferido. Ver o diff, conferir um teste e recusar uma conclusão incompleta. Repetir com a CLI nativa. O argumento só se sustenta se a experiência poupar esforço ou evitar erros observáveis.

## Escolhas e conflitos

| Tensão entre os [pareceres](evidence/pareceres-mercado.md) | Decisão proposta | Custo aceito e revisão |
|---|---|---|
| Fundador quer uma CLI, pesquisa aponta alternativas nativas fortes | Começar com uma CLI e comparar a segunda em tarefa separada | Diferenciação menos visível na primeira visita. Abandonar segunda etapa se o público só troca modelos |
| Estratégia enfatiza incidentes, crescimento precisa de valor imediato | Primeira vitória é um resultado aceito. Recuperação é a demonstração seguinte em projeto descartável | Evitar provocar falhas artificiais no trabalho do usuário. Rever se incidentes reais forem raros |
| Crescimento quer alcance, investimento exige sustentabilidade | Piloto opt-in em Linux antes de aquisição ampla | Perda de alcance inicial. [Release pública](../release-status.md) limita evidência de plataforma |
| Ambição de plataforma e capacidade de manutenção limitada | Preservar acesso e histórico, priorizar Direct e evidência. Evitar adicionar uma superfície obrigatória | Menos recursos anunciados. [Contrato de aceite](../reference/agent-workspace-v1.json) permanece integral até decisão formal |

## Distribuição e sustentabilidade

- **Entrada.** Instrução reproduzível no ponto de instalação, matriz de CLI e versão efetivamente testadas, exemplo local com falha recuperável e saída para quem prefere a ferramenta nativa. Indicar separadamente release, branch e opcionais.
- **Retorno.** Verificar se um participante usa espontaneamente outro projeto ou retoma trabalho sem ajuda na semana seguinte. Adiar divulgação se a operação depender do criador.
- **Comunidade.** Manter o [núcleo Apache-2.0](../../LICENSE). Testar contribuição de um caso de compatibilidade por outro mantenedor, medindo esforço de revisão e custo de CI. Patrocínio só entra como receita quando confirmado.
- **Serviço opcional.** Explorar suporte de compatibilidade e validação de ambiente para equipes com demanda comprovada. Pedir compromisso de piloto antes de desenvolver uma camada comercial. Preservar direitos da Community e custos de provedor explícitos.
- **Limite econômico.** Comparar mensalmente patrocínio e margem de suporte recebidos com horas de manutenção valorizadas pelo responsável, CI, distribuição e atendimento. Para uso interno, comparar tempo poupado líquido com esse custo, sem registrá-lo como receita. Hoje faltam dados para fechar a conta.

A [saída da bloop](https://www.vibekanban.com/blog/shutdown) justifica cautela com volume gratuito como sinal econômico. Se [HIP-01](02-problem-discovery.md) falhar, testar revisão de evidências HIP-04 apenas quando emergir em incidentes reais. Se ambos perderem para as opções existentes e não houver manutenção sustentável, interromper expansão e reconsiderar investimento. Ver [alternativas](12-greenfield-challenge.md) e [protocolo](19-validation-strategy.md).
