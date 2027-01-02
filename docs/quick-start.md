# Primeiro projeto local

Abra um terminal, confirme a pasta e volte à mesma sessão depois de recarregar a Web.
O teste funciona sem conta de IA, Composer, Flow ou Maestro.

## 1. Escolha a versão

A [v1.0.1](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1) (`7e110c64`)
foi publicada apenas para **Linux amd64** com exceção de certificação (waiver).
Windows e macOS ficaram de fora. As 48 obrigações do Agent Workspace v1 continuam
sem certificação. Consulte o [status da release](release-status.md).

**Para usar a distribuição publicada**, siga a [instalação](getting-started/installation.md)
e execute `nexus version --json` e `nexus web`.

**Para testar o desenvolvimento**, use Go 1.26.12, Node.js 22, Bun 1.3.9, Git e Make.
Confira o commit local porque a branch pode incluir mudanças posteriores à publicação.

```bash
git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git
cd nexus
bun install --cwd web --frozen-lockfile
make build
git rev-parse HEAD
./nexus version --json
./nexus web
```

> License: [Apache-2.0](../LICENSE) — forks, modificações e uso comercial permitidos nos termos da licença.

## 2. Confira o projeto

Mantenha o servidor Web em execução. Abra o endereço temporário que o comando
mostrar e mantenha-o em sigilo. O acesso usa loopback por padrão.

1. Em **Projetos**, selecione uma pasta local em **Procurar** e confirme o cadastro.
2. Abra **Terminal do Projeto**. Se entrou em **Abrir IA no terminal**, feche a janela e volte ao projeto.
3. No terminal, confira a pasta e o identificador do processo do shell.

```bash
pwd
echo $$
```

Em um repositório Git, `git status --short --branch` mostra o ramo e os arquivos
alterados. Confirme que o destino é o esperado antes de editar.

## 3. Teste a retomada

Recarregue a página mantendo o processo ativo. Volte ao mesmo projeto e ao terminal
existente. Confira a saída anterior, o caminho e o identificador com os mesmos comandos.
Se o identificador mudou, confira o estado do projeto antes de repetir uma ação.
Encerrar o shell ou reiniciar a máquina pode exigir uma sessão nova.

Se faltar a sessão, consulte `nexus ps --json` e `nexus doctor --json`.
Para a compilação local, use `./nexus` na pasta de build. Veja
[diagnóstico](operations/troubleshooting.md).

## 4. Adicione IA se precisar

Confira `nexus providers status --json`. Selecione um provedor instalado e autenticado
em **Abrir IA no terminal**. Se precisar, conecte uma conta em **Uso/Contas**.
O provedor pode cobrar pelo uso. Quota e estimativas de custo não indicam saldo disponível.

- [Configurar provedores e quota](product/providers-and-usage.md)
- [Descobrir funcionalidades](features/index.md)
- [Consultar a CLI](cli/README.md)
