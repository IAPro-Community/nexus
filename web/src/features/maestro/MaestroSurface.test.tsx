// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type {
  MaestroCatalog,
  MaestroStatus,
  MaestroSubmissionSnapshot,
  MaestroSubmissionStatus,
  MaestroSubmissionStatusRow,
} from '../../types';

vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));

import { MaestroSurface } from './MaestroSurface';

const mission = (
  id: string,
  status: MaestroSubmissionStatus,
  over: Partial<MaestroSubmissionStatusRow> = {},
): MaestroSubmissionStatusRow => ({
  schemaVersion: 1,
  authority: 'MAESTRO',
  owner: 'MAESTRO',
  submissionId: id,
  status,
  runId: '',
  manifestId: 'plan',
  taskCount: 3,
  providers: ['codex', 'codex', 'claude'],
  createdAt: '',
  updatedAt: '',
  resultEvidence: 'RUN_STORE_OBSERVED',
  ...over,
});
const snapshot = (
  submissions: MaestroSubmissionStatusRow[],
  over: Partial<MaestroSubmissionSnapshot> = {},
): MaestroSubmissionSnapshot => ({
  schemaVersion: 1,
  authority: 'MAESTRO',
  owner: 'MAESTRO',
  delivery: 'SNAPSHOT_POLL',
  replayable: false,
  projectId: 'p1',
  cursor: 'c',
  changed: true,
  total: submissions.length,
  offset: 0,
  limit: 20,
  nextOffset: null,
  submissions,
  ...over,
});

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const create = vi.fn();
const mount = (onCreate: (() => void) | undefined = create) =>
  act(async () => root.render(<MaestroSurface projectId="p1" onCreateMission={onCreate} />));
const buttons = (name: string) =>
  [...document.querySelectorAll('button')].filter((entry) => entry.textContent?.trim() === name);
const click = (name: string, index = 0) => act(async () => buttons(name)[index].click());
const list = () => vi.mocked(nexusApi.listMaestroSubmissions);

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
  vi.spyOn(nexusApi, 'listMaestroSubmissions').mockResolvedValue(snapshot([]));
  vi.spyOn(nexusApi, 'cancelMaestroSubmission').mockResolvedValue(mission('m1', 'CANCELLED'));
  vi.spyOn(nexusApi, 'importMaestroSubmissionUsage').mockResolvedValue({
    imported: 0,
    skipped: 0,
    conflicts: 0,
  });
  vi.spyOn(nexusApi, 'getMaestroStatus').mockResolvedValue({
    available: true,
    mode: 'x',
    capabilities: { version: 'bridge-v1', installed_version: '1.9.0', modes: [], skills: [] },
  } as MaestroStatus);
  vi.spyOn(nexusApi, 'getMaestroCatalog').mockResolvedValue({
    operational: null,
  } as unknown as MaestroCatalog);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('MaestroSurface missions', () => {
  it('groups by what each mission needs and names each provider once', async () => {
    list().mockResolvedValue(
      snapshot([
        mission('m1', 'COMPLETED'),
        mission('m2', 'DISPATCHED'),
        mission('m3', 'RECONCILIATION_REQUIRED'),
      ]),
    );
    await mount();
    const headings = [...container.querySelectorAll('h2')].map((entry) => entry.textContent);
    expect(headings).toEqual(['Paradas', 'Em andamento', 'Missões anteriores']);
    expect(container.textContent).toContain('Missão com 3 tarefas');
    expect(container.textContent).toContain('Codex, Claude');
    expect(container.textContent).not.toContain('Codex, Codex');
    expect(buttons('Cancelar missão')).toHaveLength(1);
  });

  it('shows measured usage only, never a zero for what was not measured', async () => {
    list().mockResolvedValue(
      snapshot([
        mission('m1', 'COMPLETED', {
          usage: {
            schemaVersion: 1,
            evidence: 'RUN_STORE_OBSERVED',
            tokensInput: 1200,
            tokensOutput: null,
            tokensCached: null,
            tokensReasoning: null,
            durationMs: null,
          },
        }),
      ]),
    );
    await mount();
    expect(container.textContent).toContain('Tokens de entrada1.200');
    expect(container.textContent).not.toContain('Tokens de saída');
    expect(container.textContent).not.toContain('Duração');
  });

  it('asks before cancelling and leaves the outcome to the Maestro', async () => {
    list().mockResolvedValue(snapshot([mission('m1', 'DISPATCHED')]));
    await mount();
    await click('Cancelar missão');
    expect(nexusApi.cancelMaestroSubmission).not.toHaveBeenCalled();
    expect(document.querySelector('[role="alertdialog"]')).not.toBeNull();
    await click('Cancelar missão', buttons('Cancelar missão').length - 1);
    expect(nexusApi.cancelMaestroSubmission).toHaveBeenCalledWith('p1', 'm1');
    expect(container.textContent).toContain('Em execução');
  });

  it('says a refused cancellation was not confirmed', async () => {
    list().mockResolvedValue(snapshot([mission('m1', 'DISPATCHED')]));
    vi.mocked(nexusApi.cancelMaestroSubmission).mockRejectedValue(new Error('no'));
    await mount();
    await click('Cancelar missão');
    await click('Cancelar missão', buttons('Cancelar missão').length - 1);
    expect(container.textContent).toContain('O cancelamento não foi confirmado');
  });

  it('does not call an unreachable Maestro an empty queue', async () => {
    list().mockRejectedValueOnce(new Error('503'));
    await mount();
    expect(container.textContent).toContain('Não foi possível consultar as missões');
    expect(container.textContent).not.toContain('Nenhuma missão ainda');
    await click('Tentar novamente');
    expect(container.textContent).toContain('Nenhuma missão ainda');
  });

  it('walks pages with the offset the Maestro gave', async () => {
    list().mockImplementation(async (_id, query) =>
      query?.offset
        ? snapshot([mission('old', 'FAILED')], { total: 21, offset: 20 })
        : snapshot([mission('new', 'COMPLETED')], { total: 21, nextOffset: 20 }),
    );
    await mount();
    await click('Próxima página');
    expect(list()).toHaveBeenLastCalledWith('p1', { limit: 20, offset: 20 });
    expect(container.textContent).toContain('21 a 21 de 21');
    expect(container.textContent).toContain('Falhou');
  });

  it('offers to create only when the Composer is on', async () => {
    await mount();
    await click('Criar missão no Composer');
    expect(create).toHaveBeenCalledOnce();
    act(() => root.unmount());
    root = createRoot(container);
    await act(async () => root.render(<MaestroSurface projectId="p1" />));
    expect(buttons('Criar missão no Composer')).toHaveLength(0);
  });
});

describe('MaestroSurface skills', () => {
  const skills = [
    { id: 'review', name: 'Revisão', category: 'Quality', risk: 'high', description: 'Lê o diff' },
    { id: 'docs', category: 'Docs', triggers: ['readme'] },
  ];

  it('shows the release, not the contract, and invents no risk', async () => {
    vi.mocked(nexusApi.getMaestroCatalog).mockResolvedValue({
      operational: skills,
    } as unknown as MaestroCatalog);
    await mount();
    await click('Skills');
    expect(container.textContent).toContain('Maestro v1.9.0');
    expect(container.textContent).not.toContain('bridge-v1');
    const rows = [...container.querySelectorAll('li')].map((row) => row.textContent);
    expect(rows[0]).toContain('Risco: high');
    expect(rows[1]).not.toContain('Risco');
    expect(container.textContent).toContain('2 skills');
  });

  it('separates no skills from a failed read', async () => {
    await mount();
    await click('Skills');
    expect(container.textContent).toContain('Nenhuma skill encontrada');
    vi.mocked(nexusApi.getMaestroStatus).mockRejectedValue(new Error('x'));
    vi.mocked(nexusApi.getMaestroCatalog).mockRejectedValue(new Error('x'));
    await click('Atualizar');
    expect(container.textContent).toContain('Não foi possível ler as skills');
    expect(container.textContent).not.toContain('Nenhuma skill encontrada');
  });

  it('reads the version again after Maestro is installed or updated', async () => {
    const status = vi.spyOn(nexusApi, 'getMaestroStatus');
    await mount();
    const before = status.mock.calls.length;
    await act(async () => window.dispatchEvent(new CustomEvent('nexus:system-updates')));
    expect(status.mock.calls.length).toBeGreaterThan(before);
  });
});
