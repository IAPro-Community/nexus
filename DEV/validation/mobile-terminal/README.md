# Terminal no celular

A digitação direta, o editor opcional e a revisão do ditado entraram na
release local no commit 35f41b6c0189f27b58fda31525d886c5467d051b. A revisão
deste layout parte desse commit e inclui alterações locais para manter Tab,
Ctrl e Esc ao alcance. **Mais teclas do terminal** revela setas, Shift+Tab,
Enter e Ctrl+C. A barra quebra linhas em telas estreitas. O editor guarda
um rascunho por agente e o completamento de nomes de arquivos vem do shell.
O catálogo de descoberta passou à revisão 3.

| Captura do Playwright | Resultado |
| --- | --- |
| [Antes](antes-barra.png) | Ctrl parcialmente cortado na barra horizontal. |
| [Barra compacta](atalhos.png) | Atalhos frequentes, Texto e microfone visíveis. |
| [Mais teclas em 320 × 400](mais-teclas-320.png) | Setas disponíveis para editar na linha atual. |
| [Revisão do ditado](revisao-ditado.png) | A resposta simulada entra no rascunho. |

As imagens usam dados sintéticos em Chromium. A foto pessoal serviu de
referência e não foi incluída.

## Reprodução local

    make build
    make web-verify
    SKIP_BUILD=1 NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-mobile-flow node web/scripts/e2e-mobile-flow.mjs

O teste usou Bash real e navegador com toque emulado. Em 320 × 400,
verificou o alcance dos controles, áreas de toque e a edição de um
comando com a seta. Também repetiu acentos, Tab, Ctrl+C, revisão de
colagem e a devolução de controle ao computador. A revisão de voz simulou
a captura, a recusa do microfone e a resposta do provedor.

O gate de publicação segue **NO_GO**. O manifesto registra capturas
documentais de 35f41b6c. O comando make docs-verify recusa certificar as
alterações locais na interface. Ainda faltam o SHA publicado e a
verificação com teclado e microfone físicos em iOS e Android.
