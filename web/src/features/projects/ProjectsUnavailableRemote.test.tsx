// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';
import '../../i18n';
import { ProjectsUnavailable } from './ProjectsUnavailable';

const mocks = vi.hoisted(() => ({ onThisComputer: false }));
vi.mock('../../app/remoteRecovery', () => ({
  isLoopbackHostname: () => mocks.onThisComputer,
}));

it.each([
  ['a phone that cannot reach the computer', 'unreachable', false, true],
  ['the computer itself', 'unreachable', true, false],
  ['a database the computer cannot open', 'database', false, false],
] as const)('offers the way back through Connect: %s', async (_name, problem, local, offered) => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  mocks.onThisComputer = local;
  const node = document.createElement('div');
  document.body.append(node);
  const root = createRoot(node);
  await act(async () =>
    root.render(<ProjectsUnavailable problem={problem} onRetry={async () => {}} />),
  );
  expect(node.textContent?.includes('Reabrir pelo Connect')).toBe(offered);
  await act(async () => root.unmount());
  node.remove();
  vi.unstubAllGlobals();
});
