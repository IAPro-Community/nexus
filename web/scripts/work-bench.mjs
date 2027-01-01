// A populated, disposable Nexus for journeys and usability trials: real
// server, SQLite, Git folders, control hosts and terminals. The only stand-in
// is the agent CLI, a script that asks, works, fails or answers on cue and
// writes down what it received, so a test can check the consequence of a tap.
import { execFileSync, spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const repoRoot = path.resolve(import.meta.dirname, '../..');

/**
 * The chat asks for a provider with a proven read-only mode, and Codex is one.
 * This stand-in answers a turn with what it received and never uses a network.
 */
const CHAT_CLI = String.raw`#!/bin/bash
case " $* " in *" --version "*) echo 'codex-cli 0.150.0'; exit;; esac
# The limits come through the official read of the real CLI, so the SDK checks
# the identity, parses and caches them exactly as it does for a person.
if [ "$1" = app-server ]; then
  bench="$(cd "$(dirname "$(readlink -f "$0")")/.." && pwd)"
  account="$(grep -oE '"account_id": *"[^"]+"' "$CODEX_HOME/auth.json" | cut -d'"' -f4)"
  while read -r line; do
    id="$(printf '%s' "$line" | grep -oE '"id": *[0-9]+' | grep -oE '[0-9]+$')"
    case "$line" in
      *'"initialize"'*) printf '{"id":%s,"result":{"platformFamily":"unix","codexHome":"%s"}}\n' "$id" "$CODEX_HOME";;
      *'"account/rateLimits/read"'*)
        if [ -f "$bench/limits/$account" ]; then printf '{"id":%s,"result":%s}\n' "$id" "$(cat "$bench/limits/$account")"
        else printf '{"id":%s,"error":{"code":-32603,"message":"fixture has no reading"}}\n' "$id"; fi;;
    esac
  done
  exit
fi
turn=0
answer=''
next=''
for arg in "$@"; do
  [ -n "$next" ] && { answer="$arg"; next=''; continue; }
  case "$arg" in exec) turn=1;; --output-last-message) next=1;; esac
done
[ "$turn" = 1 ] || exit 1
# A read-only turn asks for the final answer in a file, as the real CLI gives it.
[ -n "$answer" ] && exec > >(tee "$answer")
for arg in "$@"; do
  case "$arg" in --image=*) echo "imagem recebida: $(basename "$(printf '%s' "$arg" | cut -d= -f2-)")";; esac
done
prompt="$*"
# The history comes along: only the last order counts.
ask="$(printf '%s' "$prompt" | grep -oE 'DEMORE|FALHE|SIGA' | tail -1)"
case "$ask" in DEMORE) echo "Trabalhando na resposta"; sleep 40;; *) sleep 1;; esac
case "$ask" in FALHE) echo 'error: fixture provider refused the turn' >&2; exit 3;; esac
echo "Resposta do agente de teste."
printf '%s' "$prompt" | grep -oE '/[^ "]*chat-attachments/[A-Za-z0-9_./-]+' | sort -u | while read -r file; do
  if [ -r "$file" ]; then echo "- li $(basename "$file") sha256=$(sha256sum "$file" | cut -c1-16)"; else echo "- sem acesso a $file"; fi
done
`;

const AGENT_CLI = String.raw`#!/bin/bash
case " $* " in *" --version "*) echo '2.1.301 (Claude Code)'; exit;; esac
case "$1" in auth|mcp|config) echo '{"loggedIn":true}'; exit;; esac
bench="$(cd "$(dirname "$(readlink -f "$0")")/.." && pwd)"
# One turn of the chat: says what arrived and proves it read the files.
for arg in "$@"; do
  case "$arg" in -p|--print|--prompt)
    prompt="$*"
    printf '%s' "$prompt" > "$PWD/.last-prompt" 2>/dev/null
    ask="$(printf '%s' "$prompt" | tail -c 6000)"
    case "$ask" in *DEMORE*) sleep 30;; *) sleep 1;; esac
    case "$ask" in *FALHE*) echo 'error: fixture provider refused the turn' >&2; exit 3;; esac
    echo "Resposta do agente de teste."
    printf '%s' "$prompt" | grep -oE '/[^ "]*chat-attachments/[^ ")]+' | sort -u | while read -r file; do
      if [ -r "$file" ]; then echo "- li $(basename "$file") sha256=$(sha256sum "$file" | cut -c1-16)"; else echo "- sem acesso a $file"; fi
    done
    exit 0;;
  esac
done
name="$(basename "$(dirname "$CLAUDE_CONFIG_DIR")")"
[ -f "$bench/scenes/$name" ] || name="$(printf '%s' "$CLAUDE_CONFIG_DIR:$HOME" | grep -oE 'a[0-9]{2}' | tail -1)"
scene="$bench/scenes/$name"
out="$bench/results/$name"
kind="$(sed -n 1p "$scene" 2>/dev/null)"
text="$(sed -n 2p "$scene" 2>/dev/null)"
echo $$ > "$out.pid"
sleep 2
case "$kind" in
  approve) read -r -p "$text [y/N] " reply; printf '%s' "$reply" > "$out.answer"
    case "$reply" in y*) touch "$out.done"; echo "Executando ação aprovada";; *) echo "Pesquisando outra opção";; esac;;
  ask) read -r -p "$text " reply; printf '%s' "$reply" > "$out.answer"; echo "Analisando a resposta";;
  error) echo "error: $text";;
  # A finished task is one the CLI reports; the words on the screen prove nothing.
  done) echo "Tudo pronto! $text"; printf '\033]7501;app=claude-code:state=done\a';;
  idle) printf '> ';;
  *) echo "Analisando $text";;
esac
while read -r line; do printf '%s\n' "$line" >> "$out.input"; echo "Analisando $line"; done
sleep 3600
`;

export const PROJECT_NAMES = [
  'Loja virtual',
  'API de pagamentos',
  'Portal do aluno',
  'Aplicativo de entregas',
  'Painel financeiro',
  'Catálogo de produtos',
  'Serviço de notificações',
  'Site institucional',
  'Integração fiscal',
  'Relatórios internos',
  'Autenticação única',
  'Laboratório de busca',
];

/** What each agent is doing, in the order they are created. */
export const SCENES = [
  {
    project: 0,
    name: 'Revisor de checkout',
    kind: 'approve',
    text: 'Aplicar a migração na tabela de pedidos?',
  },
  {
    project: 1,
    name: 'Analista de estornos',
    kind: 'ask',
    text: 'Qual limite de estorno devo usar?',
  },
  {
    project: 2,
    name: 'Limpeza de matrículas',
    kind: 'approve',
    text: 'Apagar os registros duplicados de matrícula?',
  },
  { project: 3, name: 'Rastreador de rotas', kind: 'work', text: 'as rotas de entrega' },
  { project: 1, name: 'Conciliador bancário', kind: 'work', text: 'o extrato do banco' },
  {
    project: 4,
    name: 'Fechamento mensal',
    kind: 'error',
    text: 'a planilha de fechamento não abriu',
  },
  { project: 5, name: 'Importador de fotos', kind: 'done', text: '312 fotos importadas' },
  { project: 6, name: 'Fila de e-mails', kind: 'work', text: 'a fila de mensagens' },
  { project: 7, name: 'Redator do blog', kind: 'idle', text: '' },
  { project: 8, name: 'Emissor de notas', kind: 'work', text: 'as notas fiscais' },
  { project: 9, name: 'Gerador de gráficos', kind: 'done', text: '8 gráficos atualizados' },
  { project: 10, name: 'Guardião de sessões', kind: 'work', text: 'os acessos simultâneos' },
  { project: 11, name: 'Indexador semântico', kind: 'work', text: 'o índice de busca' },
  {
    project: 6,
    name: 'Publicação do catálogo',
    kind: 'approve',
    text: 'Publicar o catálogo agora?',
  },
];

/** Same situations with other names, so a repeated trial is not a memory test. */
const RENAMED = [
  {},
  {
    'Revisor de checkout': 'Auditor de carrinho',
    'Analista de estornos': 'Regras de reembolso',
    'Limpeza de matrículas': 'Faxina de cadastros',
    'Rastreador de rotas': 'Mapa de entregadores',
    'Emissor de notas': 'Robô da nota fiscal',
  },
  {
    'Revisor de checkout': 'Vigia de pedidos',
    'Analista de estornos': 'Política de devolução',
    'Limpeza de matrículas': 'Deduplicador de alunos',
    'Rastreador de rotas': 'Planejador de viagens',
    'Emissor de notas': 'Notas eletrônicas',
  },
];

const FILLER = ['Testes', 'Documentação', 'Refatoração', 'Desempenho', 'Acessibilidade'];

function scenesFor(projects, agents, seed = 0) {
  const names = RENAMED[seed % RENAMED.length];
  const picked = SCENES.filter((scene) => scene.project < projects)
    .slice(0, agents)
    .map((scene) => ({ ...scene, name: names[scene.name] ?? scene.name }));
  const kinds = ['work', 'idle', 'done', 'work'];
  for (let index = 0; picked.length < agents; index += 1) {
    const project = index % projects;
    const topic = FILLER[Math.floor(index / projects) % FILLER.length];
    picked.push({
      project,
      name: `${topic} · ${PROJECT_NAMES[project]}`,
      kind: kinds[index % kinds.length],
      text: `${topic.toLowerCase()} do projeto`,
    });
  }
  return picked;
}

/**
 * Must run before e2e-fixture.mjs is imported: it isolates HOME, accounts and
 * PATH of this process, which the server inherits.
 */
export async function startWorkBench({
  projects = 3,
  agents = 3,
  chats = true,
  features = [],
  composerFlow = false,
  seed = 0,
  scenes = scenesFor(projects, agents, seed),
} = {}) {
  // Inside the repository on purpose: the read-only sandbox of a chat turn
  // replaces /tmp, so a CLI kept there would not exist for it.
  const parent = path.join(repoRoot, '.tempmediaStorage');
  mkdirSync(parent, { recursive: true });
  const root = mkdtempSync(path.join(parent, 'bench-'));
  for (const folder of ['bin', 'scenes', 'results', 'limits', 'home', 'data', 'projects']) {
    mkdirSync(path.join(root, folder));
  }
  writeFileSync(path.join(root, 'bin/claude'), AGENT_CLI, { mode: 0o755 });
  writeFileSync(path.join(root, 'bin/codex'), CHAT_CLI, { mode: 0o755 });
  const shell = path.join(root, 'bin/bench-shell');
  writeFileSync(shell, '#!/bin/sh\nexec /bin/bash --noprofile --norc "$@"\n', { mode: 0o755 });
  for (const key of Object.keys(process.env)) {
    if (/^XDG_|^NEXUS_(?!E2E)|^AI_|^CLAUDE|TOKEN|SECRET|API_KEY|CREDENTIAL/.test(key)) {
      delete process.env[key];
    }
  }
  const home = path.join(root, 'home');
  Object.assign(process.env, {
    PATH: `${path.join(root, 'bin')}${path.delimiter}${process.env.PATH}`,
    DISPLAY: '',
    DBUS_SESSION_BUS_ADDRESS: 'disabled:',
    SHELL: shell,
    HOME: home,
    USERPROFILE: home,
    NEXUS_REAL_HOME: home,
    AI_REAL_HOME: home,
    NEXUS_E2E_DATA_DIR: path.join(root, 'data'),
    NEXUS_E2E_PROJECT_PATH: path.join(root, 'projects/p00'),
    PS1: 'bench$ ',
    // The accounts are made up: no quota probe or update check may leave here.
    HTTPS_PROXY: 'http://127.0.0.1:9',
    HTTP_PROXY: 'http://127.0.0.1:9',
    NO_PROXY: '127.0.0.1,localhost',
  });
  const fixtureModule = await import('./e2e-fixture.mjs');
  const fixture = await fixtureModule.startFixtureServer({ features, composerFlow });
  const { browser, context, page, collectors } = await fixtureModule.launchFixtureBrowser(
    fixture.bootstrapUrl,
    { clearStorage: false, blockServiceWorkers: true },
  );
  const origin = new URL(fixture.bootstrapUrl).origin;

  const seeded = await fixtureModule.seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  const { csrf_token: csrf } = await (await context.request.get(`${origin}/api/v1/session`)).json();
  const call = async (method, route, data) => {
    const response = await context.request.fetch(`${origin}/api/v1${route}`, {
      method,
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
      ...(data === undefined ? {} : { data }),
    });
    const body = await response.text();
    if (!response.ok()) throw new Error(`${method} ${route}: ${response.status()} ${body}`);
    return body ? JSON.parse(body) : null;
  };

  const created = [];
  for (let index = 0; index < projects; index += 1) {
    const folder = path.join(root, `projects/p${String(index).padStart(2, '0')}`);
    mkdirSync(folder, { recursive: true });
    if (!existsSync(path.join(folder, '.git'))) execFileSync('git', ['init', '-q', folder]);
    writeFileSync(path.join(folder, 'README.md'), `# ${PROJECT_NAMES[index]}\n`);
    created.push(
      index === 0
        ? await call('PATCH', `/projects/${seeded.project.id}`, { name: PROJECT_NAMES[0] })
        : await call('POST', '/projects', { name: PROJECT_NAMES[index], path: folder }),
    );
  }
  if (!created[0]?.id) created[0] = { ...seeded.project, name: PROJECT_NAMES[0] };

  const started = [];
  const startOne = async (scene, index) => {
    const profile = `a${String(index).padStart(2, '0')}`;
    writeFileSync(path.join(root, 'scenes', profile), `${scene.kind}\n${scene.text}\n`);
    await call('POST', '/providers', { provider: 'claude', profile });
    const account = path.join(root, 'data/profiles/claude', profile, 'home/.claude');
    mkdirSync(account, { recursive: true });
    writeFileSync(
      path.join(account, '.credentials.json'),
      JSON.stringify({
        claudeAiOauth: {
          accessToken: 'bench-not-a-token',
          refreshToken: 'bench-not-a-token',
          expiresAt: Date.now() + 86_400_000,
        },
      }),
    );
    const project = created[scene.project];
    const agent = await call('POST', `/projects/${project.id}/agents`, {
      name: scene.name,
      role: 'developer',
    });
    await call('POST', `/agents/${agent.id}/config/apply`, {
      provider: 'claude',
      profile,
      isolation: 'project',
    });
    const { runtime } = await call('POST', `/agents/${agent.id}/start`, {});
    const file = (suffix) => path.join(root, 'results', `${profile}.${suffix}`);
    started[index] = {
      ...scene,
      id: agent.id,
      profile,
      projectId: project.id,
      runtimeId: runtime.runtime_id,
      answer: () => (existsSync(file('answer')) ? readFileSync(file('answer'), 'utf8') : null),
      executed: () => existsSync(file('done')),
      /** Everything typed after the first answer. */
      typed: () => (existsSync(file('input')) ? readFileSync(file('input'), 'utf8') : ''),
      alive: () => {
        const pid = existsSync(file('pid')) ? Number(readFileSync(file('pid'), 'utf8')) : 0;
        try {
          return pid > 0 && process.kill(pid, 0);
        } catch {
          return false;
        }
      },
    };
  };
  for (let index = 0; index < scenes.length; index += 4) {
    await Promise.all(scenes.slice(index, index + 4).map((s, n) => startOne(s, index + n)));
  }

  /** A Codex account, with the limits the provider reports, or none. */
  const addCodexAccount = async (profile, usedPercent) => {
    await call('POST', '/providers', { provider: 'codex', profile });
    const folder = path.join(root, 'data/profiles/codex', profile);
    mkdirSync(path.join(folder, 'home'), { recursive: true });
    const id = `bench-${profile}`;
    const part = (value) => Buffer.from(JSON.stringify(value)).toString('base64url');
    const identity = part({
      email: `${profile}@example.invalid`,
      'https://api.openai.com/auth': { chatgpt_account_id: id, chatgpt_plan_type: 'plus' },
    });
    writeFileSync(
      path.join(folder, 'home/auth.json'),
      JSON.stringify({
        auth_mode: 'chatgpt',
        tokens: {
          id_token: `${part({ alg: 'none' })}.${identity}.none`,
          access_token: 'bench-not-a-token',
          refresh_token: 'bench-not-a-token',
          account_id: id,
        },
      }),
      { mode: 0o600 },
    );
    if (usedPercent !== undefined) setLimits(profile, usedPercent);
  };
  /** What account/rateLimits/read answers for this account from now on. */
  const setLimits = (profile, usedPercent) => {
    const file = path.join(root, 'limits', `bench-${profile}`);
    if (usedPercent === null) return rmSync(file, { force: true });
    const now = Math.floor(Date.now() / 1000);
    const bucket = {
      limitId: 'codex',
      planType: 'plus',
      spendControlReached: false,
      rateLimitReachedType: null,
      primary: { usedPercent, windowDurationMins: 300, resetsAt: now + 7200 },
      secondary: { usedPercent: 12, windowDurationMins: 10080, resetsAt: now + 259200 },
    };
    return writeFileSync(
      file,
      JSON.stringify({
        accountId: `bench-${profile}`,
        rateLimits: bucket,
        rateLimitsByLimitId: { codex: bucket },
      }),
    );
  };
  const readLimits = (profile) =>
    call('POST', '/resources/refresh', { provider: 'codex', profile });
  /** Moves the reading that Nexus itself stored into the past. */
  const ageLimits = (profile, hours) => {
    const file = path.join(root, 'data/profiles/codex', profile, 'usage.json');
    const stored = JSON.parse(readFileSync(file, 'utf8'));
    stored.fetched_at = new Date(Date.now() - hours * 3_600_000).toISOString();
    delete stored.expires_at;
    writeFileSync(file, JSON.stringify(stored));
  };

  const conversations = [];
  if (chats) {
    await addCodexAccount('chat');
    const titles = ['Plano de testes do checkout', 'Erro 502 no gateway', 'Importação de turmas'];
    for (let index = 0; index < Math.max(projects, 3); index += 1) {
      const project = created[index % projects];
      const title = titles[index] ?? `Dúvidas sobre ${PROJECT_NAMES[index % projects]}`;
      const base = `/projects/${project.id}/workspace-chat/sessions`;
      const session = await call('POST', base, { title });
      await call('POST', `${base}/${session.id}/turns`, { content: `Primeira nota: ${title}` });
      conversations.push({ ...session, project });
    }
  }

  const stop = async () => {
    await browser.close().catch(() => undefined);
    await fixtureModule.terminateProcess(fixture.server).catch(() => undefined);
    // Terminals outlive the server by design; the folder is unique to this run.
    // One of them may still be starting, so both steps repeat for a moment.
    for (let attempt = 0; attempt < 10; attempt += 1) {
      spawnSync('pkill', ['-KILL', '-f', root]);
      if (process.env.NEXUS_BENCH_KEEP) return;
      try {
        rmSync(root, { recursive: true, force: true });
        return;
      } catch {
        await new Promise((resolve) => setTimeout(resolve, 300));
      }
    }
    process.stderr.write(`work bench left files in ${root}\n`);
  };
  return {
    root,
    origin,
    fixture,
    browser,
    context,
    page,
    collectors,
    call,
    projects: created,
    agents: started,
    conversations,
    addCodexAccount,
    setLimits,
    readLimits,
    ageLimits,
    stop,
  };
}
