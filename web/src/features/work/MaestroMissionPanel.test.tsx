// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { MaestroSubmissionSnapshot, Project } from '../../types';
import { MaestroMissionPanel } from './MaestroMissionPanel';

const snapshot = (id: string): MaestroSubmissionSnapshot => ({
  schemaVersion: 1,
  authority: 'MAESTRO',
  owner: 'MAESTRO',
  delivery: 'SNAPSHOT_POLL',
  replayable: false,
  projectId: id,
  cursor: 'stable',
  changed: true,
  total: 1,
  offset: 0,
  limit: 20,
  nextOffset: null,
  submissions: [
    {
      schemaVersion: 1,
      authority: 'MAESTRO',
      owner: 'MAESTRO',
      submissionId: 'job-' + id,
      status: 'CLAIMED',
      runId: 'run',
      manifestId: 'plan',
      taskCount: 1,
      providers: ['local'],
      createdAt: '',
      updatedAt: '',
      resultEvidence: 'RUN_STORE_OBSERVED',
    },
  ],
});

let root: ReturnType<typeof createRoot>;
let node: HTMLDivElement;
const show = (id: string) =>
  act(async () => {
    root.render(<MaestroMissionPanel project={{ id } as Project} />);
  });
const expand = () =>
  act(async () => {
    const details = node.querySelector('details')!;
    details.open = true;
    details.dispatchEvent(new Event('toggle'));
  });
const tick = (delay: number) =>
  act(async () => {
    await vi.advanceTimersByTimeAsync(delay);
  });

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.useFakeTimers();
  node = document.createElement('div');
  document.body.append(node);
  root = createRoot(node);
  vi.spyOn(nexusApi, 'importMaestroSubmissionUsage').mockResolvedValue({
    imported: 0,
    skipped: 0,
    conflicts: 0,
  });
});
afterEach(async () => {
  await act(async () => root.unmount());
  node.remove();
  vi.restoreAllMocks();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it('does not poll a closed panel, and imports the same receipt cursor just once', async () => {
  const list = vi.spyOn(nexusApi, 'listMaestroSubmissions').mockResolvedValue(snapshot('a'));
  await show('a');
  await tick(5000);
  expect(list).not.toHaveBeenCalled();
  await expand();
  await tick(4100);
  expect(list).toHaveBeenCalledTimes(2);
  expect(nexusApi.importMaestroSubmissionUsage).toHaveBeenCalledOnce();
});

it('accepts a slow response and clears a transient error after recovery', async () => {
  const response = Promise.withResolvers<MaestroSubmissionSnapshot>();
  const list = vi
    .spyOn(nexusApi, 'listMaestroSubmissions')
    .mockRejectedValueOnce(new Error('offline'))
    .mockReturnValue(response.promise);
  await show('a');
  await expand();
  expect(node.textContent).toContain('O Maestro não respondeu');
  await tick(4000);
  await tick(5000);
  expect(list).toHaveBeenCalledTimes(2);
  await act(async () => response.resolve(snapshot('a')));
  expect(node.textContent).toContain('job-a');
  expect(node.textContent).not.toContain('O Maestro não respondeu');
});

it('ignores a delayed cancellation after the user switches projects', async () => {
  const cancel = Promise.withResolvers<MaestroSubmissionSnapshot['submissions'][number]>();
  vi.spyOn(nexusApi, 'cancelMaestroSubmission').mockReturnValue(cancel.promise);
  const list = vi
    .spyOn(nexusApi, 'listMaestroSubmissions')
    .mockImplementation(async (id) => snapshot(id));
  await show('a');
  await expand();
  await act(async () => node.querySelector('button')!.click());
  expect(nexusApi.cancelMaestroSubmission).toHaveBeenCalledWith('a', 'job-a');
  await show('b');
  await expand();
  await act(async () => cancel.resolve(snapshot('a').submissions[0]));
  expect(list.mock.calls.map((call) => call[0])).toEqual(['a', 'b']);
  expect(node.textContent).toContain('job-b');
  expect(node.textContent).not.toContain('job-a');
});

it('keeps the queue live while a slow usage import is pending and retries on failure', async () => {
  const usage =
    Promise.withResolvers<Awaited<ReturnType<typeof nexusApi.importMaestroSubmissionUsage>>>();
  const list = vi.spyOn(nexusApi, 'listMaestroSubmissions').mockResolvedValue(snapshot('a'));
  const importUsage = vi
    .mocked(nexusApi.importMaestroSubmissionUsage)
    .mockReturnValueOnce(usage.promise);
  await show('a');
  await expand();
  list.mockResolvedValue({ ...snapshot('a'), cursor: 'next', total: 0, submissions: [] });
  await tick(4000);
  expect(list).toHaveBeenCalledTimes(2);
  expect(node.textContent).not.toContain('job-a');
  list.mockResolvedValue(snapshot('a'));
  await tick(4000);
  expect(importUsage).toHaveBeenCalledOnce();
  await act(async () => usage.reject(new Error('busy')));
  await tick(4000);
  expect(importUsage).toHaveBeenCalledTimes(2);
  expect(node.textContent).toContain('job-a');
});
