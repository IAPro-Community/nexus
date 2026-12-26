# Revisão e plano de execução do PWA

**Data:** 2026-12-25  
**Base:** `release/v1.0.0` em `35f41b6c0189f27b58fda31525d886c5467d051b`, com worktree local suja.  
**Estado:** gates automatizáveis Web, PWA, mobile e Go direcionado passaram; homologação externa e publicação continuam pendentes. O registro final está em [IMPLEMENTATION.md](IMPLEMENTATION.md).

## Recomendação

Tratar o Nexus no celular como companheiro de decisão para agentes que continuam rodando no computador: aviso → pergunta → diff → pedido de ajuste → retomada. Claude recomenda priorizar o Nexus Connect para a instalação e a continuidade remota, mantendo o acesso direto por túnel como opção avançada. Como o código do Connect não foi auditado, essa direção depende de verificar o contrato e a operação desse produto antes de adotá-la.

O parecer inicial foi **NO_GO para piloto remoto** enquanto os P0 de service worker, sessão/rede, entrega e rascunhos permanecessem sem reprodução. A execução local agora passou os cenários automatizáveis desses P0; o **NO_GO continua para piloto remoto** por falta de aparelhos, ciclo Connect, VAPID real e SHA publicado certificado.

## Atualização de execução — 2026-12-25

Os riscos P0 locais foram tratados e reproduzidos em testes: ciclo do service worker 7/7, jornada mobile 14 fluxos, suíte Web 237 arquivos/1.431 testes e testes/lint/segurança dos módulos Go alterados. `make web-verify` passou 10/10 com embed-sync. O gate global Go continua sem aprovação e o gate visual não certifica a worktree dirty; isso não muda o **NO_GO para piloto remoto**.

Claude via Nexus implementou o primeiro lote e revisou novamente o código, acrescentando cinco correções de estado e uma mensagem de rejeição. A segunda sessão não tinha permissão para executar testes; os gates foram executados localmente depois. O usuário dispensou Claude Design; nenhum protótipo externo fez parte desta execução.

## Ordem de execução registrada no parecer original

Esta ordem foi a entrada para execução. Os estados atuais, gates e bloqueios estão em [IMPLEMENTATION.md](IMPLEMENTATION.md).

1. **Baseline e reprodução:** congelar a referência atual, preservar todos os arquivos dirty e criar testes do ciclo real do service worker. O item B1 do Claude pede uma árvore limpa; isso não autoriza limpar ou descartar esta worktree. O baseline deve registrar SHA, `git diff` e arquivos não rastreados; mudanças existentes precisam ser reconciliadas por dono antes de tocar nos mesmos arquivos.
2. **Confiança PWA:** incluir JS e CSS na identidade do build; testar precache, cache parcial, atualização, rollback, duas abas e abertura offline; separar indisponibilidade de rede/servidor de sessão expirada.
3. **Push e sessão:** confirmar no servidor se a inscrição continua válida; entender o ciclo de dispositivos do Connect; definir comportamento de push após expiração e registrar recusas sem conteúdo sensível. Não ampliar sessão remota sem decisão de segurança.
4. **Integridade de operações:** provar o que acontece quando a resposta se perde após `send`; manter o rascunho até confirmação; testar deduplicação antes de introduzir chave idempotente ou migração.
5. **UX móvel:** trazer pergunta urgente para o topo, equilibrar respostas, compactar atalhos do terminal e manter o diff visível ao pedir ajuste. Validar com teclado aberto, leitor de tela, zoom e aparelhos físicos.
6. **Piloto e release:** integrar ciclo PWA e fluxos móveis no CI, testar instalação/push/offline/update/revogação em iOS Safari e Android Chrome e então conduzir piloto com desenvolvedores. Só evidência de uso real valida adoção.

## Achados priorizados pelo parecer

- **P0:** build ID do service worker baseado em JS apesar de CSS servido cache-first; bundles não precacheados; HTML e bundles podem misturar versões; falhas de registro/instalação silenciosas; UI pode declarar push ativo apenas pela inscrição local; exceção de rede é apresentada como sessão expirada; rascunhos/solicitações podem se perder ou duplicar em rede instável.
- **P1:** fluxo de pergunta/diff e terminal em telas estreitas; feedback inequívoco de quem controla o terminal; instalação e atualização; acessibilidade em dispositivos e teclado real; contrato entre PWA e Nexus Connect.
- **Adiar:** recursos de IDE, loja nativa, atalhos extras e badges até existir evidência de necessidade e estabilidade do fluxo central.

As descobertas acima descrevem o parecer original, antes da execução. A implementação local e a classificação atual de cada iniciativa estão em [IMPLEMENTATION.md](IMPLEMENTATION.md); ainda não há adoção, piloto nem prova em aparelho real.

## UX/UI observado nas capturas

- Lista de 390 px: convite de push antecede item urgente; resposta “Sim” tem maior peso visual; dois sinos e bússola sem explicação.
- Terminal 320×400: fonte de saída pequena e atalhos em três linhas; teclado virtual reduz mais a área.
- Diff: formulário de ajuste reduz a área de código; verbo “ajuste” muda para “comentário”; estado do agente/destino não fica claro.
- Ditado: rascunho revisável é positivo; rótulos e ações Inserir/Enviar precisam comunicar efeitos distintos.

Estas capturas são **sintéticas, geradas em Chromium**; não representam instalação PWA nem dispositivos físicos. Arquivos e hashes estão em `evidence/`.

## Claude Design

Claude Design foi explicitamente dispensado pelo usuário nesta execução. Não existe protótipo ou screenshot externo; essa ausência não é bloqueador do escopo atual. A crítica do Claude CLI e o brief reutilizável anterior permanecem em [CLAUDE_DESIGN_BRIEF.md](CLAUDE_DESIGN_BRIEF.md) para consulta futura.

As tentativas anteriores via Browser Use retornaram `insufficient_credits`; não houve upload, cobrança ou mudança de conta. O pedido atual resolveu a dependência ao retirar Claude Design do escopo.

## Artefato completo

O [plano de execução](EXECUTION_PLAN.md) organiza a ordem de trabalho, dependências, critérios e testes, com ajustes para a worktree e as regras do Nexus. O [artifact com prompt, resposta bruta e próximos passos](../../../.omx/artifacts/claude-pwa-plan-review-20261224T205114Z.md) preserva a resposta integral, comparação das três direções, wireframes, IDs, piloto, riscos e brief para Claude Design.

## Limites desta rodada

- O ciclo PWA e a jornada mobile foram exercitados em Chromium com servidores/terminais descartáveis; não representam Safari/iOS ou Chrome/Android instalados.
- A voz no E2E é simulada; a flag `VOICE_ACTIONS`, permissão de microfone e provider STT real continuam necessários.
- O editor opcional mantém texto quando não há ACK; teclas da digitação direta são transmitidas em tempo real sem confirmação individual, então rede instável ainda pode deixar a última tecla ambígua.
- Push VAPID real, Nexus Connect, sessão prolongada, revogação em aparelho perdido e piloto com usuários não foram testados.
- O build está próximo do limite de bundle CSS e total; os números e gates aparecem em [IMPLEMENTATION.md](IMPLEMENTATION.md).
- Não há métricas de uso, retenção, adoção, satisfação ou resultado comercial.
- A captura local `evidence/after-terminal-direct.png` contém caminho de perfil e hostname desta máquina. Não publicar nem anexar fora do workspace sem substituí-la por evidência sanitizada.
