import { describe, expect, it } from 'vitest';
import { parseRouteLocation } from '../../app/routes';
import type { RuntimeSession } from '../../types';
import { phoneTerminalTarget } from './phoneTerminalRoute';

const rt = (runtime_id: string, state: string, agent_id?: string) =>
  ({ runtime_id, state, agent_id, started_at: '2026-12-24T08:00:00Z' }) as RuntimeSession;
const target = (path: string, runtimes: RuntimeSession[], preferred: string[] = []) =>
  phoneTerminalTarget(parseRouteLocation(path), runtimes, preferred);

describe('phone terminal address', () => {
  it('opens the runtime of the link', () => {
    expect(target('/p/x/terminals/r1', [])).toEqual({ kind: 'runtime', runtimeId: 'r1' });
  });
  it('follows the agent when the link is from a finished run', () => {
    expect(
      target('/p/x/terminals/r1', [rt('r1', 'STOPPED', 'a'), rt('r2', 'RUNNING', 'a')]),
    ).toEqual({ kind: 'runtime', runtimeId: 'r2' });
  });
  it('returns to the last terminal still running', () => {
    const runtimes = [rt('r1', 'RUNNING'), rt('r2', 'RUNNING'), rt('r3', 'STOPPED')];
    expect(target('/p/x/terminals', runtimes, ['r3', 'r2'])).toEqual({
      kind: 'runtime',
      runtimeId: 'r2',
    });
    expect(target('/p/x/terminals', [])).toEqual({ kind: 'empty' });
  });
  it('leaves agents without a run to the regular screen', () => {
    expect(target('/p/x/agents/a', [])).toBeNull();
    expect(target('/p/x/overview', [])).toBeNull();
  });

  it('leaves an open browser on the screen, but a linked terminal still wins', () => {
    const at = (path: string) => phoneTerminalTarget(parseRouteLocation(path), [], [], true);
    expect(at('/p/a/terminals')).toBeNull();
    expect(at('/p/a/terminals/rt-1')).toEqual({ kind: 'runtime', runtimeId: 'rt-1' });
  });
});
