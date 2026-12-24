# Especificação proposta · Primeiro resultado e retorno

[REV-03 a REV-06](../backlog/iniciativas.md) · [Problemas de interação](../06-ux-ui-audit.md) · [Experimentos](../19-validation-strategy.md).

| Condição | Experiência e informação necessária | Recusa ou recuperação |
|---|---|---|
| Sem CLI | Abrir pasta e terminal local visíveis no guia. Conectar provedor como escolha explícita. | Caminho inválido conserva entrada. Orientar em PT-BR, EN e ES. Repetir detecção sem importar conta. |
| CLI instalada | Mostrar instalação e autenticação separadamente. Com um recurso elegível, oferecer Direct. | Não tratar indisponibilidade como saldo zero. Nenhuma troca ou custo sem autorização. |
| Sessão aberta | Indicar projeto, pasta, ramo observado e possibilidade de escrita. Priorizar controle de leitura, pausa e retomada. | Não substituir HEAD desconhecido pelo ramo padrão. Sem posse, leitura apenas. O tour não pode cobrir ação ou adquirir controle. |
| Cliente voltou | Distinguir reconexão ao processo vivo, retomada nativa suportada e início de outra sessão. Mostrar o que não retorna. | Processo encerrado continua parado. Sem prova de identidade, oferecer verificar novamente. Antes de transferência, mostrar destino, dados incluídos e custo observável, permitir cancelar. |
| Resultado disponível | Protótipo de FUN-082 projeta diff e evidência já existentes, vinculados à revisão. Aceite humano separado de término técnico. | Evidência antiga, ausente ou inconclusiva não concede sucesso. Sem dado, exibir lacuna. Não persistir conteúdo sensível adicional. |

**Aceite de interface.** Caminho completo com teclado, toque e zoom, foco visível e restauração ao fechar. Nenhum botão operacional encoberto em 390, 768 e 1366 px ou janela interna estreita. Testar temas registrados, estados de carregamento e leitor de tela. Preservar os links antigos, consentimentos, atalhos e modo avançado por escolha. Reutilizar primitives, tokens, módulos SCSS, i18n, FeatureTour e catálogo de anúncios conforme [contrato](../../product/feature-discovery.md) quando a mudança real ocorrer.

**Aceite de produto.** Participante identifica sem orientação onde está, se o processo é o mesmo, se pode escrever e o que prova a conclusão. Comparar repetição, erros e tempo ativo com a CLI. O protótipo de resumo só avança se melhorar julgamento ou esforço sem aumentar falso aceite. Nenhuma nova API é requisito para o protótipo.
