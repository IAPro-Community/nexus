# Verificação Web do Nexus

Base 4220a618b6c687485246983f8635f075e4ca305c com o patch local de design, em cópia isolada. A release avançou para 2e473d32 durante a rodada. Entre as duas revisões, as únicas diferenças em web/, internal/ e cmd/ estão nos testes Go manager_assignments_test.go e store_upgrade_test.go.

| Verificação | Resultado |
|---|---|
| Prettier e TypeScript | PASS |
| ESLint completo, Stylelint e arquitetura de estilos | PASS |
| Testes Web | 27 testes Node e 1.792 testes Vitest em 281 arquivos passaram |
| Visão geral, tema e i18n | 49 testes focados passaram |
| Build Web e CLI | PASS, incluindo orçamento do bundle Web |
| Navegador | 24 capturas, sem erro de página, console ou requisição, sem violações Axe e sem transbordamento detectado |

A execução agregada inicial foi interrompida pelo ambiente durante o lint.
As verificações acima foram confirmadas pelos comandos individuais e pelo
E2E. A tabela registra somente verificações concluídas nesta rodada. Veja
o [relatório de navegador](release-4220a618.json).
