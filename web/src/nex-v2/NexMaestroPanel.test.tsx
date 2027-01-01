// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import i18n from './i18n';
import { NexChatTab } from './NexChatTab';
import { authedFetch } from './nexTransport';

// The microphone asks for its own settings; NexChatDictation.test.tsx covers it.
vi.mock('./NexDictation', () => ({ default: () => null }));
vi.mock('./nexTransport', () => ({ authedFetch: vi.fn() }));
const transport = vi.mocked(authedFetch);
const projectId = 'project-1';
const submissionId = 'submission-123';
const params = {
  project_id: projectId,
  submission_id: submissionId,
  status: 'DISPATCHED',
  revision: 'a'.repeat(64),
};
const receipt = (read = false) => ({
  receipt_id: 'rcpt-0123456789abcdef',
  owner: 'maestro',
  action_id: read ? 'read_maestro_submission' : 'cancel_maestro_submission',
  risk: read ? 'read' : 'mutate',
  status: 'PROPOSED',
  params,
  created_at: new Date().toISOString(),
});
const reply = (body: unknown) =>
  transport.mockResolvedValueOnce(new Response(JSON.stringify(body)));
const posts = () =>
  transport.mock.calls
    .filter(([, options]) => options?.method === 'POST')
    .map(([, options]) => JSON.parse(String(options?.body)));
let root: Root;
let host: HTMLDivElement;
const control = (name: string) =>
  host.querySelector<HTMLButtonElement>('[data-nex-maestro-' + name + ']')!;
const click = (name: string) => act(async () => control(name).click());
const render = (project = projectId, privacyMode = false) =>
  act(async () => {
    root.render(
      <NexChatTab
        projectId={project}
        privacyMode={privacyMode}
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
        initialReceiptsOpen
      />,
    );
  });
async function choose(mode = 'ORCHESTRATE', status = 'DISPATCHED') {
  await render();
  expect(transport).not.toHaveBeenCalled();
  reply([{ id: projectId, name: 'Example', maestro_mode: mode }]);
  reply({
    schemaVersion: 1,
    authority: 'MAESTRO',
    owner: 'MAESTRO',
    projectId: 'maestro-workspace',
    delivery: 'SNAPSHOT_POLL',
    replayable: false,
    changed: true,
    cursor: 's1:' + 'a'.repeat(64),
    total: 1,
    offset: 0,
    limit: 100,
    nextOffset: null,
    submissions: [
      {
        schemaVersion: 1,
        authority: 'MAESTRO',
        owner: 'MAESTRO',
        resultEvidence: 'RUN_STORE_OBSERVED',
        submissionId,
        status,
        taskCount: 1,
        providers: ['local'],
        runId: 'run',
        manifestId: 'manifest',
        createdAt: '',
        updatedAt: '',
      },
    ],
  });
  await click('open');
  expect(control('read')).toBeNull();
  await act(async () => {
    const select = host.querySelector<HTMLSelectElement>('[data-nex-maestro-submission]')!;
    select.value = submissionId;
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(posts()).toEqual([]);
}

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  transport.mockReset();
  vi.useRealTimers();
  await i18n.changeLanguage('pt-BR');
});

it('offers only explicit read review in ASSIST, using the observed status, not the reviewed one', async () => {
  await choose('ASSIST');
  expect(control('cancel')).toBeNull();
  const proposal = receipt(true);
  reply({ receipt: proposal });
  await click('read');
  expect(posts()).toEqual([
    {
      action_id: 'read_maestro_submission',
      params: { project_id: projectId, submission_id: submissionId },
    },
  ]);
  expect(control('confirm').textContent).toBe('Confirmar consulta');
  expect(host.textContent).toContain(submissionId);
  reply({ receipt: { ...proposal, status: 'EXECUTED', summary: 'Maestro submission: COMPLETED' } });
  await click('confirm');
  expect(posts()[1]).toEqual({ receipt_id: proposal.receipt_id, approved: true });
  expect(control('result').textContent).toBe('Concluída');
  await click('back');
  expect(document.activeElement).toBe(control('open'));
  expect(host.textContent).toContain('Concluída');
  expect(host.textContent).not.toContain('Maestro submission');
});

it('requires target acknowledgement and sends a single confirmation, showing only a request for APPROVED', async () => {
  await choose();
  const proposal = receipt();
  reply({ receipt: proposal });
  await click('cancel');
  expect(control('confirm').disabled).toBe(true);
  await click('confirm');
  expect(posts()).toHaveLength(1);
  await click('checked');
  expect(control('confirm').disabled).toBe(false);
  reply({ receipt: { ...proposal, status: 'APPROVED' } });
  await act(async () => {
    control('confirm').click();
    control('confirm').click();
  });
  expect(posts()).toEqual([
    {
      action_id: proposal.action_id,
      params: { project_id: projectId, submission_id: submissionId },
    },
    { receipt_id: proposal.receipt_id, approved: true, confirm_submission_id: submissionId },
  ]);
  expect(control('result').textContent).toBe('Cancelamento solicitado');
  await click('back');
  expect(host.querySelectorAll('[data-nex-receipt]')).toHaveLength(1);
  expect(host.textContent).toContain('Cancelamento solicitado');
  await render('other');
  expect(host.textContent).not.toContain(submissionId);
});

it('refuses without sending a positive decision or a target confirmation', async () => {
  await choose();
  const proposal = receipt();
  reply({ receipt: proposal });
  await click('cancel');
  reply({ receipt: { ...proposal, status: 'DENIED' } });
  await click('deny');
  expect(posts()[1]).toEqual({ receipt_id: proposal.receipt_id, approved: false });
  expect(control('result').textContent).toBe('Ação recusada');
});

it('rechecks an unknown outcome only via GET, never replays the POST', async () => {
  await choose();
  const proposal = receipt();
  reply({ receipt: proposal });
  await click('cancel');
  await click('checked');
  transport.mockRejectedValueOnce(new Error('interrupted'));
  reply({ receipts: [proposal] });
  await click('confirm');
  expect(control('confirm')).toBeNull();
  expect(host.textContent).toContain('Resultado incerto');
  reply({ receipts: [{ ...proposal, status: 'EXECUTED' }] });
  await click('reconcile');
  expect(control('result').textContent).toBe('Cancelada');
  expect(posts()).toHaveLength(2);
  expect(transport.mock.calls.slice(-2).map(([url]) => url)).toEqual([
    '/api/v1/nex/actions',
    '/api/v1/nex/actions',
  ]);
});

it('expires a proposal without authorizing it', async () => {
  vi.useFakeTimers();
  await choose();
  reply({ receipt: receipt() });
  await click('cancel');
  await click('checked');
  await act(async () => vi.advanceTimersByTime(300001));
  expect(control('confirm')).toBeNull();
  expect(host.textContent).toContain('expirou');
  expect(posts()).toHaveLength(1);
});

it.each(['COMPLETED', 'CANCEL_REQUESTED', 'CANCELLED', 'RECONCILIATION_REQUIRED'])(
  'cannot cancel %s',
  async (status) => {
    await choose('ORCHESTRATE', status);
    expect(control('read')).not.toBeNull();
    expect(control('cancel')).toBeNull();
  },
);

it('drops a proposal when privacy changes and hides it in other projects', async () => {
  await choose();
  reply({ receipt: receipt() });
  await click('cancel');
  await render(projectId, true);
  expect(host.textContent).not.toContain(submissionId);
  expect(control('open')).toBeNull();
  await render();
  expect(control('panel')).toBeNull();
  await render('');
  expect(control('open')).toBeNull();
  expect(posts()).toHaveLength(1);
});

it('aborts a pending proposal when the project changes', async () => {
  await choose();
  let resolve!: (response: Response) => void;
  transport.mockImplementationOnce(
    () =>
      new Promise((done) => {
        resolve = done;
      }),
  );
  await click('cancel');
  const signal = transport.mock.calls.at(-1)?.[1]?.signal;
  await render('other');
  expect(signal?.aborted).toBe(true);
  await act(async () => resolve(new Response(JSON.stringify({ receipt: receipt() }))));
  expect(control('panel')).toBeNull();
  expect(host.textContent).not.toContain(submissionId);
  expect(posts()).toHaveLength(1);
});

it.each([
  ['en', 'Confirm cancellation'],
  ['es', 'Confirmar cancelación'],
])('localizes the approval in %s', async (locale, title) => {
  await i18n.changeLanguage(locale);
  await choose();
  reply({ receipt: receipt() });
  await click('cancel');
  expect(control('confirm').textContent).toBe(title);
});
