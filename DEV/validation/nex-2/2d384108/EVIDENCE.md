# Evidência NEX — SHA local `2d384108`

**Source SHA:** `2d384108d6e06afb7ffefdf6a8a3f843fdf3fcd6`  
**Data:** 30/12/2026  
**Escopo:** reexecução P2/P3 no shell Web e smoke parcial do HUD GTK3 no Wayland real deste host.

## P2 — Presence

- E2E passou: 100 ciclos e 204 toggles; painel lazy ausente no início e carregado após abrir; banner offline verificado; zero erros de página, console ou requisição.
- Resumo e capturas Web em [p2-presence](p2-presence/).
- As capturas são do shell Web do fixture E2E. Não são capturas do HUD nativo.

## P3 — Guardian e Model Watch

- E2E passou: `/api/v1/nex/events` e `/api/v1/nex/models/watch` retornaram `401` sem autenticação e `200` autenticados; Privacy Mode ativo, revisão `1`, freshness `FRESH`, zero erros de página, console ou requisição.
- Resumo e capturas Web em [p3-guardian](p3-guardian/).
- A integração no workflow usa diretórios por SHA e `run_id`; o workflow foi validado localmente, mas esta alteração ainda não tem execução remota de CI.

## HUD Linux Wayland

- O frontend e o binário Linux amd64 foram construídos para este SHA. O registro local de build, o digest do binário e o resumo de runtime estão em [native-linux-wayland](native-linux-wayland/).
- Na sessão Wayland real, o processo permaneceu vivo por 8 segundos e concluiu configure/ack e commits da superfície, sem erro de protocolo. Isso comprova apenas inicialização e comunicação Wayland.
- A sonda no compositor headless GNOME 50 bloqueou antes de iniciar o HUD: o cliente GTK de fundo não recebeu o clique de calibração. Nenhum ciclo de popup foi completado.
- A captura da janela foi negada pelo GNOME Shell (`ScreenshotWindow: AccessDenied`); `grim` não funciona neste compositor. Revisão visual, transparência, foco, hit regions, arraste e click-through continuam sem evidência.
- O resultado nativo é parcial e não libera o gate `runtime_qa` nem `hud_integration`.

## Soak de 72 horas

A execução antiga do SHA `3c94036fc1f6e376a58285032b00dba68a0d0fc8` terminou em falha após aproximadamente 24 horas: `domainWrites=15`, `unexpectedFailures=15` e `finalReceiptsUnchanged=false`. O interceptador abortou as requisições antes do servidor, e o endpoint não foi preservado; não é possível atribuir as escritas ao produto com os registros restantes. Essa execução não certifica o SHA atual.

