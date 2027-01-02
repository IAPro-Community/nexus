import { describe, expect, it } from 'vitest';
import { NEX_ACTS } from './nexActs';
import { NexBrain, type NexIntent, type NexSituation } from './nexBrain';
import { createNexRandom } from './nexRandom';

const calm: NexSituation = { mood: 'idle', thinking: false, listening: false, strolling: 0 };
const nex = (change: Partial<NexSituation> = {}, seed = 3) => {
  const brain = new NexBrain(createNexRandom(seed), 0);
  brain.setSituation({ ...calm, ...change }, 0);
  return brain;
};
const watch = (brain: NexBrain, seconds: number, from = 0) => {
  const seen: (NexIntent & { at: number })[] = [];
  for (let at = from; at <= from + seconds * 1000; at += 100) seen.push({ ...brain.step(at), at });
  return seen;
};
const acts = (seen: { act: string | null }[]) => new Set(seen.map((s) => s.act).filter(Boolean));

describe('NexBrain with the person', () => {
  it.each(['idle', 'working', 'attention'] as const)('answers a poke while %s', (mood) => {
    const brain = nex({ mood });
    brain.poke(1000);
    expect(brain.step(1050).act).toBe('poke');
  });

  it('gets dizzy after five quick pokes, not after five slow ones', () => {
    const quick = nex();
    for (let i = 0; i < 5; i++) quick.poke(1000 + i * 200);
    expect(quick.step(1900).act).toBe('dizzy');
    const slow = nex();
    for (let i = 0; i < 5; i++) slow.poke(1000 + i * 2000);
    expect(slow.step(9100).act).toBe('poke');
  });

  it('enjoys being petted even while agents work', () => {
    const brain = nex({ mood: 'working' });
    brain.stroke(500);
    expect(brain.step(600)).toMatchObject({ activity: 'petting' });
    expect(brain.step(3000).activity).toBe('working');
  });

  it('dangles while carried and lands when dropped', () => {
    const brain = nex();
    brain.grab(100);
    expect(brain.step(200).activity).toBe('held');
    brain.drop(900);
    expect(brain.step(950).act).toBe('land');
  });

  it('follows the mouse and stops when it leaves', () => {
    const brain = nex();
    brain.look({ yaw: 0.4, pitch: 0.1 }, 100);
    expect(brain.step(150).gaze).toEqual({ yaw: 0.4, pitch: 0.1 });
    brain.leave(200);
    expect(brain.step(250).gaze).not.toEqual({ yaw: 0.4, pitch: 0.1 });
  });
});

describe('NexBrain alone', () => {
  it('plays different games and never the same one twice in a row', () => {
    const seen = watch(nex(), 7 * 60);
    const order = seen
      .filter((s, i) => s.act && s.act !== seen[i - 1]?.act)
      .map((s) => s.act as string);
    expect(new Set(order).size).toBeGreaterThan(4);
    for (let i = 1; i < order.length; i++) expect(order[i]).not.toBe(order[i - 1]);
  });

  it('falls asleep after eight quiet minutes and wakes up when touched', () => {
    const brain = nex();
    const seen = watch(brain, 9 * 60);
    expect(seen.find((s) => s.activity === 'asleep')?.at).toBeGreaterThanOrEqual(8 * 60_000);
    brain.poke(9 * 60_000 + 500);
    expect(brain.step(9 * 60_000 + 600)).toMatchObject({ act: 'wake', activity: 'idle' });
  });

  it('does not sleep while agents work', () => {
    const seen = watch(nex({ mood: 'working' }), 10 * 60);
    expect(seen.some((s) => s.activity === 'asleep')).toBe(false);
  });

  it('repeats the same schedule for the same seed', () => {
    const run = () => watch(nex({}, 11), 120).map((s) => s.act);
    expect(run()).toEqual(run());
  });
});

describe('NexBrain and facts', () => {
  it('lets reactions finish, in order and without piling up', () => {
    const brain = nex();
    brain.react('finish', 0);
    brain.react('call', 100);
    brain.react('call', 200);
    const order = watch(brain, 20)
      .map((s) => s.act)
      .filter((id, i, all) => id && id !== all[i - 1]);
    expect(order.slice(0, 2)).toEqual(['finish', 'call']);
    expect(order.filter((id) => id === 'call')).toHaveLength(1);
  });

  it('is not interrupted by a poke in the middle of a reaction', () => {
    const brain = nex();
    brain.react('worry', 0);
    brain.poke(100);
    expect(brain.step(200).act).toBe('worry');
  });

  it('plays no games when something is critical, but still reacts', () => {
    const brain = nex({ mood: 'critical' });
    expect(acts(watch(brain, 60)).size).toBe(0);
    brain.react('worry', 60_100);
    expect(brain.step(60_200)).toMatchObject({ act: 'worry', tone: 'critical' });
  });

  it('is still while offline', () => {
    const brain = nex({ mood: 'offline' });
    brain.poke(100);
    brain.react('celebrate', 200);
    const seen = watch(brain, 30);
    expect(acts(seen).size).toBe(0);
    expect(seen.every((s) => s.activity === 'offline')).toBe(true);
  });

  it('ends every gesture', () => {
    for (const id of Object.keys(NEX_ACTS) as (keyof typeof NEX_ACTS)[]) {
      const brain = nex();
      brain.react(id, 0);
      expect(brain.step(10).act).toBe(id);
      expect(brain.step(NEX_ACTS[id].sec * 1000 + 1).act).toBeNull();
    }
  });
});
