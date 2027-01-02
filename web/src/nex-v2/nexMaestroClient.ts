import type {
  MaestroSubmissionSnapshot,
  MaestroSubmissionStatus,
  MaestroSubmissionStatusRow,
} from '../typeDefs/maestro';
import { authedFetch } from './nexTransport';
import type { NexV2ActionReceipt } from './nexV2Types';

const read = 'read_maestro_submission';
const cancel = 'cancel_maestro_submission';
const actions = '/api/v1/nex/actions';
const cancellable = ['PENDING_WORKER', 'CLAIMED', 'DISPATCHED'];
const statuses = [
  ...cancellable,
  'CANCEL_REQUESTED',
  'RECONCILIATION_REQUIRED',
  'COMPLETED',
  'FAILED',
  'BLOCKED',
  'TIMED_OUT',
  'CANCELLED',
];
const proposals = new WeakSet<NexV2ActionReceipt>();

export type NexMaestroAction = typeof read | typeof cancel;

export interface NexMaestroList {
  submissions: MaestroSubmissionStatusRow[];
  canCancel: boolean;
  total: number;
  projectName?: string;
}

export class NexMaestroError extends Error {
  constructor(readonly code: 'unavailable' | 'forbidden' | 'changed' | 'invalid' | 'unknown') {
    super(code);
  }
}

function validProject(id: string) {
  return typeof id === 'string' && /^[A-Za-z0-9_:-][A-Za-z0-9._:-]{0,127}$/.test(id);
}

function validId(id: string) {
  return typeof id === 'string' && /^[A-Za-z0-9._:-]{8,128}$/.test(id);
}

function validStatus(value: unknown): value is MaestroSubmissionStatus {
  return typeof value === 'string' && statuses.includes(value);
}

async function request<T>(url: string, signal?: AbortSignal, body?: object): Promise<T> {
  signal?.throwIfAborted();
  try {
    const response = await authedFetch(url, {
      signal,
      retryAuth: false,
      ...(body && { method: 'POST', includeJson: true, body: JSON.stringify(body) }),
    });
    if (response.status === 401 || response.status === 403) throw new NexMaestroError('forbidden');
    if (response.status === 404 || response.status === 409) throw new NexMaestroError('changed');
    if (response.status === 400) throw new NexMaestroError('invalid');
    if (!response.ok) throw new NexMaestroError('unavailable');
    const result = await response.json();
    signal?.throwIfAborted();
    return result as T;
  } catch (error) {
    signal?.throwIfAborted();
    if (error instanceof NexMaestroError) throw error;
    throw new NexMaestroError('unavailable');
  }
}

function validRow(row: MaestroSubmissionStatusRow) {
  return (
    row?.schemaVersion === 1 &&
    row.owner === 'MAESTRO' &&
    row.authority === 'MAESTRO' &&
    row.resultEvidence === 'RUN_STORE_OBSERVED' &&
    validId(row.submissionId) &&
    validStatus(row.status) &&
    Number.isInteger(row.taskCount) &&
    row.taskCount >= 1 &&
    row.taskCount <= 32 &&
    Array.isArray(row.providers) &&
    row.providers.length === row.taskCount &&
    row.providers.every((provider) => typeof provider === 'string') &&
    [row.runId, row.manifestId, row.createdAt, row.updatedAt].every((v) => typeof v === 'string')
  );
}

export async function listNexMaestroSubmissions(
  projectId: string,
  signal?: AbortSignal,
): Promise<NexMaestroList> {
  if (!validProject(projectId)) throw new NexMaestroError('invalid');
  const projects = await request<{ id: string; name?: string; maestro_mode: string }[]>(
    '/api/v1/projects',
    signal,
  );
  const matches = Array.isArray(projects) ? projects.filter((p) => p?.id === projectId) : [];
  if (matches.length !== 1) throw new NexMaestroError('changed');
  const { name, maestro_mode: mode } = matches[0];
  if (mode !== 'ORCHESTRATE' && mode !== 'ASSIST') throw new NexMaestroError('forbidden');
  const projectName = typeof name === 'string' && !/[/\\]/.test(name) ? name.trim() : undefined;
  const url = `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/submissions`;
  const submissions: MaestroSubmissionStatusRow[] = [];
  const ids = new Set<string>();
  let maestroProject: string | undefined;
  let total = 0;
  // The Core reviews at most four pages. Maestro's workspace ID is distinct from Nexus's ID.
  for (let offset = 0; offset < 400; offset += 100) {
    const page = await request<MaestroSubmissionSnapshot>(
      `${url}?limit=100&offset=${offset}`,
      signal,
    );
    const rows = page?.submissions ?? [];
    if (
      page?.schemaVersion !== 1 ||
      page.authority !== 'MAESTRO' ||
      page.owner !== 'MAESTRO' ||
      page.delivery !== 'SNAPSHOT_POLL' ||
      page.replayable !== false ||
      page.changed !== true ||
      !validId(page.projectId) ||
      !/^s1:[0-9a-f]{64}$/.test(page.cursor) ||
      page.offset !== offset ||
      page.limit !== 100 ||
      !Number.isSafeInteger(page.total) ||
      page.total < offset ||
      page.total > 1000000 ||
      !Array.isArray(rows) ||
      rows.length !== Math.min(100, page.total - offset) ||
      page.nextOffset !== (offset + 100 < page.total ? offset + 100 : null)
    )
      throw new NexMaestroError('invalid');
    if (maestroProject && (maestroProject !== page.projectId || total !== page.total))
      throw new NexMaestroError('changed');
    maestroProject = page.projectId;
    total = page.total;
    for (const row of rows) {
      if (!validRow(row)) throw new NexMaestroError('invalid');
      if (ids.has(row.submissionId)) throw new NexMaestroError('changed');
      ids.add(row.submissionId);
      submissions.push(row);
    }
    if (page.nextOffset === null) break;
  }
  return { submissions, total, canCancel: mode === 'ORCHESTRATE', projectName };
}

function validReceipt(receipt: NexV2ActionReceipt) {
  const params = receipt?.params;
  return (
    receipt?.owner === 'maestro' &&
    typeof receipt.receipt_id === 'string' &&
    /^rcpt-[0-9a-f]{16}$/.test(receipt.receipt_id) &&
    typeof receipt.created_at === 'string' &&
    Number.isFinite(Date.parse(receipt.created_at)) &&
    params &&
    validProject(params.project_id) &&
    validId(params.submission_id) &&
    validStatus(params.status) &&
    typeof params.revision === 'string' &&
    /^[a-f0-9]{64}$/.test(params.revision) &&
    ((receipt.action_id === read && receipt.risk === 'read') ||
      (receipt.action_id === cancel &&
        receipt.risk === 'mutate' &&
        cancellable.includes(params.status)))
  );
}

export async function proposeNexMaestroAction(
  projectId: string,
  submissionId: string,
  action: NexMaestroAction,
  signal?: AbortSignal,
): Promise<NexV2ActionReceipt> {
  if (!validProject(projectId) || !validId(submissionId) || (action !== read && action !== cancel))
    throw new NexMaestroError('invalid');
  const result = await request<{ receipt: NexV2ActionReceipt }>(actions + '/propose', signal, {
    action_id: action,
    params: { project_id: projectId, submission_id: submissionId },
  });
  const receipt = result?.receipt;
  if (
    !validReceipt(receipt) ||
    receipt.status !== 'PROPOSED' ||
    receipt.completed_at != null ||
    receipt.action_id !== action ||
    receipt.params?.project_id !== projectId ||
    receipt.params.submission_id !== submissionId
  )
    throw new NexMaestroError('invalid');
  Object.freeze(receipt.params);
  proposals.add(receipt);
  return Object.freeze(receipt);
}

export function nexMaestroObservedStatus(
  receipt: NexV2ActionReceipt,
): MaestroSubmissionStatus | undefined {
  if (receipt.action_id === cancel) {
    if (receipt.status === 'APPROVED') return 'CANCEL_REQUESTED';
    if (receipt.status === 'EXECUTED') return 'CANCELLED';
  }
  if (
    receipt.action_id === read &&
    receipt.status === 'EXECUTED' &&
    typeof receipt.summary === 'string'
  ) {
    const status = /^Maestro submission: ([A-Z_]+)$/.exec(receipt.summary)?.[1];
    if (validStatus(status)) return status;
  }
  return undefined;
}

function matchesDecision(result: NexV2ActionReceipt, proposal: NexV2ActionReceipt) {
  return (
    validReceipt(result) &&
    result.receipt_id === proposal.receipt_id &&
    result.action_id === proposal.action_id &&
    result.created_at === proposal.created_at &&
    result.params?.project_id === proposal.params?.project_id &&
    result.params?.submission_id === proposal.params?.submission_id &&
    result.params?.revision === proposal.params?.revision &&
    result.params?.status === proposal.params?.status &&
    (['DENIED', 'FAILED', 'UNAVAILABLE'].includes(result.status) ||
      !!nexMaestroObservedStatus(result))
  );
}

export async function reconcileNexMaestroAction(
  receipt: NexV2ActionReceipt,
  signal?: AbortSignal,
): Promise<NexV2ActionReceipt> {
  if (!validReceipt(receipt)) throw new NexMaestroError('invalid');
  try {
    const data = await request<{ receipts: NexV2ActionReceipt[] }>(actions, signal);
    const matches = Array.isArray(data?.receipts)
      ? data.receipts.filter((r) => r?.receipt_id === receipt.receipt_id)
      : [];
    if (matches.length === 1 && matchesDecision(matches[0], receipt)) return matches[0];
  } catch {
    signal?.throwIfAborted();
  }
  throw new NexMaestroError('unknown');
}

export async function confirmNexMaestroAction(
  receipt: NexV2ActionReceipt,
  approved: boolean,
  signal?: AbortSignal,
): Promise<NexV2ActionReceipt> {
  signal?.throwIfAborted();
  if (typeof approved !== 'boolean' || !proposals.delete(receipt))
    throw new NexMaestroError('invalid');
  try {
    const data = await request<{ receipt: NexV2ActionReceipt }>(actions + '/confirm', signal, {
      receipt_id: receipt.receipt_id,
      approved,
      ...(approved &&
        receipt.action_id === cancel && { confirm_submission_id: receipt.params?.submission_id }),
    });
    if (matchesDecision(data?.receipt, receipt)) return data.receipt;
  } catch (error) {
    signal?.throwIfAborted();
    if (error instanceof NexMaestroError && error.code !== 'unavailable') throw error;
  }
  // The decision may already be durable. Only inspect the same session's receipts.
  return reconcileNexMaestroAction(receipt, signal);
}
