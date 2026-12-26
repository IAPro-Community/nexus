# 09 · Segurança, continuidade e operação

Base 8b6eb504. Revisão defensiva por inspeção de controles, testes locais e análise de dependências. O [ASVS 5.0.0](https://asvs.owasp.org/) orienta o recorte web. O [OWASP Top 10 de 2025](https://top10.owasp.org/2025/) organiza risco de autorização, configuração e dependências. Esta amostra não certifica conformidade. Não houve exploração de serviços, testes destrutivos ou coleta de credenciais.

## Limite de confiança

O recurso de maior impacto é a capacidade de iniciar processos e transmitir entrada no ambiente do usuário. Uma sessão autenticada pode ter acesso a código, histórico, arquivos e serviços locais. Tratar o usuário do sistema operacional, os aparelhos pareados e os processos de provedores como participantes distintos. A separação em projetos é útil para organização. Qualquer promessa de isolamento forte entre organizações requer evidência adicional.

| Área | Controle observado no código | Verificação e risco residual |
|---|---|---|
| Sessões e exposição | [auth.go L474–575, 628, 865–1038](../../internal/control/web/auth.go#L474) inclui revogação, rotação e troca de credenciais. [auth_store.go L27–28, 460](../../internal/control/web/auth_store.go#L27) define modos 0600 e 0700 e escrita atômica. | Ensaiar expiração, reinício, revogação com conexão ativa e navegador compartilhado. Permissões de arquivo não isolam processos do mesmo usuário. |
| Papéis e CSRF | [server.go L631–742](../../internal/control/web/server.go#L631) verifica origem, sessão, permissão e CSRF. Manager tem lista delimitada e modo LAN próprio. [Rota de terminal](../../internal/control/web/server.go#L425) confere controle. | Congelar matriz leitor, operador, Manager, sessão revogada e anônima por operação web, socket e arquivo. Incluir os testes [LAN](../../internal/control/web/manager_lan_boundary_test.go) e [papéis](../../internal/control/web/manager_role_test.go). |
| Processos e segredos | [Vault nativo](../../internal/core/security/remoteconnect_vault_native.go), [redação](../../internal/core/security/redact.go) e [controle do terminal](../../internal/control/web/handler_terminal.go#L334). | Conferir o caminho completo com marcadores sintéticos em eventos, screenshots, exportações e diagnósticos. Não inferir cobertura universal a partir de helpers. |
| Auditoria e privacidade | [Auditoria transacional](../../internal/nexus/store/manager_assignments.go#L155) e [verificação da cadeia](../../internal/nexus/store/audit_log.go#L195). [history.jsonl](../../internal/core/telemetry/telemetry.go#L29) armazena campos de projeto, perfil e motivo localmente. | Mapear retenção e exclusão por classe de dado. Testar limpeza após remoção e anonimização de suporte. Presença de histórico local não comprova telemetria central, adoção ou conformidade jurídica. |
| Concorrência | [autonomy.go L58–191](../../internal/nexus/store/autonomy.go#L58) condiciona escritas a owner e lease e registra eventos. [Bridge](../../internal/control/handoff/maestro_submit.go#L122) deriva chave da identidade e hash do artefato e limita espera a 30 s. | Simular perda de resposta, repetição e conflito entre revisões do plano que reutilizam um artefato. Reconciliar estado externo antes de repetir. |
| Operação | A [publicação](../../.github/workflows/release.yml#L115) tem regras por SHA e exceção nativa. [Updater](../../internal/update/updater.go#L121) prevê retorno ao binário anterior. | Reproduzir instalação, falha e retorno com dados antigos. Aplicar escopo da [v1.0.1](../release-status.md) apenas àquele SHA. |

## ENG-02 · Autorização da submissão delegada

**Risco potencial de alto impacto após corrigir ENG-01.** A [UI](../../web/src/features/work/MaestroRoutingPreview.tsx#L212) exige confirmação no botão, envia nome de operador fixo e omite orçamento se o valor não for positivo. O [handler](../../internal/control/web/handlers_maestro_runs.go#L70) obtém artefato e plano do mesmo projeto e passa ApprovedModelUse verdadeiro ao [adaptador](../../internal/control/handoff/maestro_submit.go#L105). Não transporta a revisão aprovada na estrutura recebida. [ENG-01](evidence/eng-maestro.md) bloqueou as duas entradas sintéticas antes da chamada. Não foi observado gasto indevido.

Aplicar [autorização de transações](https://cheatsheetseries.owasp.org/cheatsheets/Transaction_Authorization_Cheat_Sheet.html) na fronteira. Vincular a confirmação do operador autenticado à revisão, artefato, tarefas, respectivos recursos e política de custo. Distinguir orçamento ausente, inválido e zero. Usar o contrato do Maestro para reconciliação. Uma caixa marcada apenas na interface deixa sem prova o estado aceito pelo servidor. Esforço M, risco de incompatibilidade com clientes antigos. Quando os dados faltarem solicitar nova confirmação sem execução. Testar mudança concorrente entre prévia e envio, recusa, repetição e revogação. Nenhuma chamada para casos inválidos.

## ENG-05 · Dependências e distribuição

Resultados de [testes](evidence/testes.md) e [dependências](evidence/dependencias.txt) em 24/12/2026.

- go mod verify confirmou os módulos locais. govulncheck v1.7.0 sobre cmd/nexus encontrou zero símbolos afetados e dez avisos em módulos requeridos sem chamadas apontadas. As primeiras tentativas falharam por dependências de compilação. Com o sysroot GTK3, make security passou também no conjunto Go completo, com zero símbolos afetados e dez alertas de módulos.
- bun audit 1.3.9 reportou quatro avisos. Um alto em [es-toolkit](https://github.com/advisories/GHSA-mc5p-3gj7-h877) via commitlint. Três moderados em [minimatch](https://github.com/advisories/GHSA-g3hv-75wg-m249), [minimatch](https://github.com/advisories/GHSA-c859-jr93-m5j4) e [postcss-selector-parser](https://github.com/advisories/GHSA-67xj-gfww-g738). Os caminhos listados passam por ferramentas de desenvolvimento ou análise. bun audit --prod não reportou vulnerabilidades. Não se demonstrou exposição em produção.

Esforço S–M. Conferir alcance nos jobs que recebem contribuições e no bundle, priorizar a cadeia de commitlint, atualizar de forma compatível em iniciativa separada, comparar lockfiles, licença, build congelado e relatório. Evitar atualização geral por conveniência. Reverter o conjunto de pins incompatível e isolar a ferramenta até obter correção. Repetir varredura completa em runner nativo.

## ENG-06 · Retorno seguro de versão

[store.go L31–138](../../internal/nexus/store/store.go#L31) usa SQLite WAL, uma conexão por Store, migrações transacionais e reparos ao abrir. A [restauração de memória](../../internal/nexus/store/intelligence_memories_restore.go#L48) valida o estado antes e depois. A evidência examinada não demonstra restauração integral do produto após migração e retorno do executável. Não houve evidência de perda observada.

Esforço M. Ensaio com cópia sintética da versão publicada, [snapshot SQLite consistente](https://www.sqlite.org/backup.html), avanço de versão, interrupção, restauração em outro diretório e reabertura com o executável original. Comparar projetos, revisões, evidências, custos e execuções pendentes. Bloquear migração irreversível se a prova falhar. Evitar copiar apenas o arquivo principal em uso. Registrar duração e espaço consumido antes de assumir objetivos de recuperação.
