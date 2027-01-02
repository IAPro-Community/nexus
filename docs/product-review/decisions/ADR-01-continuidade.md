# ADR-01 · Continuidade local e proprietário único por execução

**Proposta de auditoria, pendente de decisão.** [Cenários](../13-gap-analysis.md) · [Contratos existentes](../../architecture/MAESTRO_EXTERNAL_AUTHORITY_ADR.md) · [Arquitetura-alvo](../16-target-architecture.md).

## Contexto e decisão

O terminal real conservou a saída após reload e o teste de snapshot conservou o runtime. A [submissão delegada](../evidence/eng-maestro.md) falhou antes do executor. Atribuir os dois resultados à mesma camada incentivaria uma migração desnecessária.

Manter Direct independente. Conservar o Core como autoridade do workspace e das referências operacionais, o SDK como biblioteca versionada e o Maestro como autoridade do serviço delegado, memória semântica e método conforme o contrato vigente. Nunca mudar o executor de um run em andamento. A UI informa estado observado, inclusive desconhecido. O protocolo de reconciliação é o do proprietário. Se ele não comprovar aceitação, não repetir o despacho automaticamente.

## Opções, efeitos e reversão

- Tornar toda sessão dependente do Maestro impediria a primeira jornada durante indisponibilidade. Duplicar o executor local permitiria interpretações divergentes de conclusão e cobrança. Ambos descartados.
- Preservar CLI, dados e tipos públicos. Mudanças no transporte delegado exigem prova de compatibilidade de cada lado. [Especificação](../specs/delegacao.md).
- Custo M por fronteira, suporte a estados degradados e demanda por testes entre linguagens. [REV-02, 04, 06, 08](../backlog/iniciativas.md). Reverter projeção e bloquear novas submissões sem transferir ou apagar runs.
- Reabrir esta decisão se o piloto exigir colaboração simultânea entre máquinas com autoridade compartilhada ou se o contrato do Maestro mudar. Nenhum desses requisitos está validado.
