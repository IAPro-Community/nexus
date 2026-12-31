import { describe, expect, it } from 'vitest';
import type { NexFact } from './motion/nexFacts';
import { createNexRandom } from './motion/nexRandom';
import { NEX_LINES, nexLineSizes } from './nexLines';
import {
  isNexSilent,
  NEX_TOPICS,
  NexSpeechDirector,
  type NexMoment,
  type NexUtterance,
} from './nexSpeechDirector';

const MINUTE = 60_000;
const calm: NexMoment = {
  now: 0,
  hour: 10,
  weekday: 2,
  level: 'chatty',
  silent: false,
  busy: false,
  working: 0,
  waiting: 0,
  lowestQuota: null,
};
const director = (seed = 7) => new NexSpeechDirector(nexLineSizes(), createNexRandom(seed), 0);
const listen = (nex: NexSpeechDirector, minutes: number, change: Partial<NexMoment> = {}) => {
  const said: (NexUtterance & { at: number })[] = [];
  for (let at = 0; at < minutes * MINUTE; at += 20_000) {
    const line = nex.smallTalk({ ...calm, ...change, now: at });
    if (line) said.push({ ...line, at });
  }
  return said;
};
const fact = (kind: NexFact['kind'], id = kind): NexFact => ({ id, kind, provider: 'Claude' });

describe('when Nex talks', () => {
  it('says hello first and then talks at most every four minutes', () => {
    const said = listen(director(), 8 * 60);
    expect(said[0].topic).toBe('morning');
    expect(said.length).toBeGreaterThan(60);
    for (let i = 1; i < said.length; i++)
      expect(said[i].at - said[i - 1].at).toBeGreaterThanOrEqual(4 * MINUTE);
  });

  it('does not repeat any of the last twenty lines', () => {
    for (const seed of [1, 2, 3]) {
      const ids = listen(director(seed), 24 * 60).map((line) => line.id);
      ids.forEach((id, i) => expect(ids.slice(Math.max(0, i - 20), i)).not.toContain(id));
    }
  });

  it('keeps quiet when asked, when busy and at the quiet level', () => {
    for (const change of [
      { silent: true },
      { busy: true },
      { level: 'quiet' as const },
    ] satisfies Partial<NexMoment>[]) {
      const nex = director();
      expect(listen(nex, 60, change)).toEqual([]);
      expect(nex.remark(fact('agent_started'), { ...calm, ...change })).toBeNull();
    }
  });

  it('is calmer as a companion', () => {
    const said = listen(director(), 121, { level: 'companion' });
    expect(said.length).toBeLessThanOrEqual(7);
    expect(said.length).toBeGreaterThan(3);
  });
});

describe('what Nex says', () => {
  it('only mentions what is true at the moment', () => {
    const topics = new Set(listen(director(), 24 * 60).map((line) => line.topic));
    for (const absent of ['workingOne', 'workingMany', 'waiting', 'summary', 'quota', 'friday'])
      expect(topics).not.toContain(absent);
    const busyDay = new Set(
      listen(director(), 24 * 60, { working: 3, waiting: 1, lowestQuota: 9 }).map((l) => l.topic),
    );
    for (const present of ['workingMany', 'waiting', 'quota']) expect(busyDay).toContain(present);
  });

  it('comments on facts without flooding and leaves warnings to the bubble', () => {
    const nex = director();
    expect(nex.remark(fact('agent_started'), calm)?.topic).toBe('started');
    expect(nex.remark(fact('agent_started'), { ...calm, now: 30_000 })).toBeNull();
    expect(nex.remark(fact('quota_renewed'), { ...calm, now: 2 * MINUTE })?.topic).toBe('renewed');
    for (const kind of ['needs_reply', 'agent_failed', 'mission_waiting', 'turn_finished'] as const)
      expect(nex.remark(fact(kind), { ...calm, now: 60 * MINUTE })).toBeNull();
  });

  it('counts finished turns even while silent', () => {
    const nex = director();
    nex.remark(fact('turn_finished'), { ...calm, silent: true });
    nex.remark(fact('turn_finished'), { ...calm, silent: true });
    const summary = listen(nex, 24 * 60).find((line) => line.topic === 'summary');
    expect(summary?.values.turns).toBe(2);
  });
});

describe('the catalog', () => {
  const languages = Object.keys(NEX_LINES) as (keyof typeof NEX_LINES)[];

  it('has the same lines and placeholders in the three languages', () => {
    expect(languages).toEqual(['pt-BR', 'en', 'es']);
    const holes = (text: string) => (text.match(/{{\w+}}/g) ?? []).sort();
    for (const topic of NEX_TOPICS)
      for (const language of languages) {
        const lines = NEX_LINES[language][topic];
        expect(lines).toHaveLength(NEX_LINES['pt-BR'][topic].length);
        expect(lines.length).toBeGreaterThan(1);
        lines.forEach((text, index) => {
          expect(holes(text)).toEqual(holes(NEX_LINES['pt-BR'][topic][index]));
          expect(text.length).toBeLessThanOrEqual(120);
        });
      }
  });

  it('never claims that finished work succeeded', () => {
    const claim = /deu certo|sucesso|success|worked|passou|éxito|salió bien/i;
    for (const language of languages)
      for (const topic of NEX_TOPICS)
        for (const text of NEX_LINES[language][topic]) expect(text).not.toMatch(claim);
  });
});

describe('silence', () => {
  const presence = {
    doNotDisturb: false,
    notificationLevel: 'important',
    quietStart: '22:00',
    quietEnd: '08:00',
  };
  const at = (hour: number, minute = 0) => new Date(2026, 11, 31, hour, minute);

  it.each([
    [21, 59, false],
    [22, 0, true],
    [3, 0, true],
    [7, 59, true],
    [8, 0, false],
  ])('at %i:%i is %s', (hour, minute, silent) => {
    expect(isNexSilent(presence, at(hour, minute))).toBe(silent);
  });

  it('respects the one hour hush, do not disturb and a silence that is turned off', () => {
    const hushUntil = at(15).getTime();
    expect(isNexSilent({ ...presence, hushUntil }, at(14, 59))).toBe(true);
    expect(isNexSilent({ ...presence, hushUntil }, at(15))).toBe(false);
    expect(isNexSilent({ ...presence, doNotDisturb: true }, at(12))).toBe(true);
    expect(isNexSilent({ ...presence, quietStart: '09:00', quietEnd: '09:00' }, at(9))).toBe(false);
  });
});
