# 17 · Roadmap por decisão de investimento

Aprovar primeiro a investigação de valor e os reparos que impedem uma demonstração honesta. Não aprovar uma campanha de expansão de plataformas neste ciclo. [Backlog completo](backlog/iniciativas.md). Nenhuma prioridade altera o contrato de release ou cria uma issue remota.

| Ordem | Iniciativa | Prioridade e esforço | Evidência que libera a etapa seguinte |
|---|---|---|---|
| 1 | REV-01 · publicações e instalação | P0, S | Fontes coerentes e versão que o participante pode reproduzir |
| 2 | REV-02 · travar e provar delegação | P0 para delegação, M por fatia | Contrato e autorização aceitos. Não bloquear pesquisa de Direct enquanto o recurso permanecer desligado |
| 3 | REV-03 · pausa da saída | P1, S | E2E de Follow verde com controle explícito |
| 4 | REV-04 · destino correto | P1, M | Identidade de projeto, pasta e ramo observada sem erro em troca de contexto |
| 5 | REV-05 · primeira entrega | P1, M | Entrada sem provedor e com provedor, guia acessível e cancelamento sem efeito |
| 6 | REV-06 · benefício líquido | P1, M | Iniciar entrevista desde o primeiro marco. Completar comparação e retorno após 3 a 5 |
| 7 | REV-07 · dependências de ferramentas | P1, S–M | Tratar antes do próximo pacote. Subir para P0 se confirmada exposição relevante |
| 8 | REV-08 · terminal | P2, M por fatia | Traços de paridade e evidência de alteração que exija separar o handler |
| 9 | REV-09 · recuperação | P2, M | Antecipar antes de qualquer migração irreversível. Provar restauração com versão anterior |
| 10 | REV-10 · frontend e rota interna | P3, S por grupo | Antecipar orçamento se build falhar. Medir redução e verificar consumidores |
| 11 | REV-11 · intervenção e suporte | P4, S na pesquisa | Incidente recorrente, usuário entende concessão e há compromisso que cobre operação |

**Atualização após o corte.** A verificação de CSS falhou em c78c2111 e passou novamente em [2bbbf509](evidence/testes.md). REV-10 permanece P3 nesse último recorte. Repetir o gate antes de empacotar.

## Alocação com capacidade limitada

O responsável de produto conduz EXP-01 e registra resultados e desistências. A manutenção dedica a primeira sequência a REV-01, contenção de REV-02, REV-03 e REV-04. REV-07 entra antes de empacotar. Revisão independente confere efeitos, permissões e custos. Se o mantenedor acumular papéis, pedir segunda revisão para habilitar despacho e migração. Isso é uma proposta de governança. Nenhum papel foi atribuído a pessoa específica.

Enquanto participantes são recrutados, testar REV-05 em protótipo. Evitar desenvolver o recibo inteiro antes de observar EXP-04. Uma evidência de perda, cobrança ou desvio de autoridade interrompe o piloto para correção, independentemente da fila.

## Portas de decisão

1. **Demonstração.** A mesma versão instala, abre projeto e mantém o trabalho identificável após perda do cliente. Release e recursos opcionais têm escopo explícito.
2. **Preferência.** Os [experimentos](19-validation-strategy.md) mostram economia líquida ou redução de erros e a pessoa volta voluntariamente. Se a vantagem for só na revisão, mudar a tese e a métrica. Se nenhuma vantagem sobreviver à comparação com a CLI, suspender expansão.
3. **Sustentação.** Outro mantenedor repete build e restauração. Cada integração candidata tem demanda documentada e custo atribuível. Só então selecionar mais plataformas, suporte pago ou operação distribuída.

Sem prazos artificiais. Calibrar estimativas após os primeiros itens com tempo de revisão, falhas, manutenção e suporte registrados.
