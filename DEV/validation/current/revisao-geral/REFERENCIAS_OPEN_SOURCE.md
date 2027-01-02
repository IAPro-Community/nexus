# Referências open source — avaliação para o Nexus Manager

Data: 2026-12-17. Consulta via API do GitHub (licença e linguagem do repositório).

## Veredito resumido

Nenhum projeto é forkado. O reaproveitamento útil é **conceitual e por contrato**, não por
código copiado: o Nexus já tem o motor (Capacity Monitor, quota por janela, Cost Intelligence)
e o SDK já implementa os dois contratos que faltavam `externalusage` (parser ccusage) e
`capacity/team_report` (telemetria de equipe com minimização de privacidade).

| Projeto | Licença | Stack | ★ | O que aproveitar | O que não aproveitar |
| --- | --- | --- | --- | --- | --- |
| `ccusage/ccusage` | MIT | Rust | 19.9k | Formato de relatório diário (já implementado no SDK em `externalusage/ccusage.go`) | Execução automática do binário; o SDK recebe o JSON já adquirido |
| `steipete/codexbar` | MIT | Swift | 23.8k | Modelo de leitura de quota por janela sem abrir o app; rótulos de reset | UI macOS-only; nada de Swift entra no Nexus |
| `Javis603/token-monitor` | MIT | JS | 4.5k | Sync local-first multi-dispositivo; ideia de coletores opcionais | Servidor de sync próprio (o Nexus usa Remote Connect) |
| `durandom/token-burn` | MIT | Go | 6 | Exportador OpenTelemetry de quota | Dependência de daemon próprio |
| `edilsonvilarinho/usage-monitor` | MIT | Kotlin | 22 | Agregação multi-ferramenta (Claude/Codex/Cursor) | Stack JVM |
| `chaehyun2/claudetuner` | MIT | JS | 35 | Previsão "quando vou atingir o limite" — mesma ideia de `paceForecast` | — |
| `serkankorkut/tokenmeter` | MIT | HTML | 28 | Custo por prompt/cache hit como métrica secundária | Dashboard estático |
| `BerriAI/litellm` | NOASSERTION (MIT + trechos proprietários) | Python/Rust | 65.2k | Contrato de gateway/proxy multi-provider | Licença ambígua: **não reutilizar código** |
| `rauan228.github.io/AI-Limits-Tracker` | site (sem repo de código) | — | — | Referência visual de tracking de limites | Nada reutilizável |

## Regra aplicada

1. **Nada de fork.** Nenhum arquivo foi copiado desses projetos.
2. **Contrato antes de código.** Onde havia necessidade real (relatório ccusage, telemetria de
   equipe), ela já vive no SDK (`externalusage`, `capacity/team_report`), consumido pelo Nexus
   por versão imutável — não por `replace` local.
3. **`litellm` fora.** Licença `NOASSERTION` no GitHub impede reuso seguro sem auditoria
   jurídica; a necessidade (gateway multi-provider) não existe no escopo do Manager.
4. **Nenhuma credencial compartilhada.** Todos os caminhos usam o login já autorizado no host
   ou um relatório que o usuário adquire; nenhum projeto é usado para contornar limites.

## O que isso muda no produto

- A previsão de esgotamento (`usage.paceForecast`) já existe e foi confirmada na UI real — o
  valor dessas referências era de ideia, não de implementação.
- `externalusage/ccusage.go` (SDK `main`, commit `934204e`) é o parser oficial; o Nexus deve
  consumi-lo em vez de reimplementar leitura de relatório.
- O coletor local continua opcional: o Manager funciona só com a quota consultada pelo host.