# HUD no celular: plano

**Estado:** plano para aprovação. Nada daqui está implementado.

## O que muda em relação ao computador

No computador, o HUD flutua sobre os outros programas. No celular isso não é possível: um site instalado (PWA) não desenha por cima de outros aplicativos nem roda em segundo plano. O HUD do celular tem, então, três partes:

| Parte | Onde aparece | Papel |
| --- | --- | --- |
| Aviso | Tela bloqueada e central de notificações | Diz quem terminou ou perguntou |
| Contador | Ícone do Nexus na tela inicial | Diz quantos esperam você |
| Resumo | Primeira tela ao abrir | Mostra tudo e deixa responder |

A base existe: avisos por push, a lista de agentes do celular com resposta rápida, e o mesmo estado que o HUD do computador lê (`GET /api/v1/hud`).

## Etapa 1: o toque leva ao lugar certo

Hoje, tocar no aviso de um agente aberto com `nexus claude` fora de um projeto abre a lista de agentes, e ele não está nela.

- Mostrar esses agentes na lista, no grupo "Fora de projetos".
- O aviso abre o terminal dele.

Pronto quando: tocar no aviso abre o terminal certo com o app fechado, em segundo plano e aberto, em iPhone e Android.

## Etapa 2: contador no ícone

- O aviso atualiza o número de agentes que esperam você (Badging API).
- Abrir o app ou responder no computador corrige o número.
- "Terminou" não entra na conta: o número é só de quem precisa de você.

Limite: o iPhone só mostra o número com o Nexus instalado na tela inicial. Navegadores sem suporte ficam sem ele, sem erro.

## Etapa 3: resumo no topo

Uma faixa no alto da lista de agentes, com até três linhas:

1. Quem espera você, com a resposta ali mesmo quando ela for segura (sim/não ou opções).
2. Quem terminou desde a última visita, até você abrir ou dispensar.
3. A conta mais perto do limite, só quando estiver baixa.

Sem nada disso, a faixa mostra uma linha: "Ninguém espera você". Ela não usa o NEX: a arte dele no celular depende da aprovação do pacote HUD e site.

## Etapa 4: responder pelo aviso

- Android: botões "Sim", "Não" e "Abrir" no próprio aviso.
- iPhone: só "Abrir", porque o Safari não oferece botões em avisos web.
- Só para perguntas em que o Nexus conhece a resposta exata, com o aparelho pareado como controlador. O servidor recusa resposta repetida ou atrasada.
- Desligado por padrão, com escolha por aparelho: quem pegar o celular bloqueado poderia responder.

## Fora do plano

- Janela flutuante, widget e Live Activity: exigem um aplicativo nativo.
- Aprovar comandos sem mostrar o que será executado.

## Ordem sugerida

Etapa 1 primeiro: sem ela, o aviso não leva ao agente. Depois 2 e 3, que são só leitura. A 4 por último, porque envolve segurança.

## Decisões que faltam

1. A etapa 4 vale o risco de responder com a tela bloqueada, ou basta "Abrir"?
2. Os avisos de fim devem ter uma escolha separada por aparelho? Hoje a escolha vale para o Nexus inteiro.
