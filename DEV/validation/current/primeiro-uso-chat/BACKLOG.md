# Backlog priorizado (pós-diagnóstico 15/12/2026)

| Ordem | ID | Prio | Status | Descrição | Esforço | Reversão |
|---|---|---|---|---|---|---|
| 1 | F-01 | P1 | implementada | rota chat em validProjectSurfaces | S | revert do hunk em routes.ts |
| 2 | F-02 | P1 | implementada | Welcome/guia no ProjectHub (1x/instalação) | S | remover HubWelcomeMount / botão |
| 3 | F-03 | P1 | implementada | dica acionável no erro SAFE/sem recurso | S | remover errorHint |
| 4 | F-04 | P1 | implementada | `active_run` + reattach após reload | S/M | remover campo/efeito |
| 5 | F-05 | P1 | implementada | proposta de equipe no chat + aprovação/recusa + Mission via Conductor + tracker | M | remover handler/rota/cartão; dados em nexus_settings ficam inertes |
| 6 | F-06/07/08 | P2 | implementadas | foco, limpeza de retry, reattach no 409 | S | hunks em ChatSurface |
| 7 | F-09 | P2 | implementada | CTA "Abrir Chat" no Overview + guia no Hub | S | hunk |
| 8 | F-10/11 | P2 | implementadas | anúncio/tour/i18n da colaboração | S | featureAnnouncements + steps |
| 9 | F-12 | — | diagnosticada | comparação executada com Pi Desktop (falta binário/distribuição Linux) | S (com binário) | n/a |
| 10 | F-13 | P2 | diagnosticada | chat sem projeto (pergunta antes de escolher pasta) | M | decisão de escopo: requer backend sem project scope |
| 11 | F-14 | P2 | diagnosticada | execução real E2E A→B→síntese com provider simulado no binário (script fake CLI) | M | requer contrato de provider simulado |
| 12 | F-15 | P2 | diagnosticada | validação com 5 iniciantes por versão + E2E visual no SHA publicado | L | externo/owner |
| 13 | F-16 | — | owner | risco 3 (distribuição/waivers) | — | decisão do owner |
