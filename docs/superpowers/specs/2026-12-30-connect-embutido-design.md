# Nexus Connect: o computador dentro do Connect

Pedido do dono em 30/12: melhoria substancial no Nexus Connect, principalmente
trazer o computador por iframe.

## Hoje

- O celular entra em `connect.nexus.iapro.club` e é mandado, por
  `location.assign`, para um endereço aleatório `*.trycloudflare.com`. No app
  instalado isso abre barra de endereço (Android) ou sai para o Safari (iOS), e
  quando o endereço muda a pessoa precisa voltar e tocar em Abrir de novo.
- O Nexus proíbe ser emoldurado (`frame-ancestors 'none'`) e usa cookie
  `SameSite=Strict`, então um iframe simples não funcionaria.
- O Connect publicado foi gerado de um ramo antigo do IAPro-SDK e está sem as
  notificações que a documentação do Nexus promete.
- Se o computador dorme, o acesso remoto cai.

## Desenho

O Connect mantém o endereço fixo e mostra o Nexus num iframe, com uma barra
fina (nome do computador, estado, recarregar, abrir em tela cheia, sair).

Lado Nexus:

1. O link de sessão ganha `&embed=1`. Connect antigo ignora; Nexus antigo não
   manda, e o Connect navega como hoje.
2. Só no hostname do túnel ativo, `frame-ancestors` libera apenas a origem do
   Connect. Em `localhost` continua `'none'`.
3. Sessão aberta pelo Connect e emoldurada usa cookie
   `SameSite=None; Secure; Partitioned` (Chrome, Firefox, Safari 26.2+). O
   CSRF por cabeçalho e a checagem de Origin continuam.
4. A tela emoldurada avisa o Connect por `postMessage`, sempre com origem de
   destino fixa: pronta, bloqueada, tela atual, pedir reconexão, abrir avisos.
   Nenhuma mensagem leva token ou conteúdo.
5. "Manter o computador acordado" enquanto a conexão estiver ativa.

Lado Connect (IAPro-SDK, `services/remote-registry`):

1. Partir de `main` (com notificações) e reaplicar o visual publicado.
2. Tela do visualizador: altura acompanha o teclado (`visualViewport`), áreas
   seguras, volta à mesma tela ao reconectar, tela ligada (wake lock),
   microfone e área de transferência delegados.
3. Se o navegador bloquear o cookie, abrir em tela cheia como hoje. Se o
   computador demorar 20 s, a barra oferece a página inteira, sem sair sozinho:
   num celular com rede lenta, navegar por conta própria atrapalharia.
4. CSP: `frame-src https://*.trycloudflare.com`.

Sair dentro do quadro (`remoteconnect:leave`) fecha o visualizador em vez de
reconectar, o que desfaria o logout.

Protocolo neutro (`remoteconnect:*`), sem nada específico do Nexus no SDK.

## Fora desta rodada

Cifra ponta a ponta do tráfego (hoje o TLS termina na Cloudflare), conexão
direta por WebRTC e resumo de agentes na lista de computadores.

## Publicação

O Connect publicado é um Worker de produção. Publicar e enviar ao IAPro-SDK só
com autorização do dono.

## Fontes

- WebKit, Safari 26.2 (volta do CHIPS): https://webkit.org/blog/17640/webkit-features-for-safari-26-2/
- Código publicado conferido em 30/12: `assets/launcher.js` chama
  `location.assign`.
