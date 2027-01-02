---
name: Documentação Orquestrador Maestro
colors:
  docs: {primary: "#d7a13a", text: "#f4f7fa"}
  marketing: {bg: "#03070d", panel: "#081521", text: "#f4f1e8", muted: "#9badbb", accent: "#d6a746"}
typography:
  heading: {fontFamily: "Georgia, ui-serif, serif"}
  code: {fontFamily: "ui-monospace, SFMono-Regular, Consolas, monospace"}
spacing: {actionGap: 10px, heroGap: 74px}
grid: {contentMax: 1220px, hero: "minmax(0,1.05fr) minmax(420px,.95fr)"}
rounded: {action: 10px}
elevation: {primaryAction: "0 12px 32px rgba(214,167,70,.16)"}
components: {actionMin: 48px}
breakpoints: {heroLayout: 1080px, simulatorStack: 820px, actionStack: 560px, narrowBrand: 360px}
---
# Site de documentação do Maestro

Apple HIG orienta a leitura, a hierarquia tipográfica e a navegação consistente.
O site usa Docusaurus e Infima. Use as variáveis Infima da folha local para marca
e superfícies. Preserve a largura de leitura, o menu mobile, o link de salto e
a ordem de foco. O contrato do terminal está em docs/product/DESIGN.md. Estas regras se aplicam à pasta site do Maestro.

Rode o build do site, os testes de rotas e de paridade. Navegue da entrada à
documentação em 320, 390, 768, 1024, 1280 e 1440 px. Confira teclado, contraste
e temas disponíveis nas capturas.

```yaml iapro-check
checks:
  - {file: src/css/custom.css, token: colors.docs.primary, pattern: '--ifm-color-primary:{value};'}
  - {file: src/css/custom.css, token: colors.docs.text, pattern: '--ifm-font-color-base:{value};'}
  - {file: src/css/custom.css, token: colors.marketing.bg, pattern: '--v2-ink:{value};'}
  - {file: src/css/custom.css, token: colors.marketing.muted, pattern: '--v2-muted:{value};'}
  - {file: src/css/custom.css, token: grid.hero, pattern: 'grid-template-columns:{value};'}
  - {file: src/css/custom.css, token: components.actionMin, pattern: 'min-height:{value};'}
  - {file: src/css/custom.css, token: elevation.primaryAction, pattern: 'box-shadow:{value};'}
  - {file: src/css/custom.css, token: breakpoints.narrowBrand, pattern: '@media (max-width:{value})'}
```
