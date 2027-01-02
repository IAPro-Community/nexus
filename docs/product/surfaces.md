# Web, Desktop e CLI

| Superfície | Melhor uso |
| --- | --- |
| **Nexus Web** | Controle, observação e administração no navegador local. |
| **Nexus Desktop** | Shell nativo Wails quando há evidência correspondente para a plataforma. |
| **Nexus CLI** | Scripting, diagnósticos, operação headless e terminal. |

Web e Desktop compartilham o Core quando a capacidade está disponível. Consulte a [matriz](../operations/platform-support.md) antes de tratar uma capacidade nativa como suportada.

## Trazer do Herdr e do Orca

Em **Projetos**, o botão **Trazer do Herdr ou Orca…** aparece quando uma dessas ferramentas tem dados neste computador. A janela mostra as pastas de cada uma e as conversas de Claude e Codex dessas pastas.

- Nada muda na outra ferramenta: o Nexus só lê nomes e caminhos de pastas.
- Nenhuma conversa vem marcada. Dá para trazer até 5 por vez, cada uma em um terminal, com a conta que você escolher. Nenhuma mensagem é enviada ao agente.
- Uma conversa aberta em outro lugar não pode ser trazida. Feche lá primeiro.
- Funciona só no próprio computador. Fora do Linux, dá para trazer só as pastas.
