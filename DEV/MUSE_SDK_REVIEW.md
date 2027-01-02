# Revisão independente — integração do SDK Remote Connect (candidato e386120)

- **Revisor:** modelo LLM (Muse Spark 1.3) atuando como revisor independente de código; revisão NÃO humana.
- **Data:** 2026-12-09 (UTC).
- **Escopo revisado:**
  - SDK: `/projetos/worktrees/iapro-sdk-remote-connect` @ `e38612070f4c` (branch `feat/24-peer-proof`), pacote `remoteconnect/` + `remoteconnect/wsadapter/` + `ui/react/`.
  - Nexus: branch `release/v1.0.0` @ `08262412`, arquivos `internal/app/remote_connect_sdk.go`, `internal/app/remote_connect_ownership*.go`, `internal/app/remote_enrollment*.go`, `internal/control/web/remoteconnect_*.go`, `internal/control/web/remote_presence.go`, `internal/control/web/remote_owner.go`, `internal/control/web/auth.go` (pontos de borda), `internal/core/security/remoteconnect_*.go`, `web/vendor/sdk-react/`.
  - Diffs: `/tmp/opencode/muse-review/sdk-diff.patch` (~5900 linhas), `/tmp/opencode/muse-review/nexus-diff.patch` (105 linhas).
- **Testes executados pelo revisor:**
  - `cd /projetos/worktrees/iapro-sdk-remote-connect && go test ./remoteconnect/ -count=1` → **ok** (2.4s).
  - `cd /projetos/nexus && go test -tags=gtk3 ./internal/core/security ./internal/app -run 'RemoteConnect|Enrollment|SecretService' -count=1` → **ok** ambos os pacotes.
  - `cd /projetos/nexus && go test -tags=gtk3 ./internal/control/web -run 'RemoteConnect|RemotePresence|SystemInfo' -count=1` → **ok**.

## Veredito: APPROVED_WITH_CONDITIONS

O design de segurança está correto nas sete áreas de foco: handshake com prova mútua vinculada ao endpoint assinado, vault create-only com reconciliação sem reescrita, rotas owner atrás de sessão local + CSRF + loopback com fail-closed 503, operações tipadas com allowlist exata de escopo, composição default-ON que falha fechada sem identidade, sequência monotônica durável em SQLite, e ausência de vazamento de segredos em logs/respostas/erros (verificado por grep + testes de `String()`/`MarshalJSON`). Nenhum critical ou high foi encontrado.

As condições são 2 findings **medium** (endurecimento real, não bloqueios de arquitetura), 3 **low** e 3 **note**. Nenhum exige redesenho; todos têm correção sugerida pontual.

## Findings

### [medium] F1 — `PeerChallenges` (peer.go:138-219) é código morto: nenhuma chamada fora de testes

- **Arquivo/linha:** `remoteconnect/peer.go:150` (`Issue`), `remoteconnect/peer.go:198` (`Consume`).
- **Descrição:** `grep` por `.Issue(` / `.Consume(` fora de `*_test.go` retorna zero chamadas; `PeerChallenges` também não é referenciado por `session_gate.go`, `host_runtime.go`, `resume_handler.go` ou `pairing_channel.go`. O admission real usa `AcceptPeerTLS` + `BindPeerTLS` + `AcceptResume`/`AcceptPairing` — o handshake peer-proof descrito no item (a) do escopo **não está no caminho de produção**. O struct é `process-local` e `single-use` por construção, então o risco imediato é baixo, mas manter ~80 linhas de criptografia não exercitada em produção cria falsa sensação de cobertura e risco de integração futura incorreta (ex.: alguém chamar `Issue` sem `Consume` atômico, ou persistir challenges contrariando o comentário de `peer.go:138-141`).
- **Correção sugerida:** ou ligar `Issue`/`Consume` no caminho real de `AcceptResume` (com teste de integração), ou remover `PeerChallenges`, `PeerChallenge`/`DeviceProof` de `peer.go` e mover o fluxo para documentação/teste apenas. Se mantido para uso futuro, marcar explicitamente como experimental e adicionar teste que falha se continuar sem chamadas fora de `_test.go`.

### [medium] F2 — Janela de expiração do endpoint não invalida sessões/túneis já admitidos

- **Arquivo/linha:** `remoteconnect/session_gate.go:110-168` (`AcceptResume`), `remoteconnect/host_runtime.go:188-211` (`ServeHTTP`), `remoteconnect/operations.go:204-241` (`Serve` lê `remoteSessionTTL = 30min` por frame mas não revalida `endpoint.ExpiresAt`).
- **Descrição:** `AcceptResume` valida o endpoint uma vez (`session_gate.go:131-135`, `153-155`) e depois a sessão vive até `remoteSessionTTL` (30 min), enquanto `Endpoint.MaxTTL` é 20 min (`endpoint.go:18`). `WithAuthorized` (`session_gate.go:193-214`) revalida `VerifyEndpoint(g.endpoint, ...)` a cada efeito — bom — mas a revalidação usa `g.endpoint`, que pode ter sido atualizado por `RefreshEndpoint` sem re-checar que o `grant` admitido ainda corresponde à *geração* atual além de `g.endpoint != record` na admissão. Na prática o dano é limitado (cada efeito revalida grant + endpoint + revalida `current != grant`), mas um endpoint expirado entre a admissão e o primeiro efeito só é pego no primeiro `WithAuthorized`, não na leitura do frame. Não é bypass: é defesa em profundidade incompleta.
- **Correção sugerida:** em `OperationRouter.Serve`, antes do loop (e/ou a cada N frames), revalidar `VerifyEndpoint(session.gate.endpoint, ...)` sob o lock do gate e encerrar a sessão se expirado; ou reduzir `remoteSessionTTL` para ≤ `MaxTTL` com comentário de acoplamento. Teste: admitir sessão com endpoint a 1s da expiração, avançar o relógio e assertar que o próximo efeito retorna `ErrRemoteAdmission`.

### [low] F3 — `ResumeHandler`/`PairingAndResumeHandler` confia no `wsadapter.Upgrade` do produto para compressão/máscara — contrato correto, mas sem teste de integração no Nexus

- **Arquivo/linha:** `remoteconnect/resume_handler.go:22-27` (contrato `BinaryUpgrade`), `remoteconnect/wsadapter/adapter.go:36-49` (`CompressionDisabled`, `SetReadLimit`, rejeição de não-binário).
- **Descrição:** O contrato documenta corretamente que o produto deve "enforce the requested subprotocol, disable compression, bound message allocation, validate frame masking". O `wsadapter` cumpre (desabilita compressão, `SetReadLimit`, rejeita `kind != MessageBinary`). O ponto fraco é que o Nexus compõe `wsadapter.Upgrade(remoteConnectSDKOrigin)` (`remote_connect_sdk.go:106`) e o `wsadapter` vive no SDK — se um produto futuro passar outro `BinaryUpgrade`, nada em tempo de compilação garante o contrato. O SDK mitiga com `maxBytes != MaxBinaryFrame` e checagem de subprotocolo dentro do `Upgrade` (`adapter.go:29-35`), o que é bom, mas a verificação de compressão/máscara depende do adapter.
- **Correção sugerida:** adicionar ao `wsadapter` um teste de fumaça que um peer malicioso enviando frame texto/comprimido tem a conexão fechada (já coberto em `adapter_test.go`? verificar cobertura), e no Nexus um teste de composição que assert `upgrade != nil` + origem exata. Não bloqueante.

### [low] F4 — `decodeSelectorFields`/`decodeOperationFields` alocam via `json.Decoder` sem limite prévio de taxa por IP — mitigado por slots + rate-limit do host, mas acoplamento implícito

- **Arquivo/linha:** `remoteconnect/resume_handler.go:53-70` (`maxPendingUpgrades = 16` slots), `remoteconnect/host_runtime.go:198-207` (60 req/min por geração), `remoteconnect/operations.go:128-143` (frame ≤ 64 KiB).
- **Descrição:** Cada frame é limitado (2 KiB selector, 64 KiB operação), upgrades pendentes limitados a 16, e o host limita a 60/min. Isso é adequado. O acoplamento implícito é que `ResumeHandler` sozinho (fora do `HostRuntime`) não aplica o 60/min — o comentário em `resume_handler.go:29-34` diz "the host must additionally rate-limit", e o Nexus cumpre via `handleRemoteConnectStream` → `host.ServeHTTP`. OK como está, mas frágil se outro produto montar o handler diretamente.
- **Correção sugerida:** documentar no `NewHostRuntime` que `ServeHTTP` é o único ponto de montagem suportado, ou exportar um `RateLimitedHandler` do SDK. Nota, não bloqueio.

### [low] F5 — `windows MoveFileEx` sem `MOVEFILE_WRITE_THROUGH` verificado + `darwin` depende de `nfx/go-keyring` (cgo/keychain) sem teste nesta máquina

- **Arquivo/linha:** `internal/core/security/remoteconnect_vault_windows.go:92-99`, `internal/core/security/remoteconnect_vault_native_darwin.go:19-21`.
- **Descrição:** O caminho Windows usa temp + `MoveFileEx` sem `REPLACE_EXISTING` (correto, preserva create-only) e trata `ERROR_ALREADY_EXISTS` → `ErrIdentityExists`. Correto. O `darwin` delega a `keychain` via `nfx/go-keyring`; o teste `remoteconnect_vault_native_darwin_test.go` só roda em `darwin` e não foi executado aqui (host Linux). Sem evidência de falha — apenas cobertura de plataforma não verificada por este revisor.
- **Correção sugerida:** rodar `GOOS=darwin go vet` + teste em runner macOS no CI antes de declarar paridade; registrar o resultado em `DEV/VERIFY.md`. O mesmo vale para o caminho `windows` (`remoteconnect_lock_windows_test.go` existe; não executado aqui).

### [note] N1 — `OwnerAPIPath` duplicado como const de compatibilidade no Nexus

- **Arquivo/linha:** `internal/control/web/remoteconnect_owner.go:6` com comentário "consume remoteconnect.OwnerAPIPath directly after the dependency update".
- **Descrição:** Duplicação intencional e documentada, com plano de convergência. Sem risco (mesmo valor literal). Apenas higiene: remover após o bump do SDK.

### [note] N2 — `remoteConnectStreamPath` duplicado como const de compatibilidade no Nexus

- **Arquivo/linha:** `internal/control/web/remoteconnect_stream.go:11` ("Replace the compatibility constant with remoteconnect.RemoteStreamPath when the reviewed SDK lands").
- **Descrição:** Mesma situação de N1; valor confere com `RemoteStreamPath = "/remote-connect/v1/stream"` (`resume_handler.go:16`). Higiene pós-bump.

### [note] N3 — Superfície `workspace.list` inclui `path` absoluto do servidor

- **Arquivo/linha:** `internal/control/web/remoteconnect_product.go:17-24`, `internal/control/workspace/workspace.go:18-25` (`Project.Path`).
- **Descrição:** `remoteWorkspaceList` retorna `projects.List()` integral, incluindo `path` (caminho absoluto no disco do host). É o mesmo DTO do `GET /api/v1/workspaces` legado, então não é regressão — mas vale decisão explícita do produto: um device viewer remoto precisa do path absoluto? Se for só para exibição, considerar projetar sem `path` (ou com basename) na operação remota para reduzir fingerprinting do filesystem em caso de launcher comprometido.
- **Correção sugerida (opcional):** decisão documentada do owner; se manter, um comentário na função explicando por que `path` é necessário ao launcher.

## Avaliação explícita dos itens (a)–(g)

### (a) Peer proof — OK, com ressalva F1

O caminho de produção **não** usa `PeerChallenge`/`DeviceProof` (código morto, ver F1). A autenticação real é mais forte e está correta:

1. **Selector** (`resume_handler.go:158-164`, `172-193`): JSON exato, sem campos extras/duplicados, limites de tamanho; o contexto oferecido é tratado como metadado não confiável.
2. **Reconstrução independente** (`session_gate.go:131-135`): `AcceptResume` reconstrói `NewPeerContext(record, hostKey, deviceKey, ...)` a partir do endpoint assinado atual, da chave de host pinada e da chave de device do grant ativo — e exige igualdade byte-a-byte com o oferecido (`expected != offered`), além de `grant.Scope != offered.Scope` → rejeita. Origem/TLS não são bypassáveis: `BindPeerTLS` (`channel_binding.go:35-106`) exige TLS 1.3, `NegotiatedProtocol == "iapro-remoteconnect/1"`, `!DidResume`, exporters RFC 8446 com labels direcionais distintos e confirmação mútua em ambas as direções; qualquer falha fecha o `NetConn` (`ok=false` → `conn.NetConn().Close()`).
3. **Pinning mútuo** (`peer_tls.go:51-121`): `DialPeerTLS` exige `pinned` de 32 bytes, rejeita `local.Equal(pinned)` (impede self-pin), pré-valida o certificado do servidor contra o pin **antes** de confiar no TLS (`readPeerCertificate` + `verifyPeerCertificate` com `RootCAs` = leaf pinado), e `VerifyConnection` revalida o pin do outro lado. Certificados efêmeros (24h, `NotBefore-2min`), EKU correto por papel, `IsCA` rejeitado, `CheckSignature` explícito, limite de 2048 bytes no prelude.
4. **Pairing** (`pairing_channel.go:42-164`): segredo do offer lido **somente dentro** do TLS já vinculado (`conn` após `AcceptPeerTLS` + `BindPeerTLS`); `consumePairingOffer` é atômico single-use (`delete(g.offers, id)` sob lock, `pairing_offer.go:121`), segredo errado não consome; aprovação owner via `OwnerApprovalQueue` com binding exato offer+device+scope+code (`owner_approval.go:117-137`, `ConstantTimeCompare` no digest em `pairing_offer.go:118` e no código em `owner_approval.go:130`).

**Bypass de origem/TLS?** Não encontrado. A origem exata `https://connect.nexus.iapro.club` é checada em duas camadas independentes: `validResumeUpgrade` exige `Origin` único e idêntico a `audience` (`resume_handler.go:123-133`) **e** o `wsadapter.Upgrade` exige o mesmo (`adapter.go:29`). O Nexus ainda prefixa com `handleRemoteConnectStream` que exige túnel ativo + `Host == extractTunnelHost(tunnel.URL)` (`remoteconnect_stream.go:16-29`). Relay ativo não é excluído pelo design (o próprio `peer.go:104` documenta: "This proves key possession over the transcript, not protection against an active relay") — mas relay exigiria o segredo do offer (só existe no QR local) + aprovação owner com comparação de código derivado do exporter TLS (`pairing_code`, `pairing_channel.go:24-32`), que o relay não consegue espelhar sem quebrar o binding.

### (b) Vault create-only, concorrência, lock interprocessos, godbus fail-open — OK

- **Create-only:** Linux (`remoteconnect_vault_native.go:148-173`): sob o lock, `Get` → se existe, retorna `"exists"` sem sobrescrever; se erro não-`missing`, `"error"`; `Set` só após ausência confirmada. `replace=false` no `CreateItem` do Secret Service (`remoteconnect_secretservice_linux.go:149`) como segunda barreira. Windows (`remoteconnect_vault_windows.go:55-101`): temp + `MoveFileEx` sem `REPLACE_EXISTING`; `ALREADY_EXISTS` → `ErrIdentityExists`. Darwin via keyring (não verificado aqui — F5).
- **Concorrência:** o lock é o mesmo `LockRemotePresence` (flock `LOCK_EX|LOCK_NB` em arquivo persistente, `remoteconnect_lock_unix.go:43-49`) para vault e para presença/run (`lockedRemoteConnectHost`, `internal/app/remote_connect_ownership.go:24-73`). O inode nunca é removido (comentário `remoteconnect_lock_unix.go:18-20`), então coordenação sobrevive a crashes. `lockNativeIdentityVault` espera com backoff de 25ms respeitando `ctx` (`remoteconnect_lock_unix.go:59-79`). Sem `O_NOFOLLOW` ausente: presente (`O_NOFOLLOW` no open, `remoteconnect_lock_unix.go:33`); stat valida uid/modo do dir e do arquivo (`:29`, `:39-42`). TOCTOU dir→file é estreito e o pior caso é erro fail-closed, não overwrite.
- **godbus fail-open?** Não. `nativeRemoteKeyringMissing` só mapeia o sentinel exato `errRemoteIdentityMissing` (`remoteconnect_secretservice_linux.go:21-23`), produzido **somente** após busca bem-sucedida e exaustiva com zero itens (`:95-101`). Qualquer erro D-Bus (`search`, `itemSecret`, `unlock`, `defaultCollection`) propaga como erro → `"error"` → `ErrIdentityVault` (`remoteconnect_vault_native.go:137-142`, `:157-169`). `defaultCollection` trata alias ausente como falha, não como missing (`:180-192`). `Get` com múltiplos itens tenta cada segredo e nunca retorna "missing" se houve erro (`:102-120`). `resolvePrompt` falha fechado em timeout/cancelamento/dismiss (`:224-263`). `Set` após `ctx.Err()` → `"uncertain"` → reconciliação por leitura que só confirma em igualdade byte-a-byte (`remoteconnect_vault_native.go:110-121`), nunca reescreve.
- **Ressalva menor (dentro do OK):** em `Get`, se o primeiro item legível for de um atacante que plantou um item com mesmos atributos, o vault retornaria o item do atacante (não há desempate além de "primeiro legível"). Impacto: `decodeIdentity` rejeita payload com `Version`/tamanho inválido → `ErrIdentityVault` fail-closed; um atacante com acesso ao Secret Service do usuário já pode ler o item legítimo de qualquer forma. Não é fail-open, mas vale nota.

### (c) Owner API fail-closed + CSRF/origin/local-session — OK

- **Fail-closed antes da instalação:** rota registrada incondicionalmente (`remoteconnect_owner.go:65-77`), mas o handler interno retorna 503 quando `owner == nil` (`:71-74`). `InstallRemoteConnect` recusa duplo-install e servidor fechado (`:39-43`, nexus-diff confirma `errRemoteConnectServerClosed` novo). Teste de rota ausente/sem host → 503 existe (`remoteconnect_install_test.go`, suíte web passou).
- **CSRF/origin:** a rota owner passa por `authMiddleware` (`remoteconnect_owner.go:69`): `ValidateOrigin` (`auth.go:212-214` → `CheckOrigin` → `originpolicy.Validate`), sessão obrigatória (`AuthenticateRequest`), `enforceControl` (viewer não muta), CSRF token para não-GET (`auth.go:505-536`). Em cima, `requireLocalTunnelOwner` exige sessão **não-remota** + `Host` loopback (`remote_owner.go:8-18`, `isLoopbackHost` em `auth.go:959-966` cobre `localhost`, `nexus.localhost`, IPs loopback). Grant remoto `controller` **não** alcança a owner API — correto por design (comentário `:6-7`).
- **SDK handler interno:** `owner_handler.go:39-57` revalida método, `Content-Type: application/json` exato, sem query/rawpath, `Cache-Control: no-store`, erros opacos (`fail` genérico, sem detalhe interno). `decode` limita a `MaxResumeSelectorBytes+1`. Scope validado contra allowlist do produto (`:83-86`, `:112`).
- **Observação:** `CheckOrigin` permite ausência de `Origin` para não-WebSocket sem Referer (`auth.go:194-201`) — mas a owner API passa por `AuthenticateRequest` (cookie de sessão HttpOnly) + CSRF para mutações, então CSRF via form cross-site sem Origin é bloqueada pelo token; GET `state` é leitura autenticada Same-Origin policy do browser. Sem bypass identificado.

### (d) Operações tipadas — OK, com nota N3

- **Allowlist exata:** `NewOperationRouter` exige nomes/scopes no regex `^[a-z][a-z0-9_.:-]{0,63}$`, sem duplicatas, 1–128 ops (`operations.go:70-96`). `Serve` só executa operação registrada **e** com `entry.scopes[grant.Scope]` (`:216-228`); qualquer outro caso responde `denied` com payload `null`. Envelope estrito: campos exatos, sem duplicata/trailing (`decodeOperationFields`, `:100-126`), `id` sequencial sem gaps/replays dentro da sessão (`req.ID != id` → encerra, `:211-213`). Resposta `denied/failed` sempre com payload `null` (`decodeOperationResponse` impõe, `:179-188`).
- **Payload injection:** o SDK valida apenas o envelope; o schema do payload é do handler do produto. `remoteWorkspaceList` (`remoteconnect_product.go:17-24`) exige `grant.Scope ∈ {viewer, controller}`, `RevokedAt == 0`, `payload == "null"` literal — qualquer payload não-`null` é negado. Sem injeção: o handler ignora o payload e lista via `projects.List()`. O `grant` vem de `WithAuthorized`, que revalida grant/endpoint sob lock a cada efeito (`session_gate.go:193-214`), e `current != grant` (comparação de struct, inclui `RevokedAt`) após revogação → `closeSession` + erro.
- **Vazamento viewer/controller:** `workspace.list` é registrado para ambos os scopes — decisão do produto, idêntica ao `GET /api/v1/workspaces` legado. O único delta de exposição é o `path` absoluto (N3).

### (e) Startup default ON — OK

- **Sem identidade → falha fechada, legado intacto:** `composeRemoteConnectHostWithVault` exige `localEnrollment(..., create=false)`; sem identidade → erro → `composeRemoteConnectForStartup` loga warn e retorna sem instalar (`remote_connect_sdk.go:136-140`); a rota stream retorna 503 (`remoteconnect_stream_route.go:11-19`) e a owner API 503 (`remoteconnect_owner.go:71-74`). O fluxo legado (publisher QR/tunnel) não é tocado — `InstallRemoteConnect` só substitui `remotePresence` quando instalado (`remoteconnect_owner.go:44`). Teste `TestRemoteConnectHostFollowsTunnelLifecycle` + suíte `internal/app` passaram.
- **Composição assíncrona com estado parcial:** o handler do diff adicionou `composeCtx.Err()` pós-compose → `host.Deactivate()` antes de instalar (`remote_connect_sdk.go:141-144`, nexus-diff) — fecha a janela onde o contexto expira entre `compose` e `Install`. `InstallRemoteConnect` sob `tm.mu` recusa `tm.closed` (`errRemoteConnectServerClosed`, nexus-diff) e, se o túnel já estava ativo, migra a presença para o host novo **após** cancelar a geração anterior (`startPresenceLocked` espera `previous` done antes de `Run`, `remote_presence.go:44-55`; o SDK `Run` faz withdrawal assinado no cancelamento, `publisher.go:116-123`). `host.Run` usa `runMu.TryLock` (single-flight) + `deactivateLocked` no cancel (`host_runtime.go:126-164`). Sem instalação parcial observável: ou instala geração completa (gate criado no primeiro `Publish` via `install`, `host_runtime.go:85-121`) ou 503.
- **Kill-switch:** `NEXUS_REMOTE_CONNECT_SDK=0` desabilita (`remoteConnectSDKEnabled`, `:31-33`). `Deactivate` é idempotente e nil-safe (`host_runtime.go:179-186`).

### (f) Registry client: repúdio/replay/sequence — OK

- **Assinatura:** `Publish`/`Withdraw`/`ChangeGrant` verificam localmente `VerifyEndpoint`/`VerifyWithdrawal`/`VerifyRegistryGrant` antes de enviar (`registry.go:81-83`, `:103-105`, `:123-125`) — o cliente nunca envia registro inválido por engano. Registros são Ed25519 pela chave de host enrolada; `VerifyAdvance` é o write-gate (`endpoint.go:141-148`).
- **Replay:** `Endpoint` tem `IssuedAt/ExpiresAt` com TTL ≤ 20 min e skew ≤ 30s (`validateEnvelope`, `endpoint.go:79-96`); `Sequence` > 0 e ≤ 2^53-1. `Resolve` impõe `record.Sequence >= minSequence` com floor persistido pelo host (`registry.go:177-179`). `RefreshInterval` 15 min < TTL 20 min; `RetryInterval` 1 min. `VerifyAdvance` exige `Sequence > previous` — replay de registro antigo é rejeitado pelo registry honesto.
- **Monotonicidade de verdade:** `SQLiteSequences.NextSequence` é `UPDATE ... SET sequence = sequence + 1 ... RETURNING` atômico em uma statement (`sequence.go:59-71`); linha ausente ou esgotada → erro fail-closed, sem recriação silenciosa (`RegisterNewIdentity` é `INSERT` puro, erro se existe, `:44-53`; `localEnrollment` trata DB-perdida-com-chave-existente como "administrative recovery required", `remote_enrollment.go:61-63`). `Publisher` usa o **mesmo** allocator para publish e withdraw (`publisher.go:62-84`), então withdraw sempre tem sequência maior. `SyncRevocations`/`SyncDeviceDiscovery` confirmam somente após sucesso de rede (`revocation.go:59-64`, `discovery_sync.go:31-43`); reconciler nunca restaura revogado (`discovery_reconciler.go:21-24`, Step processa revogações primeiro, `:70-80`).
- **Limite conhecido (documentado, não finding):** `grant.go:SignRegistryGrant` assina grants com TTL 5 min **sem nonce/sequência própria** — replay de um `allow` dentro da janela é possível contra um registry desonesto/comprometido, mas o registry é o próprio verificador da política de descoberta e tombstones de revoke são permanentes (`discovery_sync.go:12`, `devices.go:117-134` sem upsert). O threat model do SDK assume registry honesto-mas-curioso para disponibilidade; a segurança da sessão nunca depende do registry (sempre `AcceptResume` + grant local). Sem ação.

### (g) Segredos em logs/respostas/erros — OK

- **SDK:** `HostIdentity` tem `String`/`GoString` redacted e `MarshalJSON` que retorna erro (`identity.go:37-38`, `:161-163`); `PairingOffer` idem (`pairing_offer.go:34-36`); `PendingOwnerApproval`/`OwnerDevice` não contêm segredo (`owner_approval.go:35-41`, `host_runtime.go:273-279`); `Enrollment()` publica só `PublisherHash` (SHA-256 do token), nunca o token (`identity.go:56-62`). Erros de rede do registry são opacos (`"registry unavailable"`, `registry.go:71-74`). `owner_handler.go:100` exporta o segredo **somente** no corpo de `offer` (QR local) — nunca em `state` (`:67-76` só `devices/pending/pairable`). `LauncherURL` carrega o segredo no **fragmento** (`#rc1=`, `pairing_qr.go:34`), que não trafega em HTTP request — e o QR renderer não põe a URL em atributos/links/alt (`remote-qr.js:30-34`), valida origem exata e expira em ≤300s (`:10-17`). O painel React não guarda segredo em storage/href/logs (`remote-owner-panel.js:41`, `remote-owner-client.mjs` valida `launcher_url` contra `expectedOrigin` e rejeita origem estrangeira).
- **Nexus:** logs de compose só incluem `error` opaco (`remote_connect_sdk.go:138`, `:147` — erros do SDK são sentinelas sem material). `grep` por `Secret|secret|token|publisherToken` no SDK mostra segredos apenas em trânsito TLS (`pairing_channel.go:105-110`, com `clear(payload)` em `defer`) ou digests SHA-256. `deviceTokenMatches`/`pairingDigest` usam `ConstantTimeCompare`.
- **Ressalva:** `pairing_channel.go:118-123` — `PairingApproval` carrega `DevicePublicKey` (material público, não segredo) para o callback owner; correto.

## Declaração de escopo e limites

1. **Esta revisão foi produzida por um modelo LLM (Muse Spark 1.3) atuando como revisor independente de código. Não é revisão humana** e não substitui aprovação de um engenheiro de segurança ou auditoria criptográfica formal.
2. **O que foi verificado:** leitura linha-a-linha dos arquivos citados, ambos os diffs, e execução das suítes `remoteconnect`, `internal/core/security`, `internal/app` (foco) e `internal/control/web` (foco) — todas verdes nesta máquina.
3. **O que esta revisão NÃO cobre:**
   - Teste em hardware real / keyring de produção (Secret Service GNOME/KWallet, macOS Keychain, DPAPI Windows) — caminhos `darwin`/`windows` avaliados só por leitura (F5).
   - Auditoria criptográfica formal das construções (Ed25519, exporters TLS 1.3, KDF de `DeviceID`) — avaliado padrão de uso e checagem de erros, não provas de segurança.
   - Transporte TLS em produção (Quick Tunnel Cloudflare, registry `connect.nexus.iapro.club`): pinning, rotação de chaves do registry e política de `MaxClockSkew` assumem relógio e DNS íntegros; NTP/DNS spoofing estão fora do escopo.
   - `ui/react` vendorizado avaliado por leitura + testes unitários existentes; sem teste de XSS/DOM em browser real.
   - Concorrência sob carga (race detector na suíte completa do Nexus não foi re-executado aqui; o SDK passou sem `-race` neste ciclo — a suíte focada passou, mas `go test -race ./remoteconnect/` é recomendado antes do bump).
4. **Recomendação antes do bump da pseudo-versão:** `go test -race ./remoteconnect/...` no worktree do SDK + `GOOS=windows go build` / teste `darwin` em CI para F5, e decisão documentada sobre N3.

## Referências de arquivo (índice rápido)

- Handshake/admissão: `remoteconnect/peer.go`, `peer_tls.go`, `channel_binding.go`, `session_gate.go:110-168`, `resume_handler.go:49-164`, `resume_admission.go`, `client_peer.go`.
- Pairing: `remoteconnect/pairing_channel.go`, `pairing_offer.go`, `pairing_qr.go`, `owner_approval.go`, `owner_handler.go`.
- Registry/sequência: `remoteconnect/registry.go`, `publisher.go`, `sequence.go`, `grant.go`, `revocation.go`, `discovery_reconciler.go`, `discovery_sync.go`, `endpoint.go`, `devices.go`.
- Nexus: `internal/app/remote_connect_sdk.go`, `remote_connect_ownership*.go`, `remote_enrollment.go`, `internal/control/web/remoteconnect_{owner,stream,stream_route,product}.go`, `remote_presence.go`, `remote_owner.go`, `internal/core/security/remoteconnect_{vault_native,secretservice_linux,lock_unix,vault_windows}.go`, `web/vendor/sdk-react/remote-{qr,owner-client,owner-panel,launcher}.js`.
