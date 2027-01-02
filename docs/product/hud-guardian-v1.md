# Nex no Desktop

O Nex é o companheiro do Nexus na área de trabalho. Existe só como janela nativa
(`nexus-hud`): não aparece no navegador, no celular nem no site público. O Guardian
anterior e o widget da página foram removidos em 31/12/2026.

## O que ele faz

- Fica na tela, acima das outras janelas, e reage ao que acontece no Nexus.
- Avisa quando uma sessão **aberta no Nexus** espera resposta e abre essa sessão
  pelo balão. Não aprova nada.
- Um clique abre o cartão: perguntar, "Precisa de mim?", retomar, novo agente e
  abrir o painel. O botão direito abre o menu.
- O painel tem três abas: **Agora**, **Conversa** e **Ferramentas**.
- Conversa sozinho com frases prontas em português, inglês e espanhol, sem usar
  modelo e sem custo.
- Passeia pela borda do monitor a cada 10 a 20 minutos e volta.

## O que dá para ajustar

| Ajuste | Padrão |
| --- | --- |
| Conversa | Tagarela: até uma fala espontânea a cada 4 minutos |
| Horário de silêncio | 22h às 8h |
| Passeio | Ligado |
| Presença | Fica na tela |

"Sossega por 1 hora", Não perturbe e movimento reduzido também valem. Para desligar
o Nex, inicie o Nexus com `NEXUS_FEATURE_NEX_V2=false`.

## Limites por sistema

| Sistema | Situação |
| --- | --- |
| Linux X11 | Posição, passeio e arraste disponíveis |
| Linux Wayland | Usa o XWayland, quando existe, para ter os mesmos recursos. Sem ele, não passeia e os Ajustes explicam o motivo |
| Windows e macOS | Código presente, **não verificado visualmente** |

A área transparente da janela ainda recebe cliques no Linux.

## Onde está o código

- `cmd/nexus-hud/`: janela, avisos e passeio.
- `internal/desktop/nex_v2_*.go`: posição, preferências e trajeto.
- `web/src/nex-v2/`: página, painel, falas e animação.

O Nex lê `GET /api/v1/hud`. Não consulta provedores nem calcula custo. Veja o
[contrato de animação](../design/NEX_ANIMATION_CONTRACT.md) e o
[contrato visual](../design/NEX_32BIT_VISUAL_CONTRACT.md).
