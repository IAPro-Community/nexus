---
name: Calango
colors: {brand: "#FDD838", day: "#FFFBEF", night: "#17130D", nightCard: "#241D14", action: "#42912E"}
typography:
  heading: {fontFamily: Bricolage Grotesque}
  body: {fontFamily: Instrument Sans}
  code: {fontFamily: JetBrains Mono}
rounded: {small: 8px, medium: 14px, large: 22px}
elevation: {paper: "0 1px 0 rgba(74,42,21,.08), 0 6px 14px -6px rgba(74,42,21,.25)"}
motion: {fast: 160ms, base: 320ms, slow: 640ms}
---

# design.md — Contrato obrigatório de interface Calango

Aplica-se a qualquer mudança de UI/UX no Web, Electron, Flutter, catálogo ou site. Leia antes de criar ou modificar telas. Este documento é um contrato de adoção, não um novo Design System. Vinculado à issue #175 e ao ADR 0025.

## Fontes oficiais e precedência

- Primitivos: [packages/tokens/tokens.json](packages/tokens/tokens.json), gerados pelo script existente; nunca editar saída gerada à mão.
- Semântica, temas e componentes: [packages/ui](packages/ui), [theme.css](packages/ui/src/styles/theme.css), [ADR 0025](DEV/ADR/0025-ui-kit-desktop.md).
- Modelagem: [Design System V1](DEV/DESIGN_SYSTEM_V1.md), [manifesto Figma](packages/tokens/figma-manifest.json), [Figma oficial](https://www.figma.com/design/vnna5rthWR8aXWBRYo85Tb), [FigJam](https://www.figma.com/board/1Ndfzz7qgPHxLFbA9iEDr6).
- Marca: [BRAND](DEV/BRAND/BRAND.md); catálogo e procedimento: [STYLEGUIDE](DEV/STYLEGUIDE.md).
- Contratos de dados e idiomas: [OpenAPI](api/openapi.yaml), [i18n](packages/i18n/messages.json).

### Referência normativa de produto (confirmada pelo PO em 30/11/2026)

- [Design System — 0:1](https://www.figma.com/design/vnna5rthWR8aXWBRYo85Tb?node-id=0-1): fundações e componentes.
- [Desktop — 6:2](https://www.figma.com/design/vnna5rthWR8aXWBRYo85Tb?node-id=6-2): produto Electron e referência de adaptação Web.
- [Mobile — 6:3](https://www.figma.com/design/vnna5rthWR8aXWBRYo85Tb?node-id=6-3): produto Flutter.

As referências externas são conceituais; não autorizam redesign. Consulte a [matriz de rastreabilidade visual](DEV/DESIGN_TRACEABILITY.md). Para toda tela nova ou alterada, identifique o node-id do frame no PR; se não houver frame, registre proposta e obtenha validação de produto antes de consolidar a nova interface.

Se o Figma não estiver acessível, usar o manifesto versionado e o catálogo local; registrar lacunas sem inventar aceite visual.

Em divergência, preservar o contrato funcional e a implementação compartilhada aprovada. Registrar discrepância com Figma e corrigir a fonte apropriada mediante revisão; não inventar uma terceira versão.

## Reutilização obrigatória

1. Procure componente/variante no catálogo antes de construir: Button, Badge, NodePill, NavItem, ApprovalCard, StatCard, PageHeader, Card, Field, Input, Select, Textarea e cn. Dentro do desktop use o alias @ conforme ADR 0025.
2. Web e Electron consomem @calango/ui em packages/ui; o alias @ do desktop reexporta o pacote.
   O tema canônico `@calango/ui/styles/theme.css` importa os tokens CSS gerados, então cada
   consumidor importa somente o tema e não repete a importação dos tokens no entrypoint.
   Não copiar arquivos para um segundo kit. Flutter consome packages/theme-flutter e tokens
   gerados; não transcrever CSS ou valores à mão.
3. Componentes são independentes de IPC, HTTP, SDK e regras de negócio. Adapters/containers de tela traduzem dados e ações para props; não colocar credenciais ou política de autorização no componente.
4. Nova variante/componente somente se os existentes forem insuficientes: justificar, adicionar ao catálogo em ambos os temas, testar e reutilizar. Usar padrões shadcn/ui, Tailwind 4, cva, cn e as dependências já aprovadas. Não instalar outro framework de UI nem aplicar reset global sem ADR.
5. Usar tokens semânticos --cl-* sobre --calango-*; evitar hex/RGB, cor arbitrária, tipografia, espaçamento, raio ou sombra hardcoded em telas. Ajuste semântico na fonte única quando faltar token. Preservar cascade layer legacy abaixo de utilities enquanto necessário.
6. Usar fontes oficiais bundled: Bricolage Grotesque (títulos), Instrument Sans (corpo), JetBrains Mono (código e dados). Logo e assets oficiais; sem CDN de fontes, logotipo inventado ou mudança de marca.
7. Temas dark, solar light e preferência do sistema; manter data-theme e evitar flash. Não duplicar estilos por tema. Motion discreto com prefers-reduced-motion. Usar ícones do padrão do repositório; rótulo acessível para ações sem texto.

## Experiência de produto

- Aplicação de trabalho, não landing page: hierarquia clara, densidade moderada, conteúdo em primeiro plano; sem excesso de cards, gradients, blur, sombras, decoração ou texto promocional.
- Navegação consistente com D1/D2/D3/D4/D5/D6. Web MVP prioriza primeira execução e rotina Planejar meu dia; sem expor módulos incompletos. Mobile adapta layout, não reduz tela desktop.
- Estados explícitos loading, vazio, erro, indisponível, reconexão, sucesso, cancelamento e desabilitado; sem spinner infinito; permitir recuperação segura. Não inventar quotas, custos, estados ou dados reais.
- Aprovação mostra ação exata, alvo, argumentos sanitizados, digest e decisão/recibo distintos; ações destrutivas com confirmação e feedback; nunca apresentar decisão como execução concluída.
- Texto de UI somente pelo catálogo i18n (pt-BR, en, es), incluindo estados e erros. Layout deve tolerar traduções longas.
- WCAG 2.2 AA como alvo mínimo: contraste 4,5:1 para texto normal, 3:1 para texto grande/controles/foco quando aplicável; teclado, ordem de foco, semântica, labels, aria-live para estados, redução de movimento e alvo de toque adequado. Cor nunca é único indicador.
- Testar viewport 390px, 768px e 1440px, zoom 200% e ambos os temas; sem overflow horizontal involuntário nem foco oculto. A área de scroll deve ser previsível.

## Gate obrigatório para PR com UI

- [ ] Referenciar issue e tela/componente Figma; explicar qualquer desvio.
- [ ] Registrar na issue/PR o frame e node-id consultados, componentes/tokens/i18n reutilizados, divergências aprovadas e estados/viewports verificados. Seguir a [matriz de rastreabilidade](DEV/DESIGN_TRACEABILITY.md); se o Figma estiver inacessível, registrar a lacuna e manter o aceite visual pendente.
- [ ] Reusar kit/tokens/i18n; nenhuma duplicação de kit ou cor hardcoded.
- [ ] Testar estados, teclado, contraste, temas e layout responsivo.
- [ ] Atualizar catálogo quando houver componente/variante novo.
- [ ] Executar npm run contracts:check, npm run test:renderer -w apps/desktop, npm run quality e testes do cliente Web/Flutter afetado.
- [ ] Anexar screenshots reais do catálogo ou tela (dark/light e tamanhos relevantes), sem dados pessoais ou segredos. Usar o [processo de baseline](DEV/DESIGN_TRACEABILITY.md#regressão-visual); capturas não aprovadas são evidência, não referência normativa.
- [ ] Revisão técnica cruzada e gate humano conforme GOVERNANCE.md. Se ferramenta/ambiente impedir validação visual, registrar bloqueio: não declarar aceite #175.

Não modificar marca, contratos de segurança, tokens compartilhados ou governança para tornar um teste verde. Nenhum agente pode implementar interface fora deste contrato sem justificativa registrada e decisão do responsável.

## Adoção IAPro

Fluent 2 orienta a leitura de estados e a organização do desktop. Material 3
complementa a adaptação mobile. Este espelho serve à proposta local. Os caminhos
referem-se à raiz do Calango.

```yaml iapro-check
checks:
  - {file: packages/ui/package.json, contains: '"name": "@calango/ui"'}
  - {file: apps/desktop/design-profile.json, contains: '"themeDefault": "night"'}
  - {file: packages/tokens/tokens.json, token: colors.brand, pattern: '"postit": { "value": "{value}"'}
  - {file: packages/tokens/tokens.json, token: colors.night, pattern: '"night": { "value": "{value}"'}
  - {file: packages/tokens/tokens.json, token: typography.body.fontFamily, pattern: '"body": { "value": "{value}"'}
  - {file: packages/tokens/tokens.json, token: rounded.medium, pattern: '"md": { "value": "{value}"'}
  - {file: packages/tokens/tokens.json, token: elevation.paper, pattern: '"paper": { "value": "{value}"'}
  - {file: packages/tokens/tokens.json, token: motion.fast, pattern: '"fast": { "value": "{value}"'}
```
