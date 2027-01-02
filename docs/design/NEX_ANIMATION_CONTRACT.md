# NEX — contrato de animação v2

**Vale para:** a janela nativa do Nex no Desktop, identidade `NEX-ID-v2`.
**Documento-mãe:** [contrato visual](NEX_32BIT_VISUAL_CONTRACT.md). Este contrato
não certifica binários nem plataformas.

## Como o movimento é feito

O modelo 3D aprovado foi desenhado antes, em ângulos fixos, e virou o atlas
`web/public/nex/v2/`. Em tela, o Canvas 2D monta as peças: cabeça, tronco, duas
aletas, **quatro** módulos e o anel. Não há 3D ao vivo.

| Parte | Arquivo em `web/src/nex-v2/motion/` |
| --- | --- |
| O que fazer agora: estado, gesto e rosto | `nexBrain.ts` |
| Poses e gestos | `nexActs.ts`, `nexPose.ts` |
| Rosto de LED no visor | `nexFace.ts` |
| Desenho, módulos e partículas | `nexPainter.ts`, `nexModules.ts`, `nexParticles.ts` |
| Ritmo de quadros | `nexMotionClock.ts` |
| Fatos vindos do Nexus | `nexFacts.ts` |

## Regras

1. A anatomia não muda em nenhum quadro: duas aletas, dois acoplamentos, um
   núcleo e quatro módulos. A expressão aparece só no visor.
2. O movimento acontece dentro do canvas. O elemento da página não recebe
   transformação.
3. Estado, gesto e rosto são coisas separadas. Só `critical` e `offline`
   interrompem brincadeiras; com agente trabalhando, o Nex continua respondendo ao
   mouse.
4. Cada fato gera no máximo uma reação. A primeira leitura serve de referência e
   não gera reação.
5. "Terminou o turno" nunca é mostrado como sucesso.

## Estados

| Estado | Origem | O que se vê |
| --- | --- | --- |
| `idle` | Nada pendente | Respira, olha em volta e faz gestos de vez em quando; dorme depois de 8 minutos sozinho |
| `working` | Agente ou missão em execução | Rosto concentrado, sem indicar progresso |
| `attention` | Sessão ou missão aberta no Nexus espera a pessoa | Rosto de pergunta e balão com "Abrir sessão" |
| `critical` | Falha ou alerta crítico | Rosto de erro, sem flashes |
| `offline` | Sem ligação com o Nexus | Parado e sem cor |

Carinho, cutucão, tontura, ser carregado e passeio são respostas à pessoa ou
brincadeiras. Não informam nada sobre o trabalho.

## Ritmo e consumo

| Situação | Quadros por segundo |
| --- | --- |
| Dormindo | 8 |
| Parado ou trabalhando | 15 |
| Gesto espontâneo | 30 |
| A pessoa mexe com ele, ou ele passeia | até 60 |
| Janela oculta, offline ou movimento reduzido | nenhum quadro contínuo |

Parado, não pode gastar mais CPU que a versão anterior. Para comparar duas
versões: `node web/scripts/measure-nex-idle.mjs`, com `NEXUS_E2E_BINARY`.

## Movimento reduzido

A opção do Nex e `prefers-reduced-motion` mostram uma pose parada com o rosto
certo. Também desligam gestos, partículas, reação ao mouse e passeio. A informação
continua no texto.

## Janela

- Aviso nunca pega o foco do teclado.
- O passeio move a janela pela borda do monitor e volta. O lugar escolhido pela
  pessoa não é alterado.
- Ao mudar de tamanho, a janela mantém o Nex no mesmo ponto da tela.

## Conferência

1. `node scripts/verify-nex-visual.mjs` e `node scripts/verify-nex-identity-lock.mjs`.
2. `npm --prefix web run test` (pasta `src/nex-v2`).
3. `web/scripts/e2e-nex-v2-lab.mjs` toca e captura cada gesto; as imagens precisam
   ser olhadas por uma pessoa.
4. Janela real em Windows, macOS, X11 e Wayland, em 100%, 125% e 150%. O que não
   foi executado fica registrado como `NOT_RUN`.
