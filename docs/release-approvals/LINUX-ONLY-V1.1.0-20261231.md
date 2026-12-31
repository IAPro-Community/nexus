# v1.1.0 somente para Linux — decisão do owner (31/12/2026)

- **Pergunta feita:** a versão estável sai só para Linux agora, ou para Windows,
  macOS e Linux depois dos certificados?
- **Resposta do owner:** "só Linux agora".

## O que muda

- A `v1.1.0` publica somente Linux amd64: CLI, Desktop, HUD, DEB e `install.sh`.
- Windows e macOS continuam na versão de teste, sem assinatura.
- Fica dispensada a certificação nativa de Windows e macOS e, por consequência,
  o item `cross-platform-exact-sha` do contrato Agent Workspace v1.

## O que não muda

- A exceção vale para a tag `v1.1.0` exata. Qualquer outra versão, inclusive de
  teste assinada, volta a exigir as três plataformas.
- Não há variável de repositório que ative a exceção.
- Os outros 47 itens do contrato, o teste de 8 horas, a aprovação do NEX e a
  confirmação do owner antes da tag continuam obrigatórios.
- Este registro não afirma que Windows ou macOS foram homologados.
