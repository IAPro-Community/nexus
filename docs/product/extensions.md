# Skills e plugins entre contas

Abra **Configurações → Skills e plugins** no computador que gerencia os perfis.
A primeira consulta é somente leitura. A sincronização automática começa desligada.

1. Em **Biblioteca**, use **Buscar alterações** para encontrar as ferramentas do computador e dos perfis. Selecione as skills em lote. Para selecionar plugins ativos em lote, filtre por **Plugins**. Entradas encontradas apenas no cache exigem revisão individual. Se houver versões diferentes, escolha a origem de cada uma. Revise a procedência dos pacotes, pois podem incluir scripts.
2. Em **Distribuição**, marque os provedores e as contas que devem participar. Claude e Codex vêm selecionados. Para abrir uma exceção para uma ferramenta específica, use **Origens e exceções** na biblioteca.
3. Ative **Sincronizar automaticamente** se quiser incluir perfis novos. Confira as instalações, substituições e remoções em **Revisar alterações** e use **Confirmar e aplicar**.
4. Em **Sincronização**, confira o resultado por conta. Use **Sincronizar tudo** para revisar uma nova tentativa depois de corrigir uma pendência. Em **Histórico**, é possível revisar e restaurar a configuração anterior.

## O que acompanha a conta

O Nexus distribui cópias das versões aprovadas de skills para Claude, Codex, Agy, Gemini, Cursor e OpenCode. Cada provedor interpreta as instruções e os recursos compatíveis com a sua CLI. Os plugins nativos ficam dentro do respectivo provedor, Claude ou Codex. Uma entrada do cache indica uma versão disponível para revisão. A instalação depende da CLI, de um marketplace acessível com a versão aprovada e das autorizações da própria conta.

Com a automação ativa, o servidor do Nexus verifica as pendências a cada dois minutos. Ao criar um perfil ou preparar uma sessão, o Nexus tenta aplicar as skills locais aprovadas. A instalação de plugins ocorre na sincronização manual ou em segundo plano. As ferramentas ficam disponíveis nas próximas sessões compatíveis. Pacotes novos e mudanças de versão aguardam revisão.

Contas desativadas ou de monitoramento ficam fora da distribuição. Perfis em uso aguardam uma nova tentativa. Ao desmarcar uma conta, suas cópias locais permanecem. Ao retirar uma ferramenta da seleção, o Nexus remove apenas instalações gerenciadas nos perfis participantes e tenta restaurar as cópias locais substituídas. Alterações locais posteriores geram conflito. A restauração de um plugin depende de a versão anterior continuar disponível no marketplace.

O Nexus preserva logins e autorizações individuais. A biblioteca ignora links simbólicos e pacotes com arquivos sensíveis conhecidos. Revise os arquivos antes de aprovar uma skill, pois dados privados também podem aparecer no texto ou nos scripts. Os links antigos para skills do computador permanecem no lugar. Se um perfil Codex compartilhar o diretório de plugins, a prévia indica quando será necessário guardar o link para instalar uma cópia privada.

## Terminal

```sh
nexus extensions list --json
nexus extensions status --json
nexus extensions sync --dry-run --json
nexus extensions rollback --dry-run --json
```

Para confirmar, execute o mesmo comando de sincronização ou restauração com `--apply TOKEN`, substituindo `TOKEN` pelo campo `token` da prévia e retirando `--dry-run`. Uma mudança no inventário ou na revisão invalida a prévia. A seleção das ferramentas é feita na interface local.
