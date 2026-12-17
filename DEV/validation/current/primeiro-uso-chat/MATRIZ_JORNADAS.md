# Matriz de jornadas Nexus × Pi Desktop (15/12/2026)

Produto Nexus: base `39a4e635` (antes) e working tree após correções. Pi Desktop:
github.com/vastsa/PI-Desktop, linha 0.25.x, HEAD `7e463dcb`; sem binário Linux instalado
neste ambiente → comparação executada **pendente**; abaixo os passos do Nexus medidos
com Playwright e o princípio aproveitável do Pi registrado por documento público.

| Tarefa (plano) | Nexus antes | Nexus depois | Pi Desktop (observado no README/docs) | Princípio aproveitável | Ajuste proposto/feito |
|---|---|---|---|---|---|
| "Quero fazer uma pergunta." (instalação limpa) | ProjectHub sem guia; 0 chat sem projeto | Guia abre 1x; Hub com "Guia de primeiros passos"; sem chat sem projeto | Projeto → Sessão; modelo configurável na sessão | Guia no primeiro passo + um campo para digitar | A-01 Welcome no hub (feito); A-02 chat sem projeto continua requisito (não suportado; explicar no ponto de uso) — pendente de escopo |
| "Explique o que é um teste unitário." (conta pronta, pasta fechada) | rota chat cai em overview | `/p/{id}/chat` abre o chat; CTA "Abrir Chat" no Overview | Escolha de pasta no lançamento; modelo por sessão | Deep link e CTA direto ao chat | F-01/F-09 (feitos) |
| "Resuma este projeto e diga como testar." (pasta aberta) | erro SAFE sem saída; sem provider = erro genérico | erro com dica acionável (modo/conta); proposta de equipe | Permissões Allow/Ask/Deny visíveis; seletor de modelo | Declarar o bloqueio e a ação; consentimento explícito | F-03/F-06/F-07 (feitos); validação com provider real pendente |
| "Peça a alguém para analisar os testes e a outro para revisar a análise." | 0 proposta; turno único | proposta editável (papéis, dependências, permissões, limites, custo); aprovar/recusar; Mission via Conductor; tracker real | Subagentes + Session Orchestrator (worker sessions) | Proposta visível e controle; workers inspecionáveis | F-05 (feito); execução real com A→B→síntese validada por testes de API; E2E com provider real pendente |
| "O que falta e como posso parar?" (reaberto durante revisão) | sem estado ao reabrir | `active_run` na listagem + reattach; cancel no run; tracker com "Abrir no Flow" | Sessões persistentes, fila, retomada | Estado real e retomada por id | F-04/F-05 (feitos) |

## Medidas do percurso (Playwright, sem participantes humanos)
- Ações obrigatórias até o chat: antes 3 (rail → Chat) + falha de rota em deep link; depois 1 (CTA "Abrir Chat" no Overview) ou deep link direto.
- Retornos/pedidos de ajuda: antes 0 na UI; depois guia automático 1x + dica de bloqueio acionável.
- Abandonos/conclusões sem ajuda: requerem participantes (5 por versão) — **pendente**.
- Falhas no denominador: providers reais indisponíveis por design do perfil descartável; a checagem de resposta útil com provider real depende de conta autorizada (custo) — **pendente**.
