# Plano executável — PWA e experiência móvel do Nexus

**Estado:** execução local automatizável validada; gates residuais e classificação estão em [IMPLEMENTATION.md](IMPLEMENTATION.md).  
**Base examinada:** `release/v1.0.0` @ `35f41b6c0189f27b58fda31525d886c5467d051b`, worktree dirty.  
**Fonte:** plano e parecer raw de Claude em [artifact](../../../.omx/artifacts/claude-pwa-plan-review-20261224T205114Z.md). A revisão inicial foi estática; os gates dinâmicos finais foram executados e registrados em `IMPLEMENTATION.md`.

**Atualização de execução (2026-12-26T03:45Z — rodada 3):** entregues `acquire(): boolean` + timeout `5 s`, `readTerminalCopyText` + botão `Copiar texto do terminal` no header (PT-BR/EN/ES, `mobile-terminal` rev `9`, `tour` + `discovery.mobileTerminalBody`), `null-arrays` em `ChatTeamProposalCard.tsx:58`, `latest :=` em `handlers_git_verification.go:173`, 2 links históricos removidos e asserções extras em `e2e-mobile-flow.mjs`. PASS: Vitest focado **88/88**, Node **24/24**, `check:styles` **6/6**, `lint:styles`, Prettier focado, `make version-check`, `make security GO_TAGS=gtk3`, `git diff --check`; revisões `Frontend PWA & Docs Verifier` + Nexus Claude ([claude-goal-round3-final](../../../.omx/artifacts/claude-goal-round3-final-20261226T033741Z.md): **`Veredito: OK`**). Reexecução de `web build`, E2Es e `docs-verify` bloqueada temporariamente pelo refactor concorrente em `web/src/features/work/`.

**Atualização de execução (2026-12-26T03:22Z — rodada 2):** `U4` (ícone `maskable` 512×512 + guia de instalação singleton `usePwaInstall` / `InstallAppInvite`), `R4` (`ProjectGitDiffVerification` com `GlobalVerifications`, árvore limpa/HEAD, SHA vazio → `missing` e deduplicação por escopo `pkg:<idx>:<id>:` / `global:`), `R1` (`agent-terminal-follow-e2e` no `.github/workflows/ci.yml`) e melhorias P0/P1 da avaliação mobile/terminal também foram implementadas e verificadas localmente (`golangci-lint` `0 issues`, `make security`, `-race` 3 pacotes + `TestProjectGitDiffVerification` **12/12**, Web `267/267` / `1.668` testes, Node `27/27`, build `dist/` `7823.9/8000.0 KB`, E2Es seriais `7/7`, `7/7`, `22/22`, `git diff --check`). Confirmação final tripla: 2 subagentes (**zero defeitos concretos restantes**) e Nexus Claude ([claude-goal-round2-final](../../../.omx/artifacts/claude-goal-round2-final-20261226T032218Z.md): **`Veredito: OK`**). Restam apenas gates externos físicos/de publicação.

**Atualização de execução (2026-12-26T02:14Z):** todas as fatias automatizáveis localmente (incluindo B2, P1–P6 local, C1–C5, U1–U6 automatizado, R3 local e R5 local) foram implementadas e verificadas: `make quality GO_TAGS=gtk3` (258/1.597 Vitest), `make security GO_TAGS=gtk3`, `go test -race` 5 pacotes (0 races; benchmark SQLite 10k em `7.27s` sem `-race`), `make web-verify` 10/10, 27/27 Node tests, E2Es seriais (`7/7`, `7/7`, `22/22` com 3 auditorias Axe), `docs-verify --defer-visual-provenance` e `git diff --check`. Confirmação final tripla: 2 subagentes somente leitura (**zero defeitos concretos restantes**) e Nexus Claude ([artefato](../../../.omx/artifacts/claude-goal-final-confirm-20261226T020433Z.md): **`nenhum achado concreto restante no escopo revisado`**). Seguem pendentes apenas gates externos (B3/B4 físicos, entrega real APNs/FCM/VAPID/STT, leitor de tela real, piloto/R2 e proveniência visual exact-SHA no SHA publicado).

**Atualização de execução (2026-12-25):** B2, P1–P4, C1–C5 e U1–U3 foram implementados e verificados localmente. B3/B4, P5/P6, U4/U6 e os itens de piloto/release continuam bloqueados ou adiados. Web quality (237/1.431), E2E mobile (14 fluxos), PWA lifecycle (7 cenários) e `make web-verify` (10/10) passaram. `make quality` global e `docs-verify` não estão aprovados; voz real segue sem teste físico.

## Ajustes de execução obrigatórios do projeto

1. **Preservar a worktree.** O plano de Claude chama B1 de “árvore limpa”; aqui isso significa registrar o SHA e os diffs existentes, declarar proprietários dos arquivos sobrepostos e separar os lotes de alteração. Não limpar, resetar, fazer stash, rebase, cherry-pick ou commit automaticamente. A árvore observada estava `ahead 36, behind 3`; reconcile divergência com `origin/release/v1.0.0` somente após inventário, sem sobrescrever mudanças.
2. **Evitar colisão no mobile já editado.** Antes de C4/U1/U2/U3, revisar conjuntamente as alterações presentes em `PhoneDiffAsk.tsx`, `PhoneTerminalScreen.tsx`, `TerminalKeyRow.tsx`, `featureAnnouncements.ts`, locales e `e2e-mobile-flow.mjs`. Preservar e caracterizar o comportamento local; dividir a sequência por arquivo/dono.
3. **Aplicar o contrato de frontend.** Texto visível em PT-BR/EN/ES; SCSS Modules e tokens `--nx-*`; componentes existentes primeiro; teclado e WCAG 2.2 AA. Toda mudança material visível atualiza `featureAnnouncements.ts`, tour/reveal e os testes de anúncio, alvo e revelação definidos no `AGENTS.md`; E2E visual deve corresponder ao SHA certificado.
4. **Reproduzir antes de corrigir.** SW1–SW6/N1–N8/S1–S7 são achados de leitura estática. Escrever testes reproduzíveis e registrar baseline antes de classificá-los como bug comprovado. Não realizar chamadas pagas, testes destrutivos ou operação em produção.
5. **Gate e rollback.** Executar os comandos de qualidade Web/Go aplicáveis à stack, testes focados, E2E afetado, build e `git diff --check`. Qualquer mudança SW de cache/versionamento requer rollback N→N+1→N em teste; alterações de envio exigem cenários de socket/HTTP interrompido. Não publicar/deployar sem autorização.
6. **Connect é dependência externa.** Não declarar Connect caminho oficial de instalação/aviso até localizar seu código e confirmar contrato, estabilidade de origem, ciclo de vida de sessão, push e revogação.

## 9. Plano de execução

**Regras comuns**
- Trabalhar em `release/v1.0.0`, com commits pequenos.
- As flags citadas são **propostas**; o padrão atual é `NEXUS_FEATURE_*`.
- Mudança visível atualiza i18n e `featureAnnouncements.ts`.
- Métricas só com contagens, durações e códigos de erro. Nunca prompt, código, caminho, nome ou endpoint.

### Fase 0: baseline (P0)

| ID | Responsável | Tarefa e entrada | Bloqueio | Aceite | Evidência |
|---|---|---|---|---|---|
| B1 | Coordenação/Frontend | Registrar SHA, diffs rastreados e arquivos não rastreados da worktree existente; definir dono dos caminhos sobrepostos | Inventário atual da árvore | Baseline reproduzível sem limpar, stash, commit ou sobrescrever mudanças locais | Manifesto de baseline + `make web-verify` no snapshot preservado |
| B2 | QA | Criar `web/scripts/e2e-pwa-lifecycle.mjs` com SW ativo; base: `e2e-fixture.mjs` | B1 | Reproduz SW1–SW3 e S1 | Testes vermelhos registrados |
| B3 | Connect | Auditar instalação, abertura, push e revogação | Acesso ao repositório | Contrato de estados e origens escrito | ADR |
| B4 | QA | Montar matriz: um iPhone e um Android suportados | Aparelhos | Modelo, SO e navegador registrados | Ficha de teste |

**Fora de escopo:** correções visuais. **Prosseguir quando** as falhas forem reproduzíveis e o SHA estiver fixo.

### Fase 1: confiança mínima (P0)

| ID | Responsável | Tarefa e arquivos | Bloqueio | Aceite | Evidência |
|---|---|---|---|---|---|
| P1 | Frontend | ID do build cobre todo asset servido; `build.mjs`, `service-worker-build-id.mjs` | B2 | Mudar só CSS muda o ID; build repetido o mantém | Teste Node + E2E |
| P2 | Frontend | Precache atômico do shell; ativação sem misturar versões; `sw.js`, `index.tsx` | P1 | Segunda abertura offline mostra o shell; N→N+1→N sem tela vazia | E2E de ciclo |
| P3 | Frontend | Separar rede, servidor, expiração e revogação; `api.ts`, `NexusWorkspaceSession.tsx` | B2 | Offline nunca pede código; reconecta sozinho | Unit + E2E |
| P4 | Backend | Reconciliar inscrição e servidor; `handlers_push.go`, `push.go`, `usePushNotifications.ts` | B1 | UI só diz "ativo" se o servidor confirmar; chave trocada refaz a inscrição | Go + Vitest |
| P5 | Backend/segurança | Definir push após expiração da sessão | B3 | Connect mantém avisos após 4 h; túnel direto informa o limite | Teste com relógio controlado |
| P6 | Backend | Contato VAPID real e código de recusa sem endpoint | Contato do owner | Recusas visíveis; envio aceito nos aparelhos | Go + teste físico |

- **Fora de escopo em P5:** ampliar a sessão remota. O aviso não deve carregar autorização.
- **Rollback:** reverter P1 e P2 juntos. Preparar um SW de recuperação que limpe apenas `nexus-shell-*`, sem tocar em `localStorage`.
- **Risco:** atualização forçada durante escrita. Só ativar sem rascunho aberto ou após confirmação.
- **Prosseguir quando** todos os testes de B2 estiverem verdes.

### Fase 2: integridade do fluxo central (P0/P1)

| ID | Prior. | Responsável | Tarefa e arquivos | Bloqueio | Aceite | Evidência |
|---|---|---|---|---|---|---|
| C1 | P0 | Full-stack | `request_id` no pedido de ajuste, com deduplicação durável; `handlers_agents.go`, `api.ts`, `PhoneDiffAsk.tsx` | B1 | 100 repetições do mesmo ID geram um pedido | Go + E2E com resposta perdida |
| C2 | P0 | Full-stack | Confirmação de recebimento no terminal; `handler_terminal.go`, `phoneTerminalConnection.ts` | B1 | Rascunho só some após confirmação; nada é reenviado sozinho | E2E com socket cortado |
| C3 | P1 | Backend | Ping e prazo do controle remoto | C2 | Perda abrupta devolve o controle em até 30 s (meta) | Teste Go |
| C4 | P1 | Frontend | Persistir rascunho do ajuste; prazo e "apagar rascunhos" | C1 | Sobrevive ao fechamento; agente e arquivo nunca se misturam | Vitest + E2E |
| C5 | P1 | Full-stack | Vincular pedido à revisão do diff | C1 | Diff mudou: avisa antes de enviar | Teste de conflito |

- **Flag proposta:** `NEXUS_FEATURE_MOBILE_DELIVERY_ACK` para C2, com negociação entre cliente e servidor.
- **Riscos:** confirmação de recebimento não prova que o agente executou. O texto da UI deve dizer isso.

### Fase 3: experiência e instalação (P1)

| ID | Responsável | Tarefa e arquivos | Bloqueio | Aceite | Evidência |
|---|---|---|---|---|---|
| U1 | Design/frontend | Urgência primeiro; Sim/Não com peso igual; `AgentInbox.tsx`, `AttentionReply.tsx` | Brief | Pergunta e respostas visíveis em 390×844, sem rolar | Capturas + E2E |
| U2 | Design/frontend | Ajuste em painel inferior, código visível; `PhoneDiffAsk.tsx` e SCSS | C4 | Pelo menos 5 linhas do diff visíveis com teclado | Teste físico |
| U3 | Frontend | Terminal legível e teclas em até duas fileiras; `TerminalKeyRow.tsx` | B1 | Pelo menos 8 linhas em 320×400 | E2E |
| U4 | Frontend/Connect | Orientação de instalação por plataforma; ícone maskable próprio | B3 | Ícone sem corte; instrução some no app instalado | Fotos dos aparelhos |
| U5 | Docs | Corrigir contradição do push e limites do túnel direto | P5 | Texto igual ao comportamento | `make docs-verify` |
| U6 | QA | Ampliar acessibilidade: `summary`, `select`, zoom, leitores | U1–U3 | Fluxo completo por teclado e leitor de tela | Relatório |

### Fase 4: piloto (P1)

**Caminho mínimo:** B1–B4 → P1–P6 → C1, C2, C4 → U1, U4 → teste físico → piloto.

Prosseguir somente com zero envio duplicado ou ao agente errado, e zero perda de rascunho.

### Fase 5: release (P1–P3)

| ID | Prior. | Responsável | Tarefa | Bloqueio | Aceite e evidência |
|---|---|---|---|---|---|
| R1 | P1 | CI | E2E de ciclo e fluxo móvel no workflow | P2, C2 | Verdes no SHA publicado |
| R2 | P1 | QA | Matriz física completa | Piloto | Fichas iOS e Android assinadas |
| R3 | P1 | Segurança | Exercício de aparelho perdido | B3 | Revogação encerra sessão, socket e avisos |
| R4 | P2 | Full-stack | Resultado de testes ligado à revisão | Fonte estruturada | Aprovado, falhou, pendente e ausente distintos |
| R5 | P2 | Frontend | `pushsubscriptionchange` e escolha de janela | P4 | Testes unitários + físico |
| R6 | P3 | Produto | Atalhos do manifest, badge, screenshots | Piloto | Só com demanda observada |

### Ordem exata das fatias

`B1 → B2 → P1 → P2 → P3 → P4 → B3 → P5 → B4 → P6 → C1 → C2 → C4 → U1 → U4 → piloto → C3 → C5 → U2 → U3 → U5 → U6 → R1 → R2 → R3 → R4 → R5 → R6`

### Bloqueadores de release

- Envio ao agente errado, duplicado ou perdido sem aviso.
- Celular assume o controle sem toque ou não o devolve.
- Aviso "ativo" sem inscrição válida no servidor.
- Tela vazia ou versões misturadas após atualizar ou reverter.
- Aparelho revogado ainda recebe avisos ou acessa dados.
- Texto da pergunta na tela bloqueada sem opção explícita.
- Fluxo central inviável em iOS Safari ou Android Chrome.
- Evidência de SHA diferente do publicado.

## 10. Testes e piloto

**Automatizáveis**
- Primeira e segunda visita, depois offline; falha 502/530.
- N→N+1→N, alteração só de CSS e duas abas abertas.
- Expiração de 4 h e 24 h, reinício e revogação.
- Resposta HTTP perdida após aceite; socket morto após `send`.

**Físicos, em iPhone e Android**
1. Instalar, fechar, reabrir e reiniciar o aparelho.
2. Receber aviso bloqueado, com app fechado e após mais de 4 h.
3. Tocar no aviso com app fechado, em segundo plano e em outra tela.
4. Trocar Wi-Fi por rede móvel enquanto escreve.
5. Usar teclado virtual, Bluetooth, ditado, rotação e zoom.
6. Atualizar o Nexus com rascunho aberto; depois reverter.
7. Revogar o aparelho e desinstalar.

**Validação com usuários**

De 5 a 8 desenvolvedores, em projeto descartável. Tarefa: abrir o aviso, decidir, localizar o arquivo, pedir um ajuste, perder a rede e retomar no computador.

- **Metas iniciais [H]:** 80% concluem sem ajuda; mediana de até 30 s entre abrir o aviso e responder.
- **Observar:** toques, tempo, recorrência ao terminal, erros por código e compreensão de "quem controla".
- **Limite:** testes técnicos provam integridade. Só o piloto indica utilidade, e essa amostra não mede adoção.
