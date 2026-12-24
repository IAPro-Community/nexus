# 16 · Arquitetura-alvo proposta

[Estado atual](07-architecture-audit.md) · [Diagrama](diagrams/arquitetura-alvo.md) · [Diagnóstico do contrato](evidence/eng-maestro.md).

O primeiro caminho deve permitir abrir um projeto, trabalhar e retomar a sessão com um único provedor. Delegação persistente pode entrar quando o usuário precisa de plano, controle de custo ou verificação. Preservar Go, React, Wails, terminal supervisionado, SQLite e bibliotecas atuais enquanto medições não exigirem mudança.

| Decisão proposta | Benefício e restrição | Alternativa, custo e risco |
|---|---|---|
| Manter Direct independente e processos de sessão separados da janela | Reconexão sem adicionar dependência externa. Validar reinício e perda do cliente sem duplicar o processo. | Tornar Maestro obrigatório no primeiro uso aumenta requisitos. M para estabilizar, alto risco se alterar o protocolo. |
| Adaptar cada fronteira explicitamente | Tipos de domínio permanecem tipados até a saída. Usar um exemplo serializado compartilhado por React e Go e um adaptador do contrato externo. | Gerar automaticamente todos os clientes adicionaria manutenção ampla para uma divergência localizada. M para ENG-01, alto risco ao habilitar execução. |
| Preservar um proprietário por execução | O Core apresenta tarefas e acompanha recibos. [MissionRunner](../../internal/nexus/runner/runner.go#L147) supervisiona apenas trabalho local. Maestro recebe, executa, cancela e reconcilia trabalho delegado. | Um fallback local pode duplicar trabalho após falha de comunicação. M para testar invariantes, alto risco de custo. |
| Manter o SDK como dependência fixada | Reaproveitar parsing, classificação e decisão neutra após comparar as mesmas entradas com resultados anteriores. Autorização, persistência e custódia permanecem no host. | Substituição em massa sem paridade arrisca semântica de quota e perfis. S por contrato puro, M–L para roteamento. |
| Separar projeção operacional e memória semântica | Estado, referências de recibos e recuperação local continuam em SQLite. Memória delegada usa interface oficial, seguindo o [ADR de autoridade](../architecture/MAESTRO_EXTERNAL_AUTHORITY_ADR.md). | Ler o armazenamento privado externo criaria acoplamento a formato e versões. L para migração, alto risco de perda. |

## Ordem de transição

1. Congelar casos válidos e recusas nas duas fronteiras. A prévia não autoriza a execução. A confirmação deve preservar a revisão e o escopo exibidos. Testar com Bridge local substituído e sem gasto.
2. Provar reconciliação após desconexão. Pedido admitido, processo iniciado e entrega verificada são estados diferentes. Falha de resposta exige consulta do recibo existente antes de novo envio. Recusar operação sem capacidade negociada e indicar o motivo. Preservar Direct.
3. Extrair partes do terminal e da navegação apenas sob testes de paridade. Comparar eventos e transições públicas. Evitar alterações simultâneas de protocolo, armazenamento e interface.
4. Exigir [restauração demonstrada](09-security-audit.md) antes de migração persistente. Se necessária, executar em cópia com inventário, conferência de integridade, controle de versão do estado, diário de recuperação e simulação de interrupção. Preservar o legado até aceite. Recuar isolando novas admissões e reconciliando recibos existentes com seu proprietário original.

Esta proposta não exige criar serviços, alterar schema do produto ou trocar o executor atual durante a auditoria. Aceitação futura depende de testes reais de integração entre versões identificadas, em ambiente autorizado.
