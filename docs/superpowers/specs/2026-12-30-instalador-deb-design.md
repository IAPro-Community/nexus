# Instalador Linux (.deb) para usuário leigo

## Intenção
Na distribuição oficial, quem não programa instala o Nexus com um arquivo só, sem
terminal obrigatório, sem Go, npm ou pacotes `-dev`, e abre o Desktop pelo menu.

## Escopo (fase 1)
- Um `.deb` amd64 (`nexus`) com CLI, Desktop, HUD, atalhos e ícones, declarando as
  bibliotecas de execução.
- As CLIs de IA instaladas pelo usuário (nvm, `~/.local/bin`, bun, npm global)
  funcionam quando o Nexus é aberto pelo menu ou pelo serviço.
- Desinstalar não deixa o serviço web reiniciando em laço.

## Fora do escopo
- Assistente de primeira abertura (ativar serviço, avisar CLI ausente): fase 2,
  com plano próprio, por ser funcionalidade visível (i18n e anúncio).
- AppImage, rpm, arm64, Windows e macOS.

## Abordagens
1. `.deb` único (escolhida): o gerenciador resolve as dependências; menu e
   remoção vêm de graça.
2. AppImage: sem `sudo`, mas WebKitGTK difícil de embutir e menu/serviço manuais.
3. `.deb` separado para Desktop: não puxa GTK em servidor, mas obriga o leigo a
   escolher.

## Restrições e decisões
- Desktop e HUD são compilados com `gtk3` no Ubuntu 24.04: o pacote exige
  glibc >= 2.39 (Ubuntu 24.04+, Debian 13+).
- Binários continuam em `/usr/local/bin`, ao lado do marcador `.nexus-deb`, que
  impede o autoatualizador de sobrescrever um pacote do sistema.
- Servidor sem interface gráfica: quem usa o `.deb` passa a receber o GTK. Para
  esse caso continuam o `.tar.gz` e o `install.sh`.
