# REV-09 · Recuperação do Store SQLite

**Ensaio do Store aprovado em Linux amd64. A reversão integral do aplicativo segue pendente.**
Em 24/12/2026, o ensaio usou o código do Store da [v1.0.1 publicada](../../release-status.md)
(`7e110c64456309a8a8eb59259165fb8c45a1996c`, esquema 44) e o destino
`f7d597d6b0b62410a742c503357d73954f00e785` (esquema 56).

## Como repetir

Na raiz de uma cópia confiável com histórico local, execute
`python3 -I scripts/test-store-restore.py`. São necessários Python 3.12+ com
SQLite, Git, Go e as dependências de ambos os commits em cache local.
A execução medida usou Python 3.14.4 e Go 1.26.12.

O [teste](../../../scripts/test-store-restore.py) extrai a origem fixa e o
`HEAD` local com `git archive`. Alterações sem commit ficam de fora. Compila
dois executáveis mínimos de abertura e fechamento do Store com módulos
somente para leitura e download desativado. Cria bancos sintéticos em diretórios
temporários e os descarta inclusive em caso de erro. Qualquer divergência encerra
o teste com falha. Uma nova migração exige revisão do destino esperado e das
invariantes antes de aceitar o resultado. O JSON de sucesso identifica ambos os SHAs.

## Resultado observado

[Saída do ensaio](evidence/store.json)

| Etapa | Esquema verificado | Tempo com verificações |
| --- | --- | ---: |
| Backup SQLite com a origem aberta e páginas confirmadas no WAL | 44 | 114,61 ms |
| Aborto ao registrar a migração 56 na cópia | 55 | 102,01 ms |
| Recuperação em outro diretório com o Store publicado | 44 | 39,57 ms |
| Nova tentativa na cópia interrompida após remover a falha | 56 | 71,30 ms |
| Segunda recuperação em diretório novo com o Store publicado | 44 | 40,74 ms |

A API de backup do SQLite incluiu os dados do WAL de 156.592 bytes. O arquivo
principal, o backup e cada restauração mediram 1.044.480 bytes por arquivo.
A cópia migrada mediu 1.196.032 bytes. Os hashes do banco original e do WAL
permaneceram iguais até o fim do ensaio, antes de fechar a origem. O backup
também permaneceu intacto. São medidas de uma execução com dados pequenos,
sem compilação, sem medir pico de disco e sem compromisso de tempo de recuperação.

Em cada etapa foram conferidos a integridade SQLite, as referências, o histórico
de migrações e as linhas completas das tabelas selecionadas. Sobreviveram
dois projetos, um plano com duas revisões, um recibo, três custos (3.400 microdólares,
zero e desconhecido), uma execução `MAESTRO` em `BLOCKED_NEEDS_USER` sem lease
e um agendamento `PENDING` sem tentativa. Não surgiram eventos de execução,
gerações de runtime ou execuções de chat.

O gatilho de teste abortou o registro da [migração 56](../../../internal/nexus/store/migrations/0056_local_token_usage.sql)
após as exclusões, dentro da transação. As migrações anteriores persistiram e
a mensagem e o cursor sintéticos de consumo legado sobreviveram à falha.
Na nova tentativa, os contadores migraram uma única vez e as duas tabelas
legadas ficaram vazias. Ambas as restaurações recuperaram os registros legados
a partir do backup anterior à migração.

## Limites para a release

O teste cobre abertura do Store e falha transacional controlada. Faltam o
atualizador, os executáveis completos distribuídos, interrupção abrupta do processo,
arquivos fora do SQLite, retomada com scheduler e runtime ativos e reconciliação
de gravações posteriores ao backup. A ausência de redisparo vale apenas para o
estado persistido durante a abertura. Manter a migração irreversível bloqueada
até a validação integral prevista em [REV-09](../backlog/iniciativas.md).
