# ENG-01 · Admissão no Maestro bloqueada na fronteira web

Nexus 8b6eb504, Linux amd64, Go 1.26.12, 24/12/2026. Teste de caracterização de integração com base SQLite descartável e httptest sem listener. Dois testes passaram ao **reproduzir os erros**. Não houve envio ao Maestro, login, gasto ou execução de agente.

| Caso | Resultado | Explicação |
|---|---|---|
| Uma tarefa, plano READY de propriedade MAESTRO, sessão FINALIZED, artefato associado, atribuição no formato React | 400 INVALID_REQUEST | A UI envia taskId, providerId e worktreePath. O decoder Go rejeita campos desconhecidos e espera task_id, provider_id e worktree_path. A mensagem genérica aponta campos que o caso já possui. |
| Mesma intenção, nomes esperados pelo Go | 409 CONFLICT | A condição na linha 106 compara 1 atribuição com o comprimento em bytes do JSON projetado. |
| Projeção mínima, 1, 2 e 8 tarefas | 92, 173 e 659 bytes | As contagens de objetos decodificados foram 1, 2 e 8. A comparação falhou nos três casos. |

[Fixture completa](eng-maestro_test.go.txt) · [Saída](eng-maestro-result.txt) · [Cliente React L212–229](../../../web/src/features/work/MaestroRoutingPreview.tsx#L212) · [Serialização L1203–1216](../../../web/src/nexus/api.ts#L1203) · [Transporte L414–439](../../../web/src/api.ts#L414) · [Handler L15–119 e L195–234](../../../internal/control/web/handlers_maestro_runs.go#L15) · [Flags L81–84](../../../internal/control/web/feature_flags.go#L81).

O JSON do cliente foi reconstruído conforme o código. O teste chama o handler diretamente, após a fronteira de roteamento, sessão e flags. A falha está demonstrada nessa unidade de integração. A acessibilidade do botão em toda instalação e o comportamento do worker externo permanecem sem prova.

## Reprodução

Na raiz da cópia descartável deste SHA, com bundle web incorporado e cache de módulos preparado, definir E para o diretório absoluto que contém esta evidência. O overlay introduz um arquivo virtual no pacote por uma invocação apenas. Restringir ao SHA indicado, pois outra versão poderia tentar submeter a solicitação ao Bridge.

```sh
D=$(mktemp -d)
printf '{"Replace":{"%s/internal/control/web/review_projection_test.go":"%s/eng-maestro_test.go.txt"}}' "$PWD" "$E" > "$D/overlay.json"
GOPROXY=off go test -overlay="$D/overlay.json" -mod=readonly -run '^TestReviewMaestro' -count=1 -v ./internal/control/web
```

Na coleta foi necessário TMPDIR=/dev/shm devido à escassez de inodes em /tmp. Uma tentativa com executor auxiliar inválido também falhou antes de executar o teste. O resultado anexado usa ambiente limpo, TMPDIR redirecionado e executor padrão.

## Critério para futura correção

Compartilhar um caso JSON versionado entre o teste da serialização TypeScript e o teste do handler Go. Preservar os nomes externos já aceitos em cada fronteira e mapear explicitamente no cliente. Levar tarefas tipadas até o adaptador. Verificar correspondência exata dos IDs, incluindo os ausentes ou repetidos. Serializar uma vez ao cruzar o Bridge. Exigir a proteção descrita em [ENG-02](../09-security-audit.md) antes de habilitar qualquer efeito. O teste futuro deve exigir uma única admissão simulada e um recibo de fila para o caso válido. Também deve provar recusa sem chamada para versões obsoletas e consentimento ausente.
