# Homologação gráfica nativa do Nexus HUD

> Em 30/12/2026 o HUD anterior do Desktop foi removido e o Nex 2.0 passou a ser o
> único HUD nativo. Use `-NexPersistent` (Windows) ou `--nex-persistent` (macOS).
> Os modos de cápsula, popup destacado e os executores de Linux X11 e Wayland
> descritos abaixo testam o HUD removido e precisam ser refeitos para o Nex 2.0
> antes de gerar nova evidência.

Este procedimento comprova clique, popup, geometria, sombra, transparência e
arraste nos executáveis reais de Windows, Linux X11, Linux Wayland e macOS. Não
confundir com Playwright/Web E2E ou screenshot sintético.

## Preparação do candidato

Use um clone limpo da branch release/v1.0.0, com um único SHA completo de
40 caracteres. Compile Core, frontend e Nexus HUD a partir dessa mesma árvore,
com as versões de Go e Bun declaradas em docs/operations/platform-support.md.
Não reutilize executáveis antigos. Faça os testes em uma sessão gráfica
desbloqueada, sem outra instância Nexus HUD; os scripts evitam interferir
com instalações existentes e criam diretórios de dados isolados.

Os testes de mouse são executados localmente. Não enviam capturas ou contas
para servidores externos. Inspecione logs privados antes de compartilhá-los.

## Windows

Após executar o build nativo da release, no PowerShell, a partir da raiz:

    $sha = (git rev-parse HEAD).Trim()
    $hud = (Resolve-Path 'cmd/nexus-hud/build/bin/nexus-hud.exe').Path
    .\scripts\homologate-hud-native-windows.ps1 -HudExe $hud -EvidenceDirectory (Join-Path $PWD 'hud-evidence/windows') -ExpectedSha $sha -Cycles 20

O script usa Win32 para clique físico e medição de dimensões. As screenshots
incluem margem externa, permitindo observar a sombra que denuncia o retângulo.
No primeiro ciclo, identifica automaticamente se a apresentação usa janela
única ou popup independente. O Mascote atual utiliza cerca de 108 × 112 DIPs;
não reprovar a altura do personagem usando o limite antigo de 100 DIPs.
`-Detached` continua disponível quando é necessário **exigir** popup separado.

## Linux X11

Após compilar com make build-hud-wails, numa sessão X11 **real**:

    bash scripts/homologate-hud-native-linux.sh "$PWD/cmd/nexus-hud/build/bin/nexus-hud" "$PWD/hud-evidence/linux-x11" 20

Exige xdotool, ImageMagick (import), python3 e sha256sum.
A rotina identifica a janela compacta e, quando for aberto, o popup independente
como duas janelas X11 diferentes; o relatório inclui `presentation` para que
a evidência não confunda o Mascote com a Barra antiga.
Uma sessão Wayland retorna BLOCKED, não PASS; deve ter revisão separada,
adequada ao compositor. Xvfb não substitui evidência de transparência no
desktop de produção.

O script `test-nex-wayland-identity.sh` verifica apenas os IDs das janelas e
launchers em um compositor GNOME headless. Ele não cobre clique, hit regions,
sombra, transparência nem oclusão e não pode preencher a evidência Wayland do
agregador.

### Linux Wayland (sonda funcional GNOME 50)

O runner `scripts/homologate-hud-native-wayland.py` inicia uma sessão privada
`dbus-run-session` com GNOME Shell 50 em Wayland headless e monitor virtual
1440×900. Ele confere o SHA completo da `HEAD`, exige checkout limpo e binário
executável, inicia uma instância isolada do binário informado e observa ID da
aplicação e geometria. Depois executa 20 ciclos de abrir/fechar o painel,
verifica um recibo de clique no cliente de fundo e salva capturas PNG.

No checkout limpo da release, com um build HUD produzido desse mesmo SHA:

    sha=$(git rev-parse HEAD)
    python3 scripts/homologate-hud-native-wayland.py \
      "$PWD/cmd/nexus-hud/build/bin/nexus-hud" \
      "$PWD/hud-evidence/linux-wayland" --sha "$sha" --cycles 20

O runner requer `gnome-shell` 50, `dbus-run-session`, GTK4/PyGObject e
`findmnt`. Use um diretório de evidência novo, pertencente ao usuário e modo
0700. Não reutilize o HUD que já está aberto: o runner inicia o executável
fornecido em ambiente e diretórios temporários isolados. O script falha fechado
se o SHA divergir, a árvore estiver suja, o aplicativo/geometria não puder ser
observado ou a interação falhar.

`PASS_FUNCTIONAL_PENDING_VISUAL` comprova somente os ciclos e observações
funcionais desse compositor virtual. O JSON registra o SHA-256 do binário, mas
não cria `build_attestation` nem aprova a revisão visual ou o click-through
completo; esses campos ficam `NOT_TESTED`. O agregador exige o recibo de clique
Wayland e ao menos um ponto com contagem crescente, além da revisão humana. A
amostra cobre um ponto da borda da janela e não substitui inspeção manual de
todas as hit regions, sombra, oclusão, DPI, hotplug e arraste. Portanto, o agregador continua
`INCONCLUSIVE` até que essas evidências e a revisão humana do binário exato
sejam adicionadas. O runner headless não certifica GPU, compositor físico ou
outras distribuições Wayland.

## macOS

Após compilar o .app via scripts/build-wails-v3-macos-app.sh (conforme a
certificação de release), identifique o binário real em Contents/MacOS.
Execute:

    bash scripts/homologate-hud-native-macos.sh "/caminho/IAPro Nexus HUD.app/Contents/MacOS/nexus-hud" "$PWD/hud-evidence/darwin" 20

Pode ser necessário conceder permissões de Acessibilidade e Gravação da Tela
ao terminal que está executando o script; sem elas o teste permanece BLOCKED.
Exige swiftc e screencapture, já presentes num ambiente de desenvolvimento
macOS configurado.

O hit-test Quartz do Mascote está **desativado por padrão**. Para exercitar
o adaptador experimental, exporte `NEXUS_HUD_MAC_CLICKTHROUGH=1` **somente
na sessão de homologação** antes de executar o script, e valide com um
aplicativo real atrás do HUD, tanto em Retina quanto em múltiplos monitores.
A ausência dessa variável mantém a semântica anterior. A existência do
adaptador não equivale a PASS e o resultado permanece NO_GO até revisão
real com SHA/binário atestados. O CoreGraphics detecta a superfície compacta e compara a
janela de detalhes separadamente, quando houver. Problemas de enumeração de
janelas (por exemplo, permissão de gravação de tela ausente) devem ser
registrados como `BLOCKED`, nunca interpretados como aprovação visual.

## Resultados esperados

Cada script cria HUD_NATIVE_RESULTS.json, HUD_BEFORE.png, HUD_EXPANDED.png e
logs privados. O campo `presentation` distingue `legacy_single_window` de
`detached_popover`; ele deve corresponder ao modo realmente exercitado.
O máximo automático é PASS_FUNCTIONAL_PENDING_VISUAL, porque
capturar uma imagem não comprova ausência de sombra nem click-through.

A revisão visual real deve verificar: sombra retangular, fundo opaco,
clipping, desenho arredondado, posição junto à taskbar/dock, DPI,
reinicialização, três tamanhos, arraste e abertura/fechamento do popup.
Para click-through, colocar um aplicativo de teste atrás do HUD e clicar
na parte **transparente** da superfície; deve receber o clique, não o HUD.
Qualquer falha é NO_GO. Isso é distinto dos 20 ciclos de abrir/fechar.

Após revisão, preencher no JSON de cada plataforma:
- visual_shadow_review = PASS somente com evidência visual revisada.
- transparent_click_through = PASS somente após teste real desse comportamento.
- review.reviewer e review.reviewed_at_utc com responsável e timestamp UTC.
- build_attestation.source_sha e build_attestation.binary_sha256 obtidos
  ao confrontar o SHA do checkout com o hash do executável gerado por ele.
O binary_sha256 já é produzido automaticamente pelos scripts.
Não inventar ou preencher PASS para verificações não realizadas.

## Agregação fail-closed no mesmo SHA

    python3 scripts/verify-hud-native-evidence.py --sha SHA_COMPLETO --windows hud-evidence/windows --linux-x11 hud-evidence/linux-x11 --linux-wayland hud-evidence/linux-wayland --darwin hud-evidence/darwin --min-cycles 20 --output hud-evidence/HUD_CROSS_PLATFORM_SUMMARY.json

O agregador aceita GO somente para quatro relatórios do mesmo SHA, vinte
ciclos completos por plataforma, screenshots, revisão visual e de interação
explicitamente aprovadas, e atestado binário compatível. Falha funcional
confirmada retorna NO_GO. Qualquer evidência ausente retorna INCONCLUSIVE.
O relatório `linux-wayland` precisa vir de uma sessão Wayland real e de uma
sonda interativa adequada ao compositor; evidência X11/Xvfb não é substituta.
Enquanto não houver execução e relatório Wayland válidos, o agregador permanece
INCONCLUSIVE.

O gate acima não certifica assinatura/notarização, instalador,
todas as combinações de monitores ou permissões corporativas. Estes são
gates complementares. A matriz HUD continua NO_GO enquanto faltar evidência
de qualquer uma das quatro plataformas para o mesmo commit.

## CI e limites

Os workflows verificam sintaxe das automações nativas, o contrato de janela
Wails e os testes fail-closed do agregador e das ferramentas de controle e
homologação Wayland. Testes unitários não executam compositor ou HUD. Runner
headless e execução de aplicativo por oito segundos não equivalem a
homologação visual.
Não publicar tag ou afirmar paridade visual apenas pelo CI.
