import { describe, it, expect } from 'vitest';
import {
  parseRoutineReviews,
  parseSchedule,
  routineDue,
  routineSnapshot,
  defaults,
} from './nexRoutines';
import type { NexV2HudState } from './nexV2Types';
describe('local HUD routines', () => {
  it('rejects malformed schedules, defaults to disabled and filters unknown actions', () => {
    for (const raw of [null, '{', 'null', '{"time":"25:00","paused":false,"enabled":["agents"]}'])
      expect(parseSchedule(raw)).toEqual(defaults);
    expect(
      parseSchedule(JSON.stringify({ ...defaults, enabled: ['agents', 'run', 'agents'] })).enabled,
    ).toEqual(['agents']);
  });
  it('uses local clock boundaries and does not run when paused or revoked', () => {
    const s = parseSchedule(JSON.stringify({ ...defaults, enabled: ['morning'] }));
    const time = new Date(2026, 11, 28, 8, 0);
    expect(routineDue(s, new Date(+time - 1))).toBe(false);
    expect(routineDue(s, time)).toBe(true);
    expect(routineDue({ ...s, paused: true }, time)).toBe(false);
    expect(routineDue(defaults, time)).toBe(false);
    expect(routineDue(s, new Date(2026, 11, 29, 0, 0))).toBe(false);
  });
  it('counts only current evidence and does not infer failures from missing data', () => {
    const now = new Date('2026-12-28T08:00:00Z');
    const waiting = { project_id: 'p', runtime_id: 'r', updated_at: '2026-12-28T07:45:00Z' };
    const hud = {
      project_id: 'p',
      missions: [{ project_id: 'q', needs_user: true }],
      providers: null,
      runtime_attention: [
        waiting,
        waiting,
        { ...waiting, project_id: 'q', runtime_id: 'other' },
        { ...waiting, runtime_id: 'unknown', updated_at: '' },
      ],
      alerts: [{ acked: true }, { snoozed_until: '2026-12-28T09:00:00Z' }, { acked: false }],
    } as unknown as NexV2HudState;
    expect(routineSnapshot(hud, now)).toEqual({
      missions: 0,
      decisions: 0,
      waiting: 2,
      longWait: 1,
      finished: 0,
      alerts: 1,
      quota: null,
    });
  });
});
it('rejects invalid history and strips data outside the date and step whitelist', () => {
  for (const raw of [
    null,
    '{',
    '{}',
    '[{}]',
    '[{"at":42,"steps":["shell"]}]',
    '[{"at":9999999999999999,"steps":["agents"]}]',
    '[{"at":42,"steps":["agents","agents"]}]',
  ]) {
    expect(parseRoutineReviews(raw)).toBeNull();
  }
  expect(parseRoutineReviews('[]')).toEqual([]);
  expect(parseRoutineReviews('[{"at":42,"steps":["morning"],"text":"private"}]')).toEqual([
    { at: 42, steps: ['morning'] },
  ]);
});
