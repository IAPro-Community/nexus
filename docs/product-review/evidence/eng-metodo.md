# Método de inventário estático · 8b6eb504

[Saída JSON](eng-metrics.json) · [Analisador Go](eng-go.go.txt) · [Agregação e grafo TypeScript](eng-stats.cjs). Na raiz de uma extração limpa do SHA, com E apontando para este diretório de evidências e TypeScript 5.9.3 instalado em web/node_modules, executar em shell POSIX com Go 1.26.12 e Node 22.

```sh
D=$(mktemp -d)
cp "$E/eng-go.go.txt" "$D/analyze.go"
go run "$D/analyze.go" > "$D/go.json"
node "$E/eng-stats.cjs" "$D/go.json" "$PWD/web/node_modules/typescript" > "$D/result.json"
diff -u "$E/eng-metrics.json" "$D/result.json"
```

- Go inclui cmd e internal, todas as plataformas, excluindo arquivos _test.go e diretórios testdata e testutil. Diretório representa pacote. Arestas contam importações internas distintas, inclusive de arquivos condicionais. A lista packageHotspots mostra caminho, arquivos, linhas físicas, dependências e consumidores diretos. Não modela chamadas dinâmicas.
- Para cada declaração de função com corpo, BranchScore é 1 mais if, for, range, cláusulas não default de switch e select e operadores lógicos. Inclui funções literais internas na declaração externa. Depth é o máximo de controles aninhados incluindo cláusulas. São aproximações de complexidade ciclomática e esforço de leitura. Não equivalem a contagens de caminhos executáveis ou à pontuação cognitiva de uma ferramenta comercial.
- TypeScript percorre web/src com AST, excluindo terminações .test, .spec e declarações .d.ts. Inclui traduções, utilitários de teste com outro nome e módulos fora do bundle. Contabiliza referências relativas literais entre arquivos TS/TSX e agrega componentes fortemente conexos com e sem declarações exclusivamente de tipos. O último grafo pode manter símbolos apagados pelo compilador.
- featureDeepImports registra origem, destino fora do index de outra feature e indicador de declaração exclusiva de tipo. unresolved contém referências JS e MJS vendorizadas, fora do grafo. unreached parte das duas entradas de [build](../../../web/scripts/build.mjs#L111). Não demonstra exclusão segura de arquivos.
- Linhas físicas incluem comentários e espaços em branco. Os rankings orientam a leitura. As conclusões dependem de inspeção do código e testes complementares.
