---
name: IAPro Nexus
description: Workspace de desenvolvimento web, desktop e PWA
colors:
  background: "#141414"
  surface: "#292929"
  text: "#f5f5f5"
  muted: "#adadad"
  accent: "#2879b8"
  accentText: "#62b5f5"
  success: "#6ccb8a"
  warning: "#fce100"
  danger: "#ff9090"
typography:
  body: {fontFamily: "Segoe UI Variable Text", fontSize: 1rem, lineHeight: 1.5}
  title: {fontFamily: "Segoe UI Variable Text", fontSize: 1.429rem, lineHeight: 1.25}
  code: {fontFamily: "JetBrains Mono", fontSize: 1rem}
spacing: {unit: 4px, related: 8px, group: 12px, section: 16px, panel: 24px, outer: 28px}
rounded: {xs: 2px, sm: 4px, md: 6px, lg: 8px, xl: 12px, full: 999px}
elevation: {low: "0 1px 2px rgb(0 0 0 / 0.24)", modal: "0 24px 70px rgb(0 0 0 / 0.45)"}
grid: {rail: 224px, hubColumns: "minmax(0, 1fr)", hubForm: 580px}
components: {topbar: 46px, projectNav: 38px, taskbar: 38px, target: 32px, touch: 44px}
breakpoints: {compactMax: 820px, compactLandscapeHeight: 500px, laptopMin: 821px}
---

# IAPro Nexus

Para quem desenvolve com vários terminais e agentes simultâneos, a prioridade é reconhecer o projeto ativo, retomar tarefas e distinguir estados observados. [Fluent 2](https://fluent2.microsoft.design/layout) orienta a hierarquia de comandos e o ritmo espacial já adotado no [Nexus Design System](web/src/design-system/README.md). A referência visual preserva os componentes React existentes, os presets e as preferências do usuário.

## Decisões de interface

- Use os [tokens de fundação](web/src/app/workspace-styles/01-foundation.css) e [aliases SCSS](web/src/styles/_tokens.scss). Os valores YAML descrevem a base. Em execução, `--nx-bg`, `--nx-surface`, `--nx-text`, `--nx-accent-text`, `--nx-focus` e os demais papéis vêm do preset. Não copie valores para componentes. Confira todos os `THEME_PRESETS`, incluindo alto contraste.
- Agrupe ações relacionadas em intervalos menores que os intervalos entre seções. Preserve margens e alinhamento de títulos, dados e ações. Use `--nx-spacing-*` e sombras `--nx-shadow-*`. A [escala tipográfica](web/src/styles/_typography.scss) parte de 1rem a 14px por padrão. Respeite zoom e escala do usuário. Reserve a família mono para código e dados.
- No Hub, mantenha o formulário em coluna fluida e a ação principal acessível em janelas baixas. Na visão geral, mostre o título principal mesmo sem decisões. Para dados densos, alinhe cabeçalhos, linhas e ações como nas [tabelas Carbon](https://carbondesignsystem.com/components/data-table/usage/). Mantenha rolagem horizontal somente em regiões intencionais e alcançáveis.
- Adapte o número de painéis à [janela disponível](https://developer.android.com/develop/ui/compose/layouts/adaptive/use-window-size-classes). Use a [consulta compartilhada](web/src/shared/useCompactViewport.ts) para o modo compacto e os [mixins](web/src/styles/_mixins.scss) para estilos. Preserve alvos de 44px no toque, inclusive no tablet, a navegação e as ações recolhidas. Respeite [áreas seguras](https://developer.apple.com/design/human-interface-guidelines/layout) com `--nx-safe-*`.
- Cubra repouso, hover, pressionado, selecionado, foco visível, indisponível, carregando, vazio, erro e recuperação conforme a função. Preserve teclado, redução de movimento e textos PT-BR/EN/ES. Evite inferir sucesso pela cor ou pela animação. Mantenha a marca, o terminal e a identidade NEX sob seus contratos próprios.

## Validação

Leia `AGENTS.md` e os padrões de engenharia. Reutilize a primitiva do Nexus antes de recorrer ao Radix. Rode `npm --prefix web run test:e2e:design-review` após o build, o E2E da superfície, `npm --prefix web run test:e2e:composer-themes` e `make web-verify`. Revise capturas reais a 320, 390, 768, 1024, 1280 e 1440px, limites de 820/821px e ampliação de 200%. Verifique foco, contraste, recortes, leitura e ações. Registre desvios e repita após a correção.

```yaml iapro-check
checks:
  - {file: web/src/app/workspace-styles/01-foundation.css, token: colors.surface, pattern: '--nx-surface: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: colors.text, pattern: '--nx-text: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: colors.accent, pattern: '--nx-accent: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: spacing.unit, pattern: '--nx-spacing-1: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: rounded.md, pattern: '--nx-radius: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: elevation.low, pattern: '--nx-elevation-1: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: grid.rail, pattern: '--nx-rail: {value};'}
  - {file: web/src/app/workspace-styles/01-foundation.css, token: components.topbar, pattern: '--nx-topbar: {value};'}
  - {file: web/src/app/workspace-styles/06-responsive-core.css, token: components.touch, pattern: '--nx-touch-min: {value};'}
  - {file: web/src/styles/_typography.scss, token: typography.body.fontSize, pattern: '--nx-font-size-base: {value};'}
  - {file: web/src/shared/useCompactViewport.ts, token: breakpoints.compactMax, pattern: '(max-width: {value})'}
  - {file: web/src/styles/_mixins.scss, token: breakpoints.compactMax, pattern: '(max-width: {value})'}
  - {file: web/src/features/projects/ProjectHub.module.scss, token: grid.hubColumns, pattern: 'grid-template-columns: {value};'}
```
