import { NEAR_LIMIT_PERCENT } from '../lib/nearLimit';
import type { NexFact, NexFactKind } from './motion/nexFacts';
import type { NexTalkLevel } from './nexV2Types';

/** Subjects of the local catalog in nexLines.ts. Every line lives there. */
export const NEX_TOPICS = [
  'morning',
  'afternoon',
  'evening',
  'workingOne',
  'workingMany',
  'waiting',
  'summary',
  'quota',
  'started',
  'renewed',
  'pause',
  'friday',
  'tip',
  'humor',
] as const;
export type NexTopic = (typeof NEX_TOPICS)[number];

export interface NexUtterance {
  /** `topic.index`, also the translation key. */
  id: string;
  topic: NexTopic;
  values: Readonly<Record<string, string | number>>;
}

/** What Nex knows at the moment it might say something. */
export interface NexMoment {
  now: number;
  hour: number;
  weekday: number;
  level: NexTalkLevel;
  /** Do not disturb, quiet hours or hushed. */
  silent: boolean;
  /** Something is open, the person may be typing, or a warning is showing. */
  busy: boolean;
  working: number;
  waiting: number;
  lowestQuota: number | null;
}

const MINUTE = 60_000;
const SPONTANEOUS_EVERY: Readonly<Record<NexTalkLevel, number>> = {
  quiet: Number.POSITIVE_INFINITY,
  companion: 20 * MINUTE,
  chatty: 4 * MINUTE,
};
const REMARK_EVERY: Readonly<Record<NexTalkLevel, number>> = {
  quiet: Number.POSITIVE_INFINITY,
  companion: 5 * MINUTE,
  chatty: MINUTE,
};
const REMEMBERED = 20;
const PAUSE_AFTER = 90 * MINUTE;
const FACT_TOPICS: Partial<Readonly<Record<NexFactKind, NexTopic>>> = {
  agent_started: 'started',
  quota_renewed: 'renewed',
};

/**
 * Decides when Nex talks and about what. Nothing here calls a model: every line
 * is local text. Facts that need the person are shown by the warning bubble and
 * do not pass through here.
 */
export class NexSpeechDirector {
  private recent: string[] = [];
  private nextSpontaneous: number;
  private nextRemark: number;
  private greeted = false;
  private pausedAt: number;
  private turns = 0;

  constructor(
    private readonly sizes: Readonly<Record<NexTopic, number>>,
    private readonly random: () => number,
    now: number,
  ) {
    this.nextSpontaneous = now;
    this.nextRemark = now;
    this.pausedAt = now;
  }

  /** A comment on something that just happened, or null to keep quiet. */
  remark(fact: NexFact, moment: NexMoment): NexUtterance | null {
    if (fact.kind === 'turn_finished') this.turns += 1;
    const topic = FACT_TOPICS[fact.kind];
    if (!topic || !this.mayTalk(moment) || moment.now < this.nextRemark) return null;
    const line = this.pick([topic], {
      ...this.values(moment),
      agent: fact.provider ?? 'agente',
      percent: fact.percent ?? 0,
    });
    if (line) this.nextRemark = moment.now + REMARK_EVERY[moment.level];
    return line;
  }

  /** Something out of the blue, at most once per interval of the chosen level. */
  smallTalk(moment: NexMoment): NexUtterance | null {
    if (!this.mayTalk(moment) || moment.now < this.nextSpontaneous) return null;
    const line = this.pick(this.subjects(moment), this.values(moment));
    if (!line) return null;
    this.nextSpontaneous = moment.now + SPONTANEOUS_EVERY[moment.level];
    if (line.topic === 'pause') this.pausedAt = moment.now;
    if (['morning', 'afternoon', 'evening'].includes(line.topic)) this.greeted = true;
    return line;
  }

  private mayTalk(moment: NexMoment): boolean {
    return moment.level !== 'quiet' && !moment.silent && !moment.busy;
  }

  private values(moment: NexMoment): Record<string, string | number> {
    return {
      working: moment.working,
      waiting: moment.waiting,
      turns: this.turns,
      quota: moment.lowestQuota ?? 0,
    };
  }

  /** Subjects that are true right now; a repeated entry is more likely. */
  private subjects(moment: NexMoment): NexTopic[] {
    if (!this.greeted) {
      if (moment.hour < 12) return ['morning'];
      return [moment.hour < 18 ? 'afternoon' : 'evening'];
    }
    const subjects: NexTopic[] = ['tip', 'tip', 'humor', 'humor'];
    if (moment.waiting > 0) subjects.push('waiting', 'waiting', 'waiting');
    if (moment.working === 1) subjects.push('workingOne', 'workingOne');
    if (moment.working > 1) subjects.push('workingMany', 'workingMany');
    if (this.turns > 1) subjects.push('summary');
    if (moment.lowestQuota !== null && moment.lowestQuota < NEAR_LIMIT_PERCENT)
      subjects.push('quota');
    if (moment.weekday === 5 && moment.hour >= 15) subjects.push('friday');
    if (moment.now - this.pausedAt >= PAUSE_AFTER) subjects.push('pause', 'pause', 'pause');
    return subjects;
  }

  private pick(
    subjects: readonly NexTopic[],
    values: Record<string, string | number>,
  ): NexUtterance | null {
    const fresh = subjects.flatMap((topic) => {
      const lines = Array.from({ length: this.sizes[topic] }, (_, index) => `${topic}.${index}`);
      const unused = lines.filter((id) => !this.recent.includes(id));
      return unused.length > 0 ? [{ topic, unused }] : [];
    });
    const subject = fresh[Math.floor(this.random() * fresh.length)];
    const id = subject?.unused[Math.floor(this.random() * subject.unused.length)];
    if (!subject || !id) return null;
    this.recent = [...this.recent, id].slice(-REMEMBERED);
    return { id, topic: subject.topic, values };
  }
}

/** Mirrors NexV2PresenceState.Silent in internal/desktop. */
export function isNexSilent(
  presence: {
    doNotDisturb: boolean;
    notificationLevel: string;
    quietStart: string;
    quietEnd: string;
    hushUntil?: number;
  },
  at: Date,
): boolean {
  if (presence.doNotDisturb || presence.notificationLevel === 'quiet') return true;
  if (at.getTime() < (presence.hushUntil ?? 0)) return true;
  const clock = `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`;
  const { quietStart, quietEnd } = presence;
  return quietStart <= quietEnd
    ? clock >= quietStart && clock < quietEnd
    : clock >= quietStart || clock < quietEnd;
}
