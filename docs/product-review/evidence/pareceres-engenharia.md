# Pareceres independentes de engenharia

Base 8b6eb504, 24/12/2026. Quatro lentes aplicadas pelo mesmo revisor antes da síntese do conselho, sem consulta aos pareceres de mercado e UX. Representam julgamentos analíticos, sem entrevistas ou certificação externa.

## Arquiteto

O principal ativo é a sessão com vida própria. Conseguir desconectar a interface sem perder o processo justifica um SessionHost local e um protocolo de anexação. Simplicidade aqui significa um único responsável por tarefa e operação. Manteria a opção de trabalho direto sem Maestro. Congelaria expansão do modo delegado até demonstrar autorização, admissão e reconciliação. Mudaria essa decisão com uma execução reprodutível que sobreviva à queda do cliente e retorne um único recibo. Ver [mapa dos limites](../07-architecture-audit.md) e [ENG-01](eng-maestro.md).

## Staff Software Engineer

A falha mais instrutiva está em poucas linhas de integração. A segunda maior função Go por ramificações, em contrapartida, sustenta o terminal e merece testes antes de qualquer extração. Primeiro corrigiria o contrato com uma amostra real do cliente. Evitaria desmembrar toda a árvore por tamanho. Prioridade mudaria se regressões em terminal superassem a falha de admissão em frequência e alcance. Base em [métricas](eng-metrics.json) e [handler](eng-maestro.md).

## Segurança

Uma correção que torne a fila alcançável cria obrigação de provar o consentimento para a revisão efetivamente submetida. Até lá manteria a opção desligada. O custo é adiar uma possível vantagem competitiva. A evidência necessária é uma decisão vinculada a escopo, responsável, preço e versão, com revogação respeitada. Ver [ENG-02 e matriz de controles](../09-security-audit.md).

## DevOps e infraestrutura

Publicaria primeiro uma matriz reproduzível de binário, banco e versão do Bridge. Múltiplas plataformas e componentes têm custos de validação distintos. Manteria a distribuição limitada ao conjunto de evidências por SHA. Para mudar esse parecer exijo restauração comprovada de estado antigo e sessão funcional após atualizar e voltar. Base em [status atual](../../release-status.md), [rotina de release](../../../.github/workflows/release.yml) e [persistência](../../../internal/nexus/store/store.go).

Há tensão entre entregar cedo o desbloqueio e impedir efeitos reais sem confirmação. Um teste com Bridge substituído localmente permite verificar a correção enquanto a execução paga permanece desabilitada.
