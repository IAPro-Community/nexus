# IAPro Design — adoção local

A Skill [Frontend Excellence](/projetos/tools/iapro-skills/skills/skill-frontend-excellence/SKILL.md) compartilha seleção de referência, descoberta de componentes, validação de tokens e revisão visual. O [contrato Nexus](../../../DESIGN.md) preserva o Fluent 2 como referência principal e os tokens locais como fonte de produção.

## Entrega local

O maestro retirou o Muse desta entrega. A seleção automática foi verificada
em Codex, Claude Code e Antigravity. A preparação do pacote continua
compatível com descoberta no Muse para uma etapa futura.

- Calango está na branch local `fix/175-iapro-design-adoption`, em
  `/projetos/iapro-design/Calango-develop`, com contrato, regras de agente,
  perfil e ajuste do site aplicados sobre `e778049`.
- O site do Orquestrador Maestro está na `main` local em
  `/projetos/iapro-design/Orquestrador-Maestro-main`, sobre `3549faa`,
  com contrato, regras de agente, perfil e ajustes de contraste e navegação.
  O checkout que contém trabalho de runtime permanece separado.

A conferência reversa dos patches confirmou que os arquivos aplicados
coincidem com os que passaram nos testes. As alterações estão nas worktrees
locais. Abertura de PR, revisão, merge e publicação seguem o fluxo de cada
repositório.


## Integração nas branches locais

| Projeto | Branch local | Commit de implementação |
|---|---|---|
| Nexus | `release/v1.0.0` | `f20adf65` |
| IAPro-SDK | `feat/nexus-parity-runtime-classifier-flags` | `0dffcd9` |
| Nexus-Site | `feat/nex-companion-integration-20261113` | `3ba3ae8` |
| Calango | `develop` | `b99935f` |
| Orquestrador-Maestro | `main` | `018414d` |
| AIOffice | `main` | `a0a5180` |
| chat-maestro | `main` | `208190a` |
| demo-repository | `main` | `7c0fe0e` |
| orquestrador-site | `main` | `e9f13c8` |
| Radar | `main` | `a1bcda0` |
| Catálogo de Skills | `main` | `9195bee` |

O Calango recebeu a mudança na develop por fast-forward da branch da issue.
O SDK e o Nexus-Site receberam a adoção nas branches de trabalho em que
foram validados. O commit Nexus listado contém a implementação Web. A
documentação e as evidências são versionadas separadamente na mesma release.
O escopo de integração é local, sem push, publicação ou mudança de
estado da issue. Alterações concorrentes do backend do Nexus e do runtime
do Maestro ficaram fora dos commits.

## Cobertura

| Repositórios | Adoção e evidência |
|---|---|
| Nexus | DESIGN.md, perfil e regras de agente. 18 capturas antes e 18 depois no Project Hub e na visão geral, mais 24 capturas com variações de tema, idioma e fonte. |
| Nexus-Site e IAPro-SDK | Contrato, perfil e regras de agente. Astro e consumidor isolado do launcher SDK, respectivamente. |
| AIOffice, chat-maestro, radar, orquestrador-site e demo-repository | Contrato, perfil e regras nos clones em /projetos/iapro-design. 60 renderizações finais em Chrome ou Chromium, incluindo as extensões. |
| Calango e Orquestrador-Maestro | Propostas em [contratos](contratos), com correções testadas em cópias isoladas. QA da Web, kit e site Calango, além do site do Maestro. O Electron também passou em três larguras. No recorte avaliado, Flutter tem pacotes de tema e SDK Dart, sem aplicativo em apps/. |
| skills | Pacote portátil preparado no catálogo local. |
| VideoGo e PostNow | Produção de vídeo e conteúdo via CLI. Os templates de composição do VideoGo não correspondem a páginas de produto. |
| skills-probe-dry e nexus-releases | Sonda de instalação e distribuição de binários. Sem superfície de produto a adaptar. |

## Onde estão as provas

- [Relatórios do Nexus](nexus). Imagens em .tempmediaStorage/iapro-design. SHA base 481175a7f15099187ee0b5ff9676bfe37926c50f na release/v1.0.0 com alterações locais. O E2E isolado utilizou dados sintéticos.
- [Relatórios das demais superfícies](evidencias). Capturas e logs integrais em /tmp/iapro-design-qa/locais e /tmp/iapro-design-qa/remotos.
- No Nexus, a rodada inicial detectou alvos abaixo de 44 px e heading ausente na visão geral sem decisões. As correções foram testadas em janelas estreitas e nos limites 820/821. Os ajustes corrigem apresentação e acessibilidade de funções existentes. A Skill e seu teste são ferramentas internas, sem anúncio de produto.
- O [teste completo de navegador do Radar](evidencias/radar-browser.txt) passou junto com os 299 testes unitários e a verificação da documentação. A fixture agora usa um relógio único para a coleta RSS, espera a confirmação da origem e confirma a ação de exportação PNG.

## Skill e ativação

A sincronização seletiva alcançou 24 destinos, incluindo o pacote do catálogo.
A segunda execução produziu 24 resultados sem alteração. Cópias anteriores e
relatório de sincronização ficam no backup privado iapro-design-20261226.
Os validadores Agent Skills e Codex passaram. Passaram 26 testes Node, três
testes de adoção e 36 capturas em seis cenários, incluindo rolagem local,
recorte de texto, falta de nome acessível e comparação de baseline.

| Cliente | Resultado |
|---|---|
| Codex | Pedido de revisão selecionou a Skill e abriu SKILL.md e DESIGN.md. Controle negativo Go concluiu sem usar a Skill. |
| Antigravity | Selecionou a Skill espontaneamente e concluiu a leitura da Skill e do DESIGN.md em sessão de teste com permissões de leitura. |
| Claude Code | Em perfil autenticado, selecionou a Skill espontaneamente, abriu SKILL.md e DESIGN.md e concluiu a revisão. |
| Muse Code | Formato e raiz de descoberta compatíveis. O instalador oficial não resolveu o domínio lookaside.facebook.com. A nova tentativa em 27/12 também expirou na resolução DNS. |
| Maestro | O roteador isolado selecionou a Skill nos três pedidos de UI e ignorou o pedido Go. Na instalação real, o catálogo compartilhado ainda falha em um contrato V2 preexistente de banner-design. |

O estado visual é local. Os commits concorrentes da release avançaram durante
o trabalho. O SHA das capturas permanece o SHA base registrado acima.

## Resultado final do gate Nexus

[make web-verify](nexus/gate-web.md) passou nos 10 gates em cópia local,
incluindo lint, TypeScript, Vitest e build. Dois testes em edição precisavam
acompanhar o contrato atual. O teste de Chat passou a verificar os controles
enviados na criação de uma sessão. O teste de HUD passou a importar o tipo
CapacityStatus. Os 23 testes focados de Chat, HUD e Overview também passaram.


## Electron Calango

O teste [visual-iapro.spec.ts](contratos/calango/visual-iapro.spec.ts) rodou no
Calango b6f828a em cópia isolada com a proposta de teclado aplicada, Electron
real sob Xvfb, daemon local, conta de teste e dados descartáveis. Verificou o
fluxo de criação de agente e a largura do documento em 1024, 1200 e 1440 px.
As imagens em .tempmediaStorage/iapro-design/calango-electron têm
[hashes registrados](evidencias/calango-electron.sha256).

Para reproduzir na cópia local, coloque o teste em apps/desktop/e2e e use
o build desktop do próprio projeto. Execute
`npm run desktop:e2e:headless -- visual-iapro.spec.ts` em ambiente com Xvfb.
O teste usa a fixture app.ts do Calango.

A [evidência de ativação](evidencias/ativacao-20261227.json) registra os
arquivos abertos pelo Claude Code e pelo Antigravity.

## Propostas nas revisões atuais dos repositórios

| Projeto e revisão base | Proposta local | Evidência |
|---|---|---|
| Orquestrador-Maestro `3549faa52ee071e2c7595c6826b47b17c1e01115` | [Patch de adoção do site](contratos/Orquestrador-Maestro/site/adocao.patch), aplicado na worktree /projetos/iapro-design/Orquestrador-Maestro-main. Inclui contrato, tokens, ativação a partir da raiz, ajuste de contraste e nome de marca legível a 320 px. | Build, quatro testes de rotas, paridade do roteador, validação pública e [12 capturas do início e simulador](evidencias/maestro-main.json) em seis larguras. Sem violações Axe, erro de execução ou overflow no fluxo verificado. |
| Calango `e778049bef3b3da5642e7e066c83c08463b87507` | [Patch de adoção Calango](contratos/calango/adocao.patch), aplicado na worktree /projetos/iapro-design/Calango-develop. Mantém o conteúdo de design.md, registra tokens verificados e reorganiza a demonstração do terminal para evitar rolagem horizontal. | Build Desktop e Web, auditoria Electron de 12 telas em dois temas, seis larguras na [entrada Web](evidencias/calango-develop-calango.json) e seis no [site institucional](evidencias/calango-develop-institucional.json). [Hashes das capturas](evidencias/calango-develop.sha256). |

Os patches foram verificados com `git apply --check --reverse` sobre suas
worktrees. As imagens estão em .tempmediaStorage/iapro-design. Na rodada de validação, as duas worktrees estavam em HEAD destacado.
A entrega local acima colocou os mesmos patches em branches de trabalho. Para o Maestro, reproduza com `npm --prefix site run build`,
`npm --prefix site run check:router-parity` e o percurso da página inicial ao
simulador em 320, 390, 768, 1024, 1280 e 1440 px. Para Calango, use
`npm run desktop:build`, `npm run desktop:e2e -- visual-audit.spec.ts` e
`npm run web:build`. O endereço Web é exercitado com resposta sintética
de sessão inválida.

A issue Calango [#175](https://github.com/IAPro-Community/calango/issues/175)
está aberta com responsável, sem estado Ready confirmado para esta adoção.
A submissão da branch local continua sujeita ao fluxo da issue. No Maestro, a proposta
fica separada do checkout que contém alterações de runtime em andamento.
A resolução do domínio oficial de download do Muse voltou a expirar após
10 segundos.

## Reprodução das superfícies em navegador

O [verificador das superfícies](revisar-superficies.mjs) usa Playwright e
Axe instalados em web/. Use Node.js 24, Chrome local e Chromium do
Playwright para as extensões. Os clones precisam usar os mesmos nomes do
inventário. Compile AIOffice com `npm run build:office` e chat-maestro
com `npm run build` nos respectivos clones. O Radar usa SQLite em
memória e coleta externa desativada.

```sh
node DEV/validation/iapro-design/revisar-superficies.mjs \
  /projetos/iapro-design .tempmediaStorage/iapro-design/reproducao
```

Selecione grupos opcionais após o diretório de saída, dentre `sites`,
`radar`, `office`, `extension` e `chat`. Use
`PLAYWRIGHT_EXECUTABLE_PATH` para indicar o Chrome e
`EXTENSION_CHROMIUM` para indicar o Chromium de extensões quando seus
caminhos divergem. O verificador grava PNG e JSON em seis tamanhos e
falha quando uma superfície não abre, a página lança erro, surge
transbordamento horizontal ou o Axe aponta violações. Abra as capturas
para verificar a hierarquia e os estados. Para as jornadas do Radar,
rode também `npm run test:browser` no clone.

Na rodada de 27/12 o verificador registrou **60 capturas** de dez superfícies,
sem falhas, transbordamento horizontal ou violações Axe. Na inspeção a 320 px,
o controle de áudio do orquestrador-site cobria parte do título. No mobile,
ele passou para o fluxo da primeira seção. O verificador agora mede a
interseção do controle com o título. As seis larguras do site passaram
novamente. As capturas estão em .tempmediaStorage/iapro-design/reproducao.
O navegador não aciona a reprodução de áudio durante a auditoria.

O Nexus também passou no E2E de design na revisão base
`4220a618b6c687485246983f8635f075e4ca305c` com o patch local de frontend.
Foram [24 capturas sem falhas](nexus/release-4220a618.json), incluindo as
variações de idioma, tema e escala. Os arquivos estão em
.tempmediaStorage/iapro-design/release-4220a618, com hashes no relatório.

A verificação da revisão base 4220a618 inclui 1.792 testes Vitest e 27 testes
Node aprovados. O [resumo dos gates](nexus/release-4220a618-gates.md) também
registra lint, estilos, build e os limites de proveniência.
