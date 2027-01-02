# Nex: um companheiro só, vivo e útil no desktop

Status: aprovado pelo dono em 31/12/2026. Em implementação na `release/v1.0.0`.

## Contexto

Você quer um único Nex, que se comporte como um pet voltado ao desenvolvimento: presente na tela, reagindo ao que acontece no Nexus, conversando e dando vontade de usar. O HUD anterior deve sumir por completo.

**Suas decisões (31/12/2026)**

| Tema | Decisão |
| --- | --- |
| Iniciativa | Tagarela por padrão |
| HUD antigo da página | Apagar. O Nex existe só como janela nativa; navegador e celular ficam sem Nex |
| Visual | Mesmo robô, com refinamento também do desenho |
| Movimento | Passeia de vez em quando, com opção de desligar |

**O que a revisão encontrou**

| Achado | Onde | Efeito |
| --- | --- | --- |
| O Nex nasce fechado e some após 5 min sem uso | `HudMemoryMode` padrão `ondemand`; `cmd/nexus-hud/nex_v2_watcher.go` | Não há presença |
| Arrastar não é salvo; abrir o painel recalcula a posição antiga | `bindWindowEvents` em `nex_v2.go` não trata `WindowDidMove` | Ele volta ao canto |
| Aviso automático abre a janela com `Focus()` | `ensureOpenDirect` em `nex_v2.go` | Rouba o teclado de quem digita |
| `working` e `attention` escondem toda interação | `motion/nexBehaviorState.ts` | Com agente rodando, ele ignora clique e mouse |
| 4 gestos fixos a cada 4,2 s e um único olho achatado | `NexAvatarView.tsx`, `motion/nexEnvelope.ts` | Parece um GIF |
| Só comemora resposta de chat, nunca agente concluído | `resolvedSignal` em `NexPresenceApp.tsx` | Não reage ao trabalho real |
| Balão e aba Atenção não abrem a sessão que pede resposta | `NexNotificationBubble.tsx`, `NexAttentionTab.tsx` | Avisa, mas não resolve |
| HUD antigo ainda montado na página | `web/src/features/hud/` (cerca de 9,6 mil linhas), `NexusWorkspaceSession.tsx` | Duas linhas do produto |

**Referências.** Não localizei com certeza os produtos "Dot" e "Muse". Usei como parâmetro os [pets do Codex](https://engadget.com/2162796/openai-introduces-ai-generated-pets-for-its-codex-app), o [Petdex](https://github.com/crafter-station/petdex) e o [AgentPet](https://github.com/ntd4996/agentpet): flutuam sobre tudo e mostram se o agente está rodando, esperando ou pronto. Se tiver os links dos seus, ajusto as etapas 3 a 5.

## Mudança pedida pelo dono durante a execução (31/12/2026)

> "vc pode usar modelos de geracao 3d para melhorar ou threejs precisamos compatibilidade com linux também e melhor integracao com o s.o"

- A arte passa a ser um **modelo 3D do mesmo robô** feito em three.js. Substitui o recorte com Pillow da etapa 3 e a recusa a motor 3D abaixo.
- O modo de execução depende de um teste na janela real (WebKitGTK, Linux): 3D ao vivo se transparência e consumo passarem; senão, o mesmo modelo pré-renderizado em ângulos e montado em Canvas 2D.
- Integração com o sistema vira requisito: acima das janelas, fora da barra de tarefas, em todas as áreas de trabalho, atalho global e sem roubar foco, em Linux, Windows e macOS, com limite declarado onde o sistema não permitir.
- A aprovação das imagens pelo dono antes de trocar a identidade continua obrigatória.

## Abordagem

Evoluir o Nex 2.0 atual (Canvas 2D, janela Wails, painel e chat existentes), trocando o "cérebro" e o rig. Descartei motor 3D/Rive (dependência nova e arte refeita) e folha de sprites pronta (pesada e sem reação ao mouse).

## Como ele vai se comportar

- **Rosto de LED no visor**, desenhado por código. O visor de `body_base.png` já é limpo. Cerca de 16 expressões: feliz, piscando, foco, lendo código, curioso, surpreso, sono, dormindo, carinho, tonto, orgulhoso, preocupado, erro, pergunta, piscadela e `</>`.
- **Corpo articulado**: cabeça, tronco, aletas e módulos com inércia própria. Olha para o mouse, balança ao ser carregado, amortece ao ser solto.
- **Brincadeiras**: carinho (passar o mouse na cabeça), cutucar, ficar tonto, dormir e acordar, espreguiçar, malabarismo com os módulos. Funcionam também enquanto agentes trabalham.
- **Reações a fatos**: agente começou, terminou o turno, falhou, pediu resposta; missão espera decisão; cota baixa ou renovada. "Terminou" nunca vira "deu certo".
- **Fala tagarela**: até uma fala espontânea a cada 4 minutos, com fatos do momento, resumo do dia, dicas do Nexus, pausas e humor. Textos locais em PT/EN/ES, **sem chamar modelo e sem custo**. Não repete as últimas 20.
- **Nunca atrapalha**: não pega o foco, cala em Não perturbe, durante digitação no painel e das 22h às 8h. "Sossega por 1h" fica a um clique. Avisos só do que foi aberto no Nexus.
- **Clique** abre um cartão rápido: pergunta em uma linha, "o que precisa de mim?", "retomar", "novo agente" e "abrir painel".
- **Passeio**: anda pela borda do monitor a cada 10 a 20 minutos e volta para o lugar que você escolheu. Para se o mouse chegar perto ou se houver painel ou balão aberto.

## Etapas

Commits pequenos direto em `release/v1.0.0`. As capturas e registros já modificados na sua árvore não entram nesses commits.

### 1. Registrar a decisão e corrigir a base nativa
- Gravar este desenho em `docs/superpowers/specs/2026-12-31-nex-companheiro-design.md` e medir CPU/memória atuais com `e2e-nex-soak.mjs`.
- `cmd/nexus-hud/nex_v2.go`: salvar o arraste via `WindowDidMove` com debounce, como em `cmd/nexus-desktop/main.go:175`, ignorando movimentos do próprio programa. Separar "mostrar sem foco" (avisos) de "mostrar e focar" (clique, atalho, bandeja).
- `internal/desktop/nex_v2_controller.go`: padrão `persistent`; novos campos `talkLevel`, `stroll`, `quietStart`, `quietEnd` e `schemaVersion`. Migração única liga presença e modo tagarela também para quem já usa; o resto das preferências fica.
- O watcher Go emite evento quando os fatos mudam, e a página busca `/api/v1/hud` na hora. O polling de 8 s vira reserva.

### 2. Apagar o HUD antigo
- Mover antes o que será reutilizado: `nexIdleDirector.ts` (sorteio com semente e cooldown) para `web/src/nex-v2/motion/`.
- Remover `web/src/features/hud/`, a montagem em `NexusWorkspaceSession.tsx:2323`, a seção `hud` das Configurações, `hudV3` em `platform/`, `web/public/nex/rig-v1/`, `e2e-hud.mjs` e seu passo no CI, chaves i18n órfãs e métodos sem uso em `nexus/api.ts`.
- Remover a rota `/api/v1/nex/proactivity` e a flag `NEX_PROACTIVITY`, que ficam sem tela. Dados gravados não são apagados.
- Apontar para o Nex atual: `verify-nex-visual.mjs`, `verify-nex-identity-lock.mjs`, `NEX_VISUAL_MANIFEST.json`, `build.mjs`, `docs-verify.mjs` e testes relacionados.
- Textos visíveis passam de "Nex 2.0" para "Nex". Arquivos `nex-v2` e a flag `NEX_V2` ficam, para não quebrar preferências e scripts.

### 3. Arte refinada — **para e espera sua aprovação**
- Script reproduzível (Pillow) gera camadas a partir do original: cabeça, tronco, aletas, ombros, 4 módulos e anel; recorte limpo, sem franja azul; pescoço preenchido.
- Refinos propostos: visor e cabeça um pouco maiores, menos linhas em 128–192 px, sem a palavra "NEXUS" nos tamanhos em que não se lê, brilho mais contido. Mesma silhueta, 2 aletas, 4 módulos, 1 núcleo.
- É edição do desenho existente, não ilustração nova. Entrego prancha antes/depois em 128, 160, 192 e 512 px, em fundo claro e escuro.
- **Com seu aceite**: `NEX-ID-v2` no `identity-lock.json`, `change-requests/NEX-ID-v2.md` e registro de aprovação. **Sem aceite**: segue a arte v1 com o rosto e a articulação novos.

### 4. Corpo, rosto e cérebro (`web/src/nex-v2/motion/`)
- `nexFace.ts`: expressões em matriz de LED e transições.
- `nexRigCanvas.ts`: hierarquia de peças, molas, partículas limitadas. Mantém `NexMotionClock` e o pré-escalonamento.
- `nexBrain.ts` substitui `nexBehaviorState.ts`: função pura que separa **estado** (trabalhando, atenção), **gesto** (reação única) e **rosto**. Só offline e crítico interrompem brincadeiras.
- `nexFacts.ts`: compara leituras e gera fatos sem repetir. A primeira leitura é só referência, no padrão de `VerifiedCompletionTracker`.
- `NexAvatarView.tsx` (474 linhas) dividido em visão, gestos do ponteiro e laboratório. Movimento reduzido mostra pose parada com a expressão correta.

### 5. Voz e ações
- `nexSpeechDirector.ts` (quando falar) e `nexLines.ts` (catálogo). `NexNotificationBubble` vira balão de fala com ações.
- **"Abrir sessão"**: nova ação `open-runtime` em `internal/desktopcmd`, também na ponte entre processos, com ID validado e sem texto livre. Reusa `handleFocusAttention` do workspace. Não haverá "aprovar" no balão, porque o Nex não recebe o texto da pergunta por privacidade.
- `NexQuickCard.tsx` e menu do botão direito, ambos com equivalente no teclado.
- Painel reorganizado em **Agora** (atenção e recursos), **Conversa** e **Ferramentas** (notas, fontes, rotinas), reutilizando os componentes atuais.
- Ajustes: nível de fala, passeio, silêncio e "ficar na tela / só quando precisar".

### 6. Passeio
- `internal/desktop/nex_v2_stroll.go`: trajeto puro e testável; relógio ligado só durante o movimento; nunca altera o lugar salvo.
- **Seu Ubuntu com Wayland**: primeiro um experimento abrindo só o Nex via XWayland (`GDK_BACKEND=x11`), que pode liberar passeio, "sempre visível" e atalho global. Vira padrão só se transparência, nitidez e arraste passarem. Se falhar, ele não passeia no Wayland e os Ajustes explicam o motivo.

### 7. Fechamento
- Atualizar `nex-persona-v1.md`, `COMPANION_2D_CLIPPY_LITE.md` (dizia "quieto por padrão"), o contrato de animação, `AGENTS.md` §6 e §8 e as notas da versão.
- Justificar por escrito a ausência em `featureAnnouncements.ts`: a janela nativa não tem superfície de tour.

## Fora deste trabalho
Falas geradas por modelo, voz, XP/níveis, outros personagens, giro 360°, Nex no navegador, celular ou site público, e executar ações sem confirmação.

## Verificação
- **Testes antes do código** para cérebro, fatos, fala, migração, arraste, foco e trajeto. Casos-chave: cutucar com agente trabalhando; mesma conclusão não comemora duas vezes; silêncio respeitado; aviso não pega foco; painel aberto após arraste mantém o lugar; sessão externa não gera fala.
- **Gates**: `make quality`, `make web-verify`, `make lint-go`, `make test-go`, `make security`, build com `--check-budget`, `verify-nex-visual`, `verify-nex-identity-lock` e `verify-nex-release-readiness`.
- **Navegador**: E2Es `nex-v2-lab`, `presence`, `guardian`, `themes`, `zoom` e `accessibility` atualizados; capturas de cada expressão em 3 tamanhos, claro/escuro e movimento reduzido, inspecionadas por mim.
- **Janela real** neste Ubuntu, com `NEXUS_DATA_DIR` temporário e sem tocar nas sessões abertas: arrastar, digitar em outro app durante um aviso, abrir sessão pelo balão, dormir e passear.
- **Desempenho**: comparar com a medição da etapa 1. Parado, não pode gastar mais CPU que hoje; dormindo, deve gastar menos.
- **Limite**: Windows e macOS ficam registrados como não verificados visualmente. `RELEASE_READINESS.json` não muda para pronto e nada é publicado.

## Por que não há anúncio em `featureAnnouncements.ts`

O tour de novidades aponta para elementos da página do Nexus. O Nex agora existe só
em uma janela nativa própria, que não tem área de tour (`data-feature-tour-scope`).
A novidade é contada no `CHANGELOG.md`, e o Nex cumprimenta a pessoa quando aparece.
