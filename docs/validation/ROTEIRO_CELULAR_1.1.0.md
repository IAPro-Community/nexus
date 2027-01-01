# Roteiro no celular para a 1.1.0

Cerca de 10 minutos, com o Nexus instalado no computador e um celular fora da
mesma rede (use os dados móveis). Nada aqui foi testado em aparelho físico: os
roteiros automáticos usam um navegador que imita o celular.

Anote para cada linha **OK** ou o que apareceu. Uma captura da tela basta.

## Preparar

1. No computador: **Configurações → Acesso remoto → Ativar Acesso Remoto**. Se
   já aparecer **Tunnel Ativo**, siga.
2. Em **Permissão do próximo convite**, escolha **Controle completo**.
3. Toque em **Conectar Dispositivo** e leia o QR code com o celular (ou digite o
   código de acesso).

## Conferir

| # | No celular | Esperado |
|---|---|---|
| 1 | Abra o início | A lista de agentes aparece sem tocar em nada; quem espera resposta fica no topo |
| 2 | Abra um agente e toque em **Terminal** | A tela do terminal aparece; abrir não tira o teclado do computador |
| 3 | Toque em **Digitar**, escreva uma linha e envie | O computador mostra a linha uma única vez |
| 4 | Desligue os dados móveis por 10 s e ligue | O terminal volta sozinho, sem repetir o que foi digitado |
| 5 | Bloqueie a tela por 1 minuto e desbloqueie | O terminal volta e aceita **Digitar** |
| 6 | Toque em **Ativar avisos** e faça um agente perguntar algo | O aviso chega com o app fechado e abre o agente certo |
| 7 | Com a voz ligada, toque no microfone e dite uma frase | O texto fica no campo para revisar; nada é enviado sozinho |
| 8 | Adicione à tela inicial e abra pelo ícone | Abre sem a barra do navegador |
| 9 | No computador, **Dispositivos pareados → Revogar** | O celular perde o acesso na hora |
| 10 | No computador, **Parar Tunnel** e ative de novo | O celular mostra que o endereço mudou e oferece um caminho |

O endereço do túnel temporário muda a cada reinício do Nexus: depois de uma
instalação nova, pareie de novo.

## Na janela do Nex, no computador

| # | Ação | Esperado |
|---|---|---|
| 11 | Abra o painel do Nex, aba **Conversa** | Com a voz ligada, há um microfone ao lado do campo |
| 12 | Dite uma frase | O texto fica no campo; só vai quando você enviar |
