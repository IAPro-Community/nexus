# Painel de contas de IA (modo Manager) em um servidor

Um contêiner com três processos. Só o Caddy é acessível de fora.

| Processo | Escuta | Função |
|---|---|---|
| Caddy | porta publicada (13000) | HTTPS; leitura aberta, gravação bloqueada ou com senha |
| painel | `127.0.0.1:13002` no contêiner | página `/manager` |
| coletor | `127.0.0.1:13001` no contêiner | consulta as cotas (o modo Manager é passivo) |

Detalhes do modo: [manager-accounts.md](../../docs/architecture/manager-accounts.md).

**Limites.** O painel mostra só as contas conectadas neste servidor e as assinaturas
cadastradas à mão; não mede consumo por pessoa. Na auditoria do Nexus todos aparecem como
`127.0.0.1`: quem fez o quê está em `/srv/nexus/data/logs/access.log` (IP, usuário, hora e rota).

**Credenciais.** `/srv/nexus/data` e os backups contêm os logins das contas. Restrinja o acesso
a eles e ao grupo `docker` do servidor. Conta pessoal só entra com autorização do titular.

## Instalar

Na máquina de build, em um clone limpo:

```bash
tag=$(git rev-parse --short HEAD)
docker build --target manager -t iapro/nexus-manager:$tag .
docker save iapro/nexus-manager:$tag | ssh usuario@servidor docker load
scp -r deploy/manager usuario@servidor:nexus-manager
```

No servidor:

```bash
sudo install -d -o 1000 -g 1000 -m 700 /srv/nexus/data /srv/nexus/config
sudo install -d -m 700 /srv/nexus/backup
cd ~/nexus-manager
cp .env.example .env     # preencha NEXUS_TAG, MANAGER_BIND e MANAGER_HOST
```

Sem sudo, use pastas na home do usuário e ajuste `NEXUS_*_HOST` no `.env`; elas precisam
pertencer ao UID 1000.

Suba e abra `https://MANAGER_HOST:13000/manager`:

```bash
docker compose up -d --no-build
docker compose ps        # aguarde "healthy"
```

### Quem lê e quem grava

A leitura é aberta: qualquer um que alcance a porta vê contas, e-mails, responsáveis e valores.
Sem usuários cadastrados, ninguém grava pelo painel. Para permitir que alguém edite, crie um
usuário; o navegador pede a senha na hora de gravar:

```bash
. ./.env
hash=$(docker run --rm -it --entrypoint caddy iapro/nexus-manager:$NEXUS_TAG hash-password | tail -1 | tr -d '\r')
echo "nome.sobrenome $hash" | sudo tee -a /srv/nexus/config/users >/dev/null
sudo chown 1000:1000 /srv/nexus/config/users && sudo chmod 600 /srv/nexus/config/users
docker compose restart
```

### Certificado

Com `MANAGER_TLS=internal`, o navegador avisa que o certificado é desconhecido. Para tirar o aviso, instale a raiz gerada em
`/srv/nexus/data/caddy/caddy/pki/authorities/local/root.crt` (só o `.crt`; nunca o `.key`).
Para usar um certificado da empresa, veja o `.env.example`.

## Conectar as contas

```bash
docker compose exec nexus nexus accounts add <claude|agy|cursor> <nome>
```

O terminal mostra um link; abra-o no seu navegador e, se for pedido, cole o código de volta.

O **codex** precisa do login por código, porque o fluxo normal volta para um `localhost` que não
existe fora do contêiner:

```bash
docker compose exec nexus nexus accounts add codex <nome> --no-login
docker compose exec nexus sh -c \
  'h=/data/.local/share/nexus/profiles/codex/$1/home; HOME=$h CODEX_HOME=$h codex login --device-auth' _ <nome>
```

O **opencode** cria o perfil sem pedir login; depois rode
`docker compose exec nexus nexus accounts login opencode <nome>`.

Confira com `docker compose exec nexus nexus accounts list --refresh`.

Faça um login novo no servidor. Não copie credenciais de outra máquina: a renovação do token
em um lugar pode derrubar o outro.

## Ligar a coleta contínua

Vem desligada. Uma vez basta; a escolha fica gravada:

```bash
docker compose exec nexus enable-collection
```

## Backup e restauração

O script para o contêiner por alguns segundos, religa mesmo em caso de erro, confere o banco da
cópia e guarda as 14 últimas. Como root, no cron:

```cron
30 3 * * * /home/usuario/nexus-manager/backup.sh >> /var/log/nexus-backup.log 2>&1
```

Copie os backups para outra máquina, com acesso restrito. Para restaurar:

```bash
docker compose stop
sudo mv /srv/nexus/data /srv/nexus/data.antigo
sudo install -d -o 1000 -g 1000 -m 700 /srv/nexus/data
sudo tar -C /srv/nexus/data -xzpf /srv/nexus/backup/data-AAAAMMDD-HHMMSS.tar.gz
docker compose start
```

## Atualizar e voltar

1. Rode o `backup.sh`.
2. Envie a imagem nova, troque `NEXUS_TAG` no `.env` e rode `docker compose up -d --no-build`.

Para voltar, use a tag anterior **e** restaure o backup: a migração do banco só anda para frente.
As versões dos CLIs são fixas no estágio `manager` do `Dockerfile`; atualize-as lá.
