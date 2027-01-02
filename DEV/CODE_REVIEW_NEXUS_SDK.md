# Code Review — SDK Remote Connect (release/v1.0.0)

**Data:** 2026-12-09
**Escopo de commits:** `52646490..HEAD` (worktree `/projetos/nexus`)
**Commits revisados:**
- `203ddb38` fix(web): serialize remote host installation with tunnel generations and shutdown
- `b7ecdd53` fix(security): fence remote host and offline owner mutations with installation lock
- `4a2d77e5` feat(agents): make the SDK flow the default remote access path

**Arquivos revisados (foco):** `internal/app/remote_connect_sdk.go`, `remote_connect_ownership{,_native,_other}.go`, `remote_connect_ownership_test.go`, `remote_connect_sdk_test.go`, `internal/app/core.go` (contexto), `internal/control/web/remoteconnect_owner.go`, `remoteconnect_install_test.go`, `remoteconnect_stream.go`, `remoteconnect_stream_route.go`, `remoteconnect_product.go`, `routes.go`, `server.go`, `api_contracts.go`, `remote_presence.go` (contexto), `internal/core/security/remoteconnect_secretservice_linux.go`, `remoteconnect_vault_native{,_darwin}.go`, `remoteconnect_lock_{unix,windows}.go` + testes.

**Veredito:** a mudança de composição está estruturalmente coerente e não encontrei bypass de autenticação nem corrupção de dados comprovada. Porém há **4 achados ALTO**, sendo dois de confiabilidade/segurança operacional (prazo de composição ineficaz, corrida real pelo lock de instalação) e dois de garantia (o controle de segurança central do commit tem 0% de cobertura). **Nenhum CRÍTICO.**

---

## Respostas diretas às perguntas

### 1. Data race entre composição assíncrona, `remoteConnectMu` e `tm.presenceHost`?

**Não há data race no sentido do memory model do Go.** Verifiquei todos os acessos:

- `tm.presenceHost`, `presenceCancel`, `presenceDone` só são escritos em `startPresenceLocked`/`cancelPresenceLocked` (`internal/control/web/remote_presence.go:31-70`), e **todos** os chamadores seguram `tm.mu` (`handlers_tunnel.go:115`, `:309`, `remoteconnect_owner.go:45-49`, `Shutdown` em `server.go:817-845`).
- `s.remotePresence` é escrito em `InstallRemoteConnect` sob `tm.mu` (`remoteconnect_owner.go:44`) e lido sob `tm.mu` (`handlers_tunnel.go:115,309`).
- `s.remoteConnect`/`s.remoteConnectOwner` são escritos sob `remoteConnectMu.Lock()` e lidos sob `RLock()` (`remoteconnect_owner.go:13-17,37-43`).
- Ordem de locks é consistente: `tm.mu → tunnel.mu` e `tm.mu → remoteConnectMu`. Não achei caminho `remoteConnectMu → tm.mu` (o snapshot libera o RLock antes de servir) nem `tunnel.mu → tm.mu` (`trackTunnelExit` solta `tunnel.mu` antes do `OnExit`).
- `go test -race` nos pacotes e testes afetados passou.

**O que existe é uma corrida lógica (TOCTOU), não de memória:** ver **A-02** — o lock de instalação pode ser "roubado" por uma requisição owner offline exatamente na janela em que `Run` ainda não o adquiriu.

### 2. Resource leaks

- **Sim, há vazamento por bloqueio sem deadline no cliente D-Bus.** `defaultCollection()` (`remoteconnect_secretservice_linux.go:184`), o `Prompt` em `resolvePrompt()` (`:242`) e o `Close` de sessão (`:160`) usam `dbus.Call`, que internamente usa `context.Background()`. O `ctx` de 30 s de `composeRemoteConnectForStartup` não interrompe esses `Call`s, então a goroutine de composição pode ficar presa para sempre com a conexão D-Bus aberta. Ver **A-01**.
- Fechamento de `*dbus.Conn` nos caminhos de erro de `openNativeIdentityKeyring` está correto (`:67-89`): todos fecham antes de retornar. `runRemoteVaultOperation` fecha via `defer store.Close()` (`:135,161`). Único furo: `open` retornando `(store, err)` simultâneos deixa o store aberto (B-03, teórico).
- Goroutines presas: além de A-01, a goroutine de `startPresenceLocked` espera `<-previous` **sem deadline** (`remote_presence.go:47-49`). Se uma geração anterior nunca retornar, a nova fica presa e `presenceDone` nunca fecha, o que trava o `Server.Shutdown` até o deadline.

### 3. Fail-open

- Não encontrei caminho que mantenha autenticação/admissão parcialmente aberta. `InstallRemoteConnect` recusa host/owner parcial, recusa após `tm.closed` e recusa segunda instalação (`remoteconnect_owner.go:24-50`).
- O `HostRuntime.ServeHTTP` do SDK falha fechado (503) quando não há geração ativa, então `presenceHost` "stale" após falha de `Run` não vira admissão indevida.
- **Ponto de atenção de integridade (fail-open de escrita):** `secretServiceKeyring.Set` pode retornar sucesso sem ter persistido um item novo (M-01).
- **Ponto de atenção operacional:** falha de presença é silenciosa (M-04) e `system/info` reporta "SDK ativo" só porque o host foi instalado (`routes.go:128`, `api_contracts.go:26`).

### 4. Erros do godbus / erros engolidos

- `resolvePrompt` ignora o resultado da type assertion de `Completed` e trata formato inesperado como sucesso (M-02).
- `startPresenceLocked` descarta o erro de `p.Run` no log (`remote_presence.go:53-55`): perde justamente lock-busy, `ErrRemoteAdmission`/`blocked` permanente e falha de **withdrawal assinado** — este último afeta a garantia de revogação.
- `openNativeIdentityKeyring` devolve erros crus do godbus, sem contexto de operação; `Get` devolve apenas o `lastErr` do último item.
- `Close` ignora erros de `Session.Close` e de `conn.Close` em parte dos caminhos.

### 5. Test coverage — resumo

Medido com `go test -cover` (detalhes na seção "Cobertura"):

| Símbolo | Cobertura |
|---|---|
| `composeRemoteConnectHost` | **0%** |
| `composeRemoteConnectForStartup` | **0%** |
| `remoteConnectSDKEnabled` (kill switch) | **0%** |
| `lockRemoteConnectInstallation` | **0%** |
| `registerRemoteConnectOwnerRoutes` | **0%** |
| `openNativeIdentityKeyring`/`Get`/`Set`/`search`/`defaultCollection`/`itemSecret`/`unlock`/`resolvePrompt`/`Close` | **0%** |
| `InstallRemoteConnect` | 100% |
| `startPresenceLocked` | 89,5% |

Ou seja: **todo o wiring novo de produção** (injeção do lock OS + orquestração assíncrona + kill switch) e **todo o cliente Secret Service** não têm teste em CI.

---

## Achados

### ALTO

#### A-01 — `dbus.Call` sem contexto derrota o deadline de 30 s e prende a goroutine de composição

**Arquivos:** `internal/core/security/remoteconnect_secretservice_linux.go:184`, `:242`, `:160`
**Também afeta:** `internal/app/remote_connect_sdk.go:126-151` (orquestração assíncrona)

**Problema:** `Object.Call` do godbus usa `context.Background()` (confirmado em `godbus/dbus/v5@v5.2.2/object.go:33-35`). O caminho de leitura no startup é `composeRemoteConnectHost → localEnrollment → LoadIdentity → vault.Load → runRemoteVaultOperation("load") → Get → search → defaultCollection`, e a **primeira** chamada desse caminho (`ReadAlias`) não tem deadline. Se o Secret Service aceitar a conexão e não responder, a goroutine de `composeRemoteConnectForStartup` fica presa indefinidamente: o `composeCtx` de 30 s expira mas não interrompe o `Call`, o host nunca é instalado, e a conexão D-Bus + goroutine vazam até o processo morrer. O comentário de `resolvePrompt` ("never waits past the caller deadline", `:222-223`) é falso nesse ponto.

**Correção sugerida:**
```go
func (k *secretServiceKeyring) defaultCollection(ctx context.Context) (dbus.ObjectPath, error) {
    var path dbus.ObjectPath
    err := k.service.CallWithContext(ctx, secretServiceIface+".ReadAlias", 0, "default").Store(&path)
    ...
}
// resolvePrompt:
if call := promptObject.CallWithContext(ctx, secretPromptIface+".Prompt", 0, "org.freedesktop.secret.prompt"); call.Err != nil { ... }
// Close: use um ctx curto e próprio (ex.: 2s) para Session.Close
```
Propagar `ctx` em `defaultCollection` e `Set`/`Get`/`search`. Adicionalmente, dar à goroutine de composição um watchdog real (ou aceitar explicitamente o vazamento e documentá-lo como risco residual, não como "deadline").

---

#### A-02 — Corrida real pelo lock de instalação: presença pode nunca publicar, sem retry e sem diagnóstico

**Arquivos:** `internal/app/remote_connect_ownership.go:33` (`Run`), `:63-70` (`ownerHandler`); `internal/control/web/remote_presence.go:44-56`; `web/vendor/sdk-react/remote-owner-panel.js:76` (`pollMs = 1500`)

**Problema:** o mesmo lock OS protege duas vidas muito diferentes:
- `Run` adquire o lock **uma vez, sem retry**, e falha imediatamente se estiver ocupado (`:33-37`).
- `ownerHandler` adquire o lock **por requisição** sempre que `h.running == false` (`:63-69`).

`h.running` é `false` na janela entre o spawn da goroutine em `startPresenceLocked` e a aquisição do lock em `Run`. O painel owner do produto faz `GET /state` a cada **1,5 s** (`RemoteOwnerPanel` é renderizado na mesma aba que tem o botão de iniciar túnel — `web/src/features/settings/RemoteAccessTab.tsx:97,343,478`). Se um poll estiver segurando o lock no exato instante em que `Run` tenta adquiri-lo, `Run` retorna erro, a presença **não publica**, não há retry (o tunnel lifecycle só chama `startPresenceLocked` em start/attach), e o erro é descartado no log (M-04). O túnel continua "ativo" e `system/info` continua reportando SDK instalado.

Consequência: perda silenciosa e permanente de presença remota para aquela geração de túnel, acionada pelo próprio polling da UI. É fail-closed (o SDK devolve 503), portanto não é bypass — mas é indisponibilidade silenciosa.

**Correção sugerida (duas frentes):**
1. `Run` deve aguardar o lock com deadline/retry, como o vault faz:
```go
release, err := lockWithRetry(ctx, h.lock, 5*time.Second) // 25ms polling ou flock bloqueante com timeout
```
2. O caminho owner offline não deve poder "ganhar" de uma presença em start. Opções: marcar `starting` em `h` antes de spawnar `Run` e fazer o owner handler esperar `running`/`starting` sob `ctx`, ou usar dois locks (um de presença, um de mutação offline) com ordenação explícita.

Além disso, ao falhar `Run`, limpar `tm.presenceHost` e registrar estado para `system/info`.

---

#### A-03 — O wiring de produção novo tem 0% de cobertura; os testes bypassam o wrapper

**Arquivos:** `internal/app/remote_connect_sdk.go:40-65`, `:126-152`; `internal/app/remote_connect_sdk_test.go:26,59`

**Problema:** `go test -cover` mostra `composeRemoteConnectHost` 0%, `composeRemoteConnectForStartup` 0%, `remoteConnectSDKEnabled` 0%, `lockRemoteConnectInstallation` 0%. Os testes existentes chamam `composeRemoteConnectHostWithVault` diretamente, que **não** instala `lockedRemoteConnectHost` nem o `ownerHandler`. Portanto:
- uma regressão que remova o wrap de lock (ou passe o `dir` errado, ou esqueça `ownerHandler`) passa em toda a suíte;
- não há teste para: `ctx` cancelado antes do start; `composeCtx` expirando após composição (deve chamar `Deactivate`); `InstallRemoteConnect` falhando (deve chamar `Deactivate`); instalação durante `tm.starting`; kill switch.

O commit `b7ecdd53` introduz justamente o controle de segurança que o commit descreve ("fence remote host and offline owner mutations") e ele não é exercitado de ponta a ponta — o teste em `remote_connect_ownership_test.go` injeta um `sync.Mutex` fake e nunca prova que `composeRemoteConnectHost` usa `lockRemoteConnectInstallation(dir)`.

**Correção sugerida:** adicionar testes com dependências injetáveis para `composeRemoteConnectHost` (função `lock` como parâmetro, como já se faz com `vault`), cobrindo:
```go
// 1) kill switch: t.Setenv("NEXUS_REMOTE_CONNECT_SDK", "0") => false
// 2) ctx já cancelado => nenhum goroutine/host
// 3) composição ok + tempo esgotado => host.Deactivate() chamado e Install não chamado
// 4) Install recusa => host.Deactivate() chamado
// 5) host/owner devolvidos são *lockedRemoteConnectHost e o lock é o real (dir de temp)
```

---

#### A-04 — Cliente Secret Service (Linux) sem nenhuma cobertura em CI

**Arquivo:** `internal/core/security/remoteconnect_secretservice_linux.go` (arquivo inteiro)

**Problema:** `openNativeIdentityKeyring`, `Get`, `Set`, `search`, `defaultCollection`, `itemSecret`, `unlock`, `resolvePrompt` e `Close` estão todos em **0%**. O único teste que toca o código real é `TestRemoteIdentityVaultLiveSecretService`, gated por `NEXUS_TEST_REMOTE_NATIVE_VAULT=1` (`remoteconnect_vault_native_test.go:171-173`), que não roda em CI. Isso significa que os contratos mais sensíveis — fechar a conexão em **todos** os caminhos de erro, tratar sessão estrangeira, prompt dismissado/timeout, e a semântica create-only — não são verificados por teste automatizado. O doc de integração já registra "native calls are not consistently cancellable" e "Set is upsert", mas nenhum teste impede regressão.

**Correção sugerida:** extrair uma interface fina sobre as chamadas D-Bus (ex.: `dbusCaller`) e testar a lógica de `Get`/`Set`/`resolvePrompt` com um fake, cobrindo: item vazio, sessão estrangeira, prompt dismissado, timeout, erro de conexão e `Close` idempotente. Não é necessário um barramento real.

---

### MÉDIO

#### M-01 — `Set` pode reportar sucesso sem persistir um item novo (create-only não verificado)

**Arquivo:** `internal/core/security/remoteconnect_secretservice_linux.go:146-152`

**Problema:** `CreateItem` devolve `(item, prompt)`, mas o código só resolve o prompt e retorna `nil`. Se a implementação devolver `item == ""` com `prompt == "/"` (ou devolver o item de uma identidade antiga), `Set` retorna sucesso sem ter criado nada. Em `createRemoteIdentity` isso vira `Status "ok"` (`remoteconnect_vault_native.go:100-102`) e o `enrollment` é registrado como criado — a instalação pode ficar com sequência registrada e identidade diferente da esperada.

**Correção sugerida:** validar `item` e, para garantir create-only de ponta a ponta, reler o item (`GetSecret` do path retornado) e comparar bytes:
```go
if item == "" || item == "/" {
    return errors.New("secret service did not create the item")
}
if err := k.resolvePrompt(ctx, prompt); err != nil { return err }
stored, err := k.itemSecret(ctx, item)
if err != nil || !bytes.Equal(stored, payload) { return errors.New("secret service stored a different value") }
```

#### M-02 — `resolvePrompt` trata `Completed` malformado como sucesso

**Arquivo:** `internal/core/security/remoteconnect_secretservice_linux.go:253`
```go
dismissed, _ := signal.Body[0].(bool)
```
Se o corpo vier com tipo inesperado, `dismissed` fica `false` e o método retorna `nil` (sucesso) mesmo sem saber o resultado. O contrato declarado é "unresolved prompt fails closed" (`:222-223`).

**Correção:**
```go
dismissed, ok := signal.Body[0].(bool)
if !ok {
    return errors.New("secret service prompt returned an invalid completion")
}
```

#### M-03 — Shutdown × composição assíncrona: goroutine não é cancelada/aguardada antes de fechar o store

**Arquivos:** `internal/app/core.go:101,192-215`; `internal/app/remote_connect_sdk.go:133-151`; `internal/app/control_cmd.go:241`

**Problema:** `control_cmd.go` chama `core.Start(context.Background())`, então `composeCtx` não é cancelado quando o Core para. `InstallRemoteConnect` falha fechado via `tm.closed`, mas a goroutine pode estar em `localEnrollment`/consultas ao `Store` no momento em que `nexus.Default().Shutdown()` fecha o SQLite (`core.go:212`). Não é crash (`database/sql` devolve `ErrDBClosed`), mas é violação de ciclo de vida e gera logs/erros espúrios; com keyring bloqueante, a goroutine pode sobreviver ao processo lógico.

**Correção sugerida:** derivar a composição de um contexto cancelável do Core (não do `ctx` do `Start`) e aguardar (`sync.WaitGroup`) antes de `nexus.Default().Shutdown()`. Em `desktop`, o `cancel()` já existe; em `control_cmd`, criar um ctx cancelável e cancelá-lo no handler de sinal.

#### M-04 — Falha de presença é engolida e o estado fica inconsistente

**Arquivos:** `internal/control/web/remote_presence.go:53-55`; `internal/app/remote_connect_sdk.go:150`; `internal/control/web/routes.go:128`; `internal/control/web/api_contracts.go:26`

**Problema:** `slog.Warn("remote connect presence synchronization ended with an error")` **não inclui o erro**. Para a nova rota default-on, isso oculta: lock busy (A-02), `ErrRemoteAdmission`/`blocked` permanente do SDK, e falha de withdrawal assinado (que enfraquece a garantia de revogação). Não há health, retry, nem limpeza de `tm.presenceHost`; e `system/info` expõe `remote_connect_sdk: host != nil` (instalado), não "presença ativa".

**Correção sugerida:**
```go
if err := p.Run(ctx, address, nil); err != nil && !errors.Is(err, context.Canceled) {
    slog.Warn("remote connect presence synchronization ended with an error", "error", err)
}
```
Mais: distinguir `withdrawal failed` (nível error), limpar `presenceHost` com `tm.mu`, e expor estado real (installed/running/degraded) no system info. Um retry bounded no `p.Run` também cobre falhas transitórias de rede do publisher.

#### M-05 — `TestCoreLifecycle` deixou de ser hermético com o default-on

**Arquivo:** `internal/app/core_test.go:10-26`

**Problema:** `NewCore` + `Start` agora sempre tentam compor o SDK (default ON). O teste usa `config.DataDir()` real e, portanto, o **Secret Service/Keychain real** da máquina; se houver identidade enrolada no host de desenvolvimento, ele também cria um `RegistryClient` real e instala o host no servidor de teste. Riscos: prompt de desbloqueio de keyring durante `go test`, contenção com uma instância Nexus em execução no lock de instalação, e goroutine de composição viva até 30 s após o teste.

**Correção sugerida:**
```go
t.Setenv("NEXUS_REMOTE_CONNECT_SDK", "0")
t.Setenv("NEXUS_DATA_DIR", t.TempDir())
```
(e um teste separado para o caminho default-on, com vault/lock injetados).

#### M-06 — `ownerHandler` segura `h.mu` durante todo o request; pode estourar o budget de shutdown

**Arquivo:** `internal/app/remote_connect_ownership.go:57-71`; `internal/app/core.go:204-212`

**Problema:** o handler faz `h.mu.Lock(); defer h.mu.Unlock()` e só então `owner.ServeHTTP`. Isso serializa **todas** as requisições owner (o painel faz polling) e, mais grave, o `defer` de `Run` (`:40-47`) precisa de `h.mu` para chamar `release()`. Se uma requisição owner estiver em andamento (ex.: SQLite lento/fsync), `Run` não retorna → `presenceDone` não fecha → `Server.Shutdown` espera até o ctx de 3 s → `Core.Stop` retorna erro **antes** de `nexus.Default().Shutdown()` (`core.go:206-212`), deixando store e serviços de background sem fechamento. O mesmo risco existe com `cancelPresenceLocked` → `Deactivate()` sob `tm.mu` (`server.go:818-820`) se o SDK violar o contrato de não bloquear.

**Correção sugerida:** manter o lock de instalação durante o request, mas **não** segurar `h.mu` durante `ServeHTTP`. Para preservar "esperar request em voo antes de liberar ownership", usar contador de in-flight + `sync.Cond`/`WaitGroup`:
```go
h.mu.Lock()
h.inflight++
h.mu.Unlock()
defer func() {
    h.mu.Lock(); h.inflight--; h.cond.Broadcast(); h.mu.Unlock()
}()
// release() no Run aguarda h.inflight == 0 com deadline
```

#### M-07 — Lock de instalação no Windows é assimétrico em relação ao Unix

**Arquivo:** `internal/core/security/remoteconnect_lock_windows.go:16-35`

**Problema:** ao contrário do par Unix (`remoteconnect_lock_unix.go:21-49`), o Windows:
1. não valida privacidade/ownership do diretório nem do arquivo de lock;
2. não protege contra reparse point/symlink no arquivo de lock (equivalente a `O_NOFOLLOW`);
3. **nunca retorna `errRemotePresenceLockBusy`** — devolve um erro genérico. Como `lockNativeIdentityVault` (`remoteconnect_lock_unix.go:59-78`) depende de `errors.Is(err, errRemotePresenceLockBusy)` para o retry, no Windows o comportamento de contenção é diferente (falha imediata, mensagem enganosa).
4. O vault Windows (`remoteconnect_vault_windows.go:58-101`) **não** usa o lock de instalação no `Create`, então o fencing cross-process é só parcialmente equivalente entre plataformas.

Como o lock é o controle central do commit `b7ecdd53` e Windows é plataforma suportada, isso merece correção antes de declarar paridade. **Correção:** replicar as checagens (ACL/owner via `GetSecurityInfo`, `FILE_FLAG_OPEN_REPARSE_POINT`, `GetFinalPathNameByHandle`), retornar um erro tipado de "busy" e mapear isso no retry; decidir e documentar se `vault.Create` no Windows deve ou não tomar o lock.

---

### BAIXO

**B-01 — Kill switch só aceita o literal `"0"`.** `internal/app/remote_connect_sdk.go:32`: `os.Getenv(...) != "0"` significa que `NEXUS_REMOTE_CONNECT_SDK=false`, `no` ou `off` **ativam** o SDK. Para um switch de recuperação, é uma armadilha. Use parse booleano explícito (`0|false|no|off`) ou um allowlist `1|0` documentado.

**B-02 — Comentário da assinatura D-Bus está errado.** `remoteconnect_secretservice_linux.go:37-44` diz "signature (ohaay)", mas os campos `Session(o), Parameters(ay), Value(ay), ContentType(s)` produzem `oayays`. O comentário convida um "fix" futuro que quebraria o wire format. Corrigir o comentário.

**B-03 — `runRemoteVaultOperation` pode vazar o keyring.** `remoteconnect_vault_native.go:131-134` e `:157-160`: `if err != nil || store == nil { return ... }` não fecha `store` quando `open` devolve ambos não-nulos. Fechar defensivamente:
```go
if store != nil { defer store.Close() }
if err != nil || store == nil { return errorResponse }
```

**B-04 — TOCTOU em `LockRemotePresence` (Unix).** `remoteconnect_lock_unix.go:28-33`: `Lstat(dataDir)` e depois `Open(dataDir/...)`; só o componente final tem `O_NOFOLLOW`. Um ancestral/diretório trocado entre as duas chamadas escapa da validação (exige escrita no diretório pai). Abrir o diretório com `O_DIRECTORY|O_NOFOLLOW` e usar `openat`, ou documentar o risco. Também não há checagem de filesystem local (relevante para flock em NFS).

**B-05 — Assert de ordenação fraco no teste de transferência.** `remoteconnect_install_test.go:181-185`: o `select` sobre `oldDone` só é confiável porque `next.started` é fechado depois de `previous`; a asserção não prova diretamente que a nova geração esperou. Um teste mais forte gravaria se `next.Run` iniciou antes de `old` retornar.

**B-06 — `lockedRemoteConnectHost.Run` sem guarda de nil.** `remote_connect_ownership.go:51`: se `h.RemoteConnectHost == nil`, há nil deref. Construção interna garante não-nil hoje; adicionar `if h.RemoteConnectHost == nil { ... }` barato.

**B-07 — Formato de erro inconsistente no owner API.** `remote_connect_ownership.go:60,66` usa `http.Error` (texto), enquanto o `ownerHandler` do SDK responde JSON (`Content-Type: application/json`). O cliente da UI pode tratar de forma diferente um 503 de ownership. Usar o mesmo envelope JSON.

**B-08 — Comentários/documentação contradizem o default-on.** `remote_connect_sdk.go:35-39` ("explicit opt-in path"), `:123-124` ("when explicitly enabled"), `api_contracts.go:24-25` ("legacy tunnel/QR flow remains the default"), `remoteconnect_owner.go:19-21` ("asynchronous opt-in path"), e `REMOTE_CONNECT_INTEGRATION.md` (nova seção diz "No change to the legacy default" enquanto o restante registra default-on). Risco de regressão por leitura errada do contrato.

**B-09 — Diagnóstico pobre em erros do vault.** `Get` devolve apenas o `lastErr` do último item (perde a primeira causa) e `openNativeIdentityKeyring` devolve erros crus sem wrap (`:67-89`). Envolver com `fmt.Errorf("secret service open session: %w", err)`.

**B-10 — Rota owner e kill switch sem teste.** `registerRemoteConnectOwnerRoutes` 0%: não há teste de que a rota responde 503 antes da instalação e que `authMiddleware`/CSRF/`requireLocalTunnelOwner` estão de fato na frente do handler SDK. Adicionar teste de rota com `httptest` (host nil → 503; host instalado + sessão local → 200).

---

## Cobertura detalhada (medida)

```
go test -cover ./internal/app -run 'TestComposeRemoteConnect|TestRemoteConnectInstallationOwnership'
  remote_connect_ownership.go:24  Run                       80.0%
  remote_connect_ownership.go:54  ownerHandler              85.7%
  remote_connect_ownership_native.go:7 lockRemoteConnectInstallation 0.0%
  remote_connect_sdk.go:31  remoteConnectSDKEnabled          0.0%
  remote_connect_sdk.go:40  composeRemoteConnectHost         0.0%
  remote_connect_sdk.go:126 composeRemoteConnectForStartup   0.0%
  remote_connect_sdk.go:70  composeRemoteConnectHostWithVault 69.7%

go test -cover ./internal/core/security
  remoteconnect_lock_unix.go:21 LockRemotePresence 73.1%
  remoteconnect_lock_unix.go:59 lockNativeIdentityVault 75.0%
  remoteconnect_vault_native.go:123 runRemoteVaultOperation 71.1%
  remoteconnect_secretservice_linux.go:57..264            0.0% (todos)
  remoteconnect_vault_native.go:59 Load                    0.0%
  remoteconnect_vault_native.go:88 Create                  0.0%

go test -cover ./internal/control/web -run 'RemoteConnect|InstallRemoteConnect|Tunnel'
  remoteconnect_owner.go:24  InstallRemoteConnect           100%
  remoteconnect_owner.go:65  registerRemoteConnectOwnerRoutes 0.0%
  remoteconnect_stream.go:16 handleRemoteConnectStream      100%
  remote_presence.go:31      startPresenceLocked            89.5%
```

---

## Verificações executadas

- `go vet ./internal/app/ ./internal/control/web/ ./internal/core/security/` — sem achados (Linux).
- `go test -race -count=1 ./internal/control/web/ -run 'RemoteConnect|InstallRemoteConnect'` — ok.
- `go test -race -count=1 ./internal/app/ -run 'RemoteConnect|Ownership'` — ok.
- `go test -count=200 ./internal/control/web/ -run TestInstallRemoteConnectTransfersReadyTunnel` — ok.
- `go test -count=100 ./internal/app/ -run TestRemoteConnectInstallationOwnership` — ok.
- `go test ./internal/core/security/ ./internal/control/web/` — ok.
- Cross-compile `GOOS=windows` e `GOOS=darwin` para `internal/app` e `internal/core/security` — ok (cache limpo).

Não medi performance/O(n²) (fora do escopo v1).

---

## Observações fora do escopo estrito

- O SDK pinado (`v0.0.0-20261207165404-e38612070f4c`) tem um comportamento relevante para a operação: `HostRuntime.install` marca `h.blocked = true` permanentemente em erro transitório de `RefreshEndpoint` (`$GOMODCACHE/.../remoteconnect/host_runtime.go:96-104`). O Nexus não tem retry/recovery e continua reportando SDK ativo — reforça a necessidade de M-04 (estado real + retry).
- `publisher.Run` faz withdrawal com `context.WithoutCancel` e devolve erro se a retirada falhar; como esse erro é descartado em `remote_presence.go:54`, a única evidência de falha de revogação desaparece.
- A decisão default-on está registrada como decisão do owner em `DEV/VERIFY.md` e no doc de integração; o review não contesta a decisão, mas os gates de review independente do SDK continuam pendentes conforme o próprio doc.