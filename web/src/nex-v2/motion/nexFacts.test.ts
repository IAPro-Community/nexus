import { expect, it } from 'vitest';
import { normalizeHudState } from '../nexV2Client';
import type { NexV2HudState } from '../nexV2Types';
import { FACT_ACTS, NexFactTracker } from './nexFacts';

const hud = (change: Partial<NexV2HudState>) =>
  normalizeHudState({ generated_at: String(Math.random()), ...change });
const session = (fingerprint: string, reason = 'QUESTION') => ({
  runtime_id: 'r1',
  provider: 'claude',
  reason,
  prompt_kind: 'none',
  fingerprint,
  updated_at: '',
});
const agent = (status: string) => ({ id: 'a1', project_id: 'p1', name: 'x', status });
const quota = (remaining_percent: number) => ({
  provider: 'claude',
  profile: 'main',
  health: '',
  availability: '',
  capacity_state: '',
  freshness: '',
  rate_limited: false,
  windows: [],
  limiting_window: { kind: '5h', status: 'OK', remaining_percent },
});
const kinds = (tracker: NexFactTracker, change: Partial<NexV2HudState>) =>
  tracker.observe(hud(change)).map((fact) => fact.kind);

it('uses the first reading only as a reference', () => {
  const tracker = new NexFactTracker();
  const already = { runtime_attention: [session('a')], agents: [agent('WORKING')] };
  expect(tracker.observe(null)).toEqual([]);
  expect(kinds(tracker, already)).toEqual([]);
  expect(kinds(tracker, already)).toEqual([]);
});

it('reports each question, end and failure once', () => {
  const tracker = new NexFactTracker();
  kinds(tracker, {});
  const waiting = { runtime_attention: [session('a')] };
  expect(kinds(tracker, waiting)).toEqual(['needs_reply']);
  expect(kinds(tracker, waiting)).toEqual([]);
  // It comes back after a poll that missed it: still the same question.
  kinds(tracker, {});
  expect(kinds(tracker, waiting)).toEqual([]);
  expect(kinds(tracker, { runtime_finished: [session('b', 'TASK_COMPLETED')] })).toEqual([
    'turn_finished',
  ]);
  expect(kinds(tracker, { runtime_finished: [session('c', 'ERROR')] })).toEqual(['agent_failed']);
});

it('notices when an agent starts, each time it starts', () => {
  const tracker = new NexFactTracker();
  kinds(tracker, { agents: [agent('IDLE')] });
  expect(kinds(tracker, { agents: [agent('WORKING')] })).toEqual(['agent_started']);
  expect(kinds(tracker, { agents: [agent('WORKING')] })).toEqual([]);
  kinds(tracker, { agents: [agent('IDLE')] });
  expect(kinds(tracker, { agents: [agent('RUNNING')] })).toEqual(['agent_started']);
});

it('notices a low quota and its return, not small swings', () => {
  const tracker = new NexFactTracker();
  kinds(tracker, { providers: [quota(40)] });
  expect(kinds(tracker, { providers: [quota(20)] })).toEqual([]);
  expect(kinds(tracker, { providers: [quota(14)] })).toEqual(['quota_low']);
  expect(kinds(tracker, { providers: [quota(12)] })).toEqual([]);
  expect(kinds(tracker, { providers: [quota(100)] })).toEqual(['quota_renewed']);
});

it('celebrates only a renewed quota: a finished turn is not a success', () => {
  const party = Object.entries(FACT_ACTS).filter(([, act]) => act === 'celebrate');
  expect(party).toEqual([['quota_renewed', 'celebrate']]);
});
