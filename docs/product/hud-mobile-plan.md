# HUD no celular: plano

**Estado:** as quatro etapas estão implementadas; falta conferir em aparelhos reais.

## O que muda em relação ao computador

No computador, o HUD flutua sobre os outros programas. No celular isso não é possível: um site instalado (PWA) não desenha por cima de outros aplicativos nem roda em segundo plano. O HUD do celular tem, então, três partes:

| Parte | Onde aparece | Papel |
| --- | --- | --- |
| Aviso | Tela bloqueada e central de notificações | Diz quem terminou ou perguntou |
| Contador | Ícone do Nexus na tela inicial | Diz quantos esperam você |
| Resumo | Primeira tela ao abrir | Mostra tudo e deixa responder |

A base existe: avisos por push, a lista de agentes do celular com resposta rápida, e o mesmo estado que o HUD do computador lê (`GET /api/v1/hud`).

## Etapa 1: o toque leva ao lugar certo

Só os agentes abertos no Nexus avisam (decisão de 26/12/2026). Todos eles têm um projeto, então o aviso leva ao terminal exato, inclusive o de um agente digitado em um terminal de projeto. A lista não mostra agentes abertos em outros programas.

Pronto quando: tocar no aviso abre o terminal certo com o app fechado, em segundo plano e aberto, em iPhone e Android.

## Etapa 2: contador no ícone

- O aviso atualiza o número de agentes que esperam você (Badging API).
- Abrir o app corrige o número. Uma resposta no computador também, na hora se o app estiver aberto; com ele fechado, no próximo aviso ou ao abrir.
- "Terminou" não entra na conta: o número é só de quem precisa de você.

Limites: o iPhone (16.4 ou mais novo) só mostra o número com o Nexus instalado na tela inicial. O Chrome do Android não oferece o número; ali resta o ponto que o sistema põe no ícone. No Nexus Connect, que é outro aplicativo, falta ler o campo `waiting` do aviso.

## Etapa 3: resumo no topo

O alto da lista de agentes, só com o que foi aberto no Nexus, nesta ordem:

1. Quem espera você vem na primeira seção da lista, com a resposta ali mesmo quando ela é segura (sim/não ou opções). Ela inclui os agentes digitados em um terminal do Nexus, que antes contavam no ícone mas não apareciam. Missões que precisam de você têm uma linha própria.
2. Quem terminou desde a última visita, por até 24 horas, até você abrir ou dispensar neste aparelho. Some também se o agente voltar a trabalhar.
3. A conta mais perto do limite, só entre as que têm agente aberto e com menos de 25% restantes.

Sem nada disso, a faixa some e o título diz "Ninguém espera sua resposta". Ela não usa o NEX: a arte dele no celular depende da aprovação do pacote HUD e site.

Limite: o Nexus guarda quem terminou na memória; reiniciá-lo apaga essa lista.

## Etapa 4: responder pelo aviso

- Android: botões "Sim" e "Não" no próprio aviso; tocar no texto abre o terminal. O Chrome só aceita dois botões.
- iPhone: só "Abrir", porque o Safari não oferece botões em avisos web.
- Só para perguntas em que o Nexus conhece a resposta exata, com o aparelho pareado como controlador. O servidor recusa resposta repetida ou atrasada.
- Desligado por padrão, com escolha por aparelho: quem pegar o celular bloqueado poderia responder.
- Ligar mostra também a pergunta. Sem botões: aprovações, perguntas que não cabem inteiras no aviso e as que não dizem o que seria aprovado ("Do you want to proceed?").
- O aviso some só quando o computador aceita a resposta. Se não der, ele diz isso e o toque abre o terminal.

Limite: não vale para avisos recebidos pelo Nexus Connect, que é outro aplicativo e não tem sessão no Nexus para responder.

## Fora do plano

- Janela flutuante, widget e Live Activity: exigem um aplicativo nativo.
- Aprovar comandos sem mostrar o que será executado.

## Ordem sugerida

Etapa 1 primeiro: sem ela, o aviso não leva ao agente. Depois 2 e 3, que são só leitura. A 4 por último, porque envolve segurança.

## Decisões que faltam

1. Os avisos de fim devem ter uma escolha separada por aparelho? Hoje a escolha vale para o Nexus inteiro.
