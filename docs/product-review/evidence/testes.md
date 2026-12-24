# Baseline reproduzível · 24/12/2026 UTC

[Execuções, tempos e trechos sanitizados](execucao.txt) · [dependências](dependencias.txt) · [percurso](percurso.mjs.txt) · [performance](medicoes.jsonl) · [teste de contrato](eng-maestro.md).

## Identificação e fronteiras

- [Base fixada](https://github.com/IAPro-Community/nexus/tree/8b6eb504fe1e8b29a00c4bf09071d57d8d7ab59d) da release/v1.0.0, 4.554 arquivos por git archive, sem .git. Local e remoto coincidiram na consulta inicial. Git local completo até esse ponto. Alterações alheias simultâneas, inclusive no terminal e nas telas móveis, não foram levadas para a cópia.
- [Tag publicada](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1) em 11/12, 7e110c64456309a8a8eb59259165fb8c45a1996c, 148 commits antes. A API de releases indicou Linux e ativos DEB, CLI, Desktop e HUD. A [exceção de homologação](../../release-status.md) limita a interpretação. Recompilamos a tag. Não instalamos nem recertificamos os artefatos distribuídos.
- Durante a execução entrou [c22f6c8e](https://github.com/IAPro-Community/nexus/commit/c22f6c8e) na branch local. Apenas o E2E móvel e build em outra cópia foram atribuídos a ele. As cópias receberam diretórios de dados descartáveis.
- Linux 7.0.0-44-generic amd64, Intel Xeon Gold 5318Y, 16 CPUs disponíveis via nproc, GOMAXPROCS=5, Go 1.26.12, golangci-lint 2.13.2, Node 22.17.0, npm 10.9.2, Bun 1.3.9, Chrome 159.0.8154.112, Playwright 1.63.0 e @axe-core/playwright 4.13.0. Sem controle exclusivo da máquina.
- A base e o delta reutilizaram cópias de node_modules disponíveis. A tag usou instalação isolada congelada com scripts desabilitados. Versões instaladas na base não foram atestadas pacote a pacote. O relatório não prova reprodutibilidade binária. Go usou caches de módulos e compilação existentes. A versão do build de desenvolvimento pode dizer dev ou unknown pela ausência de .git.
- Só loopback, HOME novo, PATH reduzido às ferramentas de build e sistema, sem segredos, shell local e Git descartável. Usar um runner sem credenciais, sem agentes autenticados e sem acesso a arquivos privados. Nunca publicar URL de bootstrap ou estado de autenticação.

## Reprodução em Linux descartável

Requer a toolchain acima, Chrome em /usr/bin/google-chrome, dependências de desenvolvimento de GTK3/WebKitGTK 4.1, libsoup e compilador C. A partir da raiz do checkout com esta auditoria, em Bash, sem variáveis ou CLIs pessoais. Adequar PATH previamente para um ambiente de teste.

~~~bash
set -eu
E="$PWD/docs/product-review/evidence"
D=$(mktemp -d)
mkdir -p "$D/src" "$D/home" "$D/tmp"
git archive 8b6eb504fe1e8b29a00c4bf09071d57d8d7ab59d | tar xf - -C "$D/src"
cp -a web/node_modules "$D/src/web/"
cd "$D/src"
export HOME="$D/home" TMPDIR="$D/tmp" SHELL=/bin/bash GOMAXPROCS=5 TZ=UTC
export PLAYWRIGHT_EXECUTABLE_PATH=/usr/bin/google-chrome
npm --prefix web run build:check-budget
go build -trimpath -buildvcs=false -o nexus ./cmd/nexus
make quality
make web-verify
npm --prefix web run check:styles
npm --prefix web run test
make vet security
make e2e GO_TAGS=
make attention-e2e GO_TAGS=
make build-desktop build-hud
cp "$E/bench.mjs.txt" web/bench.mjs
cp "$E/percurso.mjs.txt" web/replay-review.mjs
node web/bench.mjs
H=$(mktemp -d)
git init -q -b master "$H/projeto"
HOME="$H" NEXUS_DATA_DIR="$H/dados" NEXUS_CONFIG_DIR="$H/config" NEXUS_STATE_DIR="$H/state" NEXUS_LOCAL_USAGE=off node web/replay-review.mjs
~~~

Para instalação limpa no lugar da cópia de node_modules usar `(cd web && bun install --frozen-lockfile --ignore-scripts)`, em linha com o lock versionado. Repetir cada verificação separadamente se um gate anterior falhar. Para o navegador usar `SKIP_BUILD=1 NEXUS_LOCAL_USAGE=off node web/scripts/e2e-NOME.mjs`, substituindo NOME pelo identificador do teste na tabela de [qualidade](../10-testing-audit.md). Para tag e delta usar nova exportação do SHA respectivo, sem SKIP_BUILD. As cópias de scripts de ensaio devem ficar apenas no diretório descartável. O percurso reproduz a sequência da exploração interativa com esperas agrupadas e confirma a saída depois da recarga. As capturas de campo vêm da primeira exploração.

## Tentativas e bloqueios resolvidos

1. A primeira chamada de limpeza de ambiente com um wrapper de env do host não produziu saídas. Descartada antes da coleta. Nas execuções válidas foi usado /usr/bin/env -i. O volume /tmp esgotou inodes durante parte dos testes Go, independentemente do espaço em bytes. Repetição com TMPDIR no volume de /var/tmp e cache de lint separado. Diretórios $D e $V no [extrato](execucao.txt) representam esses dois espaços.
2. A ausência de metadados no pkg-config bloqueou quality, security e testes desktop iniciais. Encontrado sysroot local previamente existente com GTK 3.24.52, WebKitGTK 2.52.6 e libsoup 3.6.6. Wrapper gtk definiu PKG_CONFIG_SYSROOT_DIR e PKG_CONFIG_PATH para usr/lib/x86_64-linux-gnu/pkgconfig e usr/share/pkgconfig sob essa raiz. Nenhum pacote global instalado. Os comandos de Make para Linux usam gtk3. O perfil alternativo sem tag para Wails permanece sem GTK4/WebKit 6.0.
3. Chromium baixado por Playwright ausente. Chrome local explícito resolveu split. A primeira execução de surface-isolation expirou ao esperar o shell. Repetida com SHELL=/bin/bash e outro TMPDIR, passou. As duas mudanças impedem atribuir causa única. O erro de Follow persistiu nas duas tentativas.
4. Wails sob Xvfb 1440 × 900, D-Bus e HOME próprios, HUD automático desativado. A captura [inicial](telas/wails-primeira.png) tinha apenas duas cores. Com LIBGL_ALWAYS_SOFTWARE=1, WEBKIT_DISABLE_COMPOSITING_MODE=1 e WEBKIT_DISABLE_DMABUF_RENDERER=1, [Hub visível](telas/wails.png) em janela 1280 × 800. Há alertas do barramento e de renderização. Confirma primeiro quadro, sem atribuição a uma flag individual. Sem evidência física de GPU, bandeja, HUD e múltiplos monitores.
5. Bancos, logs integrais e segredos não acompanham este dossiê. Não houve túnel público, smoke de agentes autenticados, modificação de máquinas de terceiros nem teste destrutivo. Controles de acesso foram avaliados por testes isolados e inspeção. A simulação de papéis não certifica dispositivos físicos.

## Segundo controle posterior

Também foi exportado [c78c2111](https://github.com/IAPro-Community/nexus/commit/c78c2111f4f6532da3650738eaa3f4165d8ec931) em diretório separado. Os três comandos finalphone no fim do [extrato](execucao.txt) usaram a mesma cópia de dependências Web da base. O build com verificação de tamanho falhou por CSS. O E2E reconstruiu sem a opção de exigir limite, repetiu a falha de Follow e permitiu executar mobile-flow no binário resultante. O [modo observação](telas/phone-c78c2111.png) preservou dimensões do computador. Digitar, interromper com Ctrl, devolver controle e reconectar em observação passaram com terminais reais e atenção simulada. Não houve reauditoria completa deste SHA.

## Controle final de orçamento e regressão

Em [2bbbf509](https://github.com/IAPro-Community/nexus/commit/2bbbf5097fbe0871a42168269a4ee3fffbd85540) repetimos em exportação limpa apenas o build com limite e o E2E de Follow. O CSS voltou a passar com 490,7 KB. A ação de novidades continuou interceptando o clique na linha 155. Ver [extrato latest](execucao.txt). Não avaliamos a entrega de notificações push nem estendemos os outros resultados da base a esse commit.
