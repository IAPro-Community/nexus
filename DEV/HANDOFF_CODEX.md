# HANDOFF — Codex: finalizar o release v1.0.0 (autonomia total)

> **Autorização do owner (kivervinicius), 2026-12-09:** autonomia total para o
> Codex finalizar TODO o trabalho restante. O Codex pode commitar, pushar,
> criar automações e executar qualquer etapa técnica **sem perguntar antes** —
> registrando tudo em `DEV/VERIFY.md` e mantendo a honestidade de evidência
> abaixo. As únicas ações que continuam exclusivas do owner estão marcadas
> como `[OWNER]` (credenciais que o agente não tem e não deve receber).
> Continue em `release/v1.0.0`, commits pequenos via Conventional Commits,
> sem tocar no Calango nem no `main`.

## Estado consolidado (2026-12-09)

- **Release candidato:** tip `release/v1.0.0` (commit `da8fe795` ou posterior;
  o tip de código é `52646490`, depois só docs/CI). Certificação 8h
  **SUCCESS** no SHA `90297f45` (run 48103562318, segmentos 1/2 e 2/2 PASS).
- **Licença:** Apache-2.0 efetiva (owner decidiu; texto canônico; PolyForm só
  histórico). Teste de metadados atualizado (`internal/release/installer_test.go`).
- **SDK Remote Connect:** fluxo **padrão, sempre ativado** — decisão do owner
  ("deixe sempre ativado"); `NEXUS_REMOTE_CONNECT_SDK=0` é kill-switch. Cofre
  Linux puro-Go (godbus, `remoteconnect_secretservice_linux.go`), composição no
  startup com instalação tardia fail-closed, `remote_connect_sdk` no system
  info, painel owner vendorizado (`web/vendor/sdk-react/`), aba remota
  centralizada no card "Acesso Remoto IAPro" (sem URL de tunnel quando SDK
  ativo). Feature discovery: `remote-access-sdk` + tour `remote-sdk`.
- **NEX visual:** 4/11 — `owner_visual_approval` + `hud_compact` PASSED pelo
  owner ("o nex está liberado", registro `docs/design/nex/approval-records/NEX-RELEASE-20261208.md`);
  7 gates técnicos BLOCKED **com waiver registrado** — waiver não substitui
  evidência; ATOMIC_HUD_AND_SITE mantém site fechado até 11/11.
- **Assinatura de plataforma:** dispensada pelo owner; implementada como
  política — variável `NEXUS_NATIVE_CERT_POLICY=waived-2026-12-08` no repo;
  jobs nativos nunca podem `failure/cancelled` (skipped OK). Não adicionar os
  9 secrets sem nova decisão do owner.
- **Instância local:** CLI 1.0.1 commit atual, web :13000 health 200,
  `remote_connect_sdk=true`, owner API 200, identidade provisionada
  (`~/.local/bin/nexus`, cofre puro-Go). Reinstalar com `make install` após
  qualquer mudança de código.

## Trabalho restante (faça nesta ordem)

### A. Desbloquear o Remote Connect real (o caminho crítico)

1. **Registry `connect.nexus.iapro.club`** — atualmente 503 "Setup pending"
   (placeholder de outra via; source do serviço em
   `/projetos/IAPro-SDK/services/remote-registry`, pronto e testado).
   - O deploy exige credenciais Cloudflare. **[OWNER]** `wrangler login` ou API
     token com Workers Scripts:Edit, D1:Edit, KV:Edit, DNS:Edit — o owner já
     foi orientado a abrir dash.cloudflare.com/profile/api-tokens. **Não
     solicite nem aceite credenciais no histórico da conversa**; instruia o
     owner a usar `/tmp/opencode/cf-token` (arquivo) e apague-o após o uso.
   - Se o token não existir: automatize tudo que não depende dele —
     pré-validar o toml local (`wrangler.toml` sintático), testar os testes
     node do serviço (`node --test services/remote-registry/test/*.test.mjs`
     a partir da raiz do SDK), manter o monitor de health ativo
     (automação `aut_25b32b43c001Dalusu1g7DBGTy`, 30 min) e **avisar o owner
     pelo send quando health=200**, seguindo com o teste de oferta
     (POST `/api/v1/remote-connect/owner/offer` com CSRF na instância local).
2. **Quando o registry responder 200:** validar oferta 200 de ponta a ponta
   (bootstrap → CSRF → offer → QR/launcher_url), registrar evidência em
   `DEV/VERIFY.md`, commitar docs e atualizar o estado de Remote Connect.
3. **Limitação de transporte do SDK:** o `HostRuntime.Run` exige
   `ValidateQuickTunnelURL` — presence só abre sobre Quick Tunnel; o endereço
   fixo do IAPro é audiência, não transporte. Registre como requisito da
   revisão do SDK (issue #36) e, se o registry ficar saudável, teste pareamento
   com tunnel ativo para provar o fluxo completo.

### B. Fechar gaps técnicos que não dependem de hardware

4. **Prova de restart/persistência do cofre** (gate registrado): provisionar
   em processo A, ler identidade em processo B (binário separado, mesmo
   dataDir), registrar em `DEV/VERIFY.md` como evidência de restart Linux.
5. **Revisão do diff completo da composição SDK** antes do GO: `git diff
   52646490..HEAD -- internal/app remote_connect*` + checar os 5 commits de
   feature; corrigir o que encontrar e registrar.
6. **Corrigir o fluxo do cloudflared** observado em 2026-12-09: download de
   40MB trava o step e o status fica `cloudflared_installed:false` durante o
   download — considerar download assíncrono com status `starting` honesto.
   Não alterar checksums pinados (freeze).
7. **Branch protection no nível do repositório** (não precisa `admin:org`):
   avaliar com o token atual (`gh api repos/... --method PATCH` em
   `settings`) se required checks podem ser ativados sem quebrar o fluxo de
   push direto do owner; **não ativar sem validar** que os checks exigidos
   passam no tip. Se não for seguro, documentar por que ficou para depois.

### C. QA NEX executável localmente

8. **Linux runtime QA parcial:** a sessão é Wayland; o script
   `scripts/homologate-hud-native-linux.sh` exige X11 real. Não force Xvfb
   como homologação (o script bloqueia por desenho). Se um desktop X11
   estiver disponível (`ls /usr/bin/Xorg`), execute e anexe evidência; senão,
   registre NOT_RUN honesto.
9. **Nada de site público:** `public_site_allowed=false` enquanto 11/11; não
   publicar Hero no Nexus-Site nem alterar `RELEASE_READINESS.json` para
   READY sem as 11 evidências + aprovação do owner no SHA exato.

### D. Registros finais

10. Atualizar `DEV/VERIFY.md`, `DEV/WORKLOG.md`, `DEV/HANDOFF.md`,
    `docs/release-status.md` e `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`
    a cada marco. `verify-release-docs` e `docs-verify` devem permanecer verdes.
11. NO-GO permanece o veredicto de release até: registry saudável + revisão
    independente do pin + 11/11 NEX ou waiver explícito novo do owner +
    decisão de unsigned release no release.yml já implementada. Não declarar
    GO sem isso.

## O que NÃO fazer

- Não commitar `.grok/` (não rastreado, não é do projeto) nem os 4 arquivos
  sujos de outros workstreams (verificar `git status` antes de `git add -A`;
  se ainda sujos, commitar somente com mensagem de carry validado).
- Não revogar/alterar automações existentes do owner (soak, monitor) sem
  registrar o motivo.
- Não receber credenciais Cloudflare/GitHub pelo chat; instruir arquivo em
  `/tmp/opencode/` e apagar após uso. Nunca ecoar o conteúdo.
- Não alterar `main`, Calango, nem criar branches de feature (release direta).
- Não publicar artefatos, releases do GitHub nem ativar o site.

## Comandos de referência

- Validar tudo: `make quality` ou `go test -tags=gtk3 ./...`,
  `npm --prefix web run typecheck && npm --prefix web run lint &&
  npm --prefix web run test && npm --prefix web run build`,
  `node scripts/docs-verify.mjs`, `node scripts/verify-release-docs.mjs`,
  `node scripts/verify-nex-release-readiness.mjs`.
- Instância local: `make install` (build+install+restart),
  `nexus version`, health em `http://127.0.0.1:13000/api/v1/health`,
  bootstrap token em `~/.local/share/ai-manager/web-auth/listen-<pid>.json`.
- Provisionar identidade: `~/.local/bin/nexus tunnel provision` (janela de
  60s; o cofre puro-Go não trava mais).

## Codex 2026-12-09 — A — BLOCKED em produção

Registry público retornou HTTP 503. O SDK local `09f043a` passou 2/2
testes; o TOML de exemplo passou a validação sintática em cópia isolada.
Faltam credencial local e parâmetros reais da conta. O monitor registrado
no handoff foi preservado. A oferta e o pareamento aguardam registry saudável
e Quick Tunnel ativo, requisito do transporte na revisão SDK #36.
