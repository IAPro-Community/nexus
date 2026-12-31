import { NEX_ACTIVITIES, NEX_ACTS, type NexActId, type NexActivity, type NexGaze } from './nexActs';
import type { NexFace, NexFaceTone } from './nexFace';

export type NexOperationalMood = 'idle' | 'working' | 'attention' | 'critical' | 'offline';

export interface NexSituation {
  mood: NexOperationalMood;
  /** A reply is being written. */
  thinking: boolean;
  /** The person has the panel or the quick card open. */
  listening: boolean;
  /** Direction of a stroll: -1 left, 1 right, 0 standing. */
  strolling: -1 | 0 | 1;
}

export interface NexIntent {
  activity: NexActivity;
  activitySec: number;
  act: NexActId | null;
  actSec: number;
  face: NexFace;
  tone: NexFaceTone;
  gaze: NexGaze;
}

const AHEAD: NexGaze = { yaw: 0, pitch: 0 };
const SLEEP_AFTER_MS = 8 * 60_000;
const STROKE_MS = 900;
const POKES_TO_DIZZY = 5;
const POKE_WINDOW_MS = 3_000;
const MAX_WAITING = 3;

/** Games for a quiet moment and for while agents work: act, weight, rest in seconds. */
const GAMES: Readonly<
  Record<'idle' | 'working', readonly (readonly [NexActId, number, number])[]>
> = {
  idle: [
    ['glance', 5, 12],
    ['tilt', 3, 25],
    ['twitch', 3, 18],
    ['peek', 2, 45],
    ['wink', 1, 70],
    ['stretch', 1, 100],
    ['juggle', 1, 80],
    ['type', 1, 90],
  ],
  working: [
    ['type', 4, 20],
    ['read', 4, 20],
    ['glance', 2, 30],
    ['twitch', 2, 30],
    ['juggle', 1, 90],
  ],
};
const REACTIONS: ReadonlySet<NexActId> = new Set([
  'start',
  'finish',
  'call',
  'worry',
  'celebrate',
  'proud',
  'speak',
]);

/**
 * Decides what Nex does. It has no timers and no clock of its own: callers pass
 * the time, so every schedule can be tested. State, gesture and face are kept
 * apart; working or needing attention never makes Nex ignore the person. Only
 * offline stops everything, and a critical fact stops the games.
 */
export class NexBrain {
  private situation: NexSituation = {
    mood: 'idle',
    thinking: false,
    listening: false,
    strolling: 0,
  };
  private activity: NexActivity = 'idle';
  private activityAt: number;
  private act: { id: NexActId; at: number } | null = null;
  private readonly waiting: NexActId[] = [];
  private readonly restUntil = new Map<NexActId, number>();
  private lastGame: NexActId | null = null;
  private nextGameAt: number;
  private nextGazeAt = 0;
  private gaze: NexGaze = AHEAD;
  private pointer: NexGaze | null = null;
  private pokes: number[] = [];
  private strokedAt = Number.NEGATIVE_INFINITY;
  private held = false;
  private asleep = false;
  private awakeAt: number;

  constructor(
    private readonly random: () => number,
    now = 0,
  ) {
    this.activityAt = now;
    this.awakeAt = now;
    this.nextGameAt = now + 3_000;
  }

  setSituation(next: NexSituation, now: number): void {
    const changed =
      next.mood !== this.situation.mood ||
      next.thinking !== this.situation.thinking ||
      next.listening !== this.situation.listening ||
      next.strolling !== this.situation.strolling;
    this.situation = next;
    if (!changed) return;
    if (next.mood === 'offline') {
      this.act = null;
      this.waiting.length = 0;
      this.asleep = false;
    } else this.stir(now, false);
  }

  /** Follows the mouse over Nex. */
  look(gaze: NexGaze, now: number): void {
    if (!this.pointer) {
      this.stir(now, true);
      if (!this.act) this.play('greet', now);
    }
    this.pointer = gaze;
    this.awakeAt = now;
  }

  leave(now: number): void {
    this.pointer = null;
    this.nextGazeAt = now + 600;
  }

  poke(now: number): void {
    if (this.stir(now, true)) return;
    this.pokes = [...this.pokes.filter((at) => now - at < POKE_WINDOW_MS), now];
    if (this.pokes.length >= POKES_TO_DIZZY) {
      this.pokes = [];
      this.play('dizzy', now);
    } else if (this.act?.id !== 'dizzy') this.play('poke', now);
  }

  /** The mouse is rubbing the helmet. */
  stroke(now: number): void {
    this.stir(now, true);
    this.strokedAt = now;
    if (this.act && !REACTIONS.has(this.act.id)) this.act = null;
  }

  grab(now: number): void {
    this.stir(now, true);
    this.held = true;
    this.act = null;
  }

  drop(now: number): void {
    if (!this.held) return;
    this.held = false;
    this.play('land', now);
  }

  /** Something really happened; reactions wait for each other. */
  react(id: NexActId, now: number): void {
    if (this.situation.mood === 'offline') return;
    this.asleep = false;
    this.awakeAt = now;
    const busy = this.act && REACTIONS.has(this.act.id);
    if (busy || this.held) {
      if (this.waiting.length < MAX_WAITING && !this.waiting.includes(id)) this.waiting.push(id);
      return;
    }
    this.play(id, now, true);
  }

  step(now: number): NexIntent {
    if (this.act && now - this.act.at >= NEX_ACTS[this.act.id].sec * 1000) this.act = null;
    if (!this.act && !this.held && this.waiting.length > 0) {
      const next = this.waiting.shift();
      if (next) this.play(next, now, true);
    }
    this.sleepWhenAlone(now);
    this.playSometimes(now);
    this.lookAround(now);

    const activity = this.currentActivity(now);
    if (activity !== this.activity) {
      this.activity = activity;
      this.activityAt = now;
    }
    return {
      activity,
      activitySec: (now - this.activityAt) / 1000,
      act: this.act?.id ?? null,
      actSec: this.act ? (now - this.act.at) / 1000 : 0,
      face: this.act ? NEX_ACTS[this.act.id].face : NEX_ACTIVITIES[activity].face,
      tone: this.tone(),
      gaze: this.pointer ?? this.gaze,
    };
  }

  private tone(): NexFaceTone {
    if (this.situation.mood === 'critical') return 'critical';
    return this.situation.mood === 'attention' ? 'attention' : 'calm';
  }

  private currentActivity(now: number): NexActivity {
    const { mood, thinking, listening, strolling } = this.situation;
    if (mood === 'offline') return 'offline';
    if (this.held) return 'held';
    if (now - this.strokedAt < STROKE_MS && mood !== 'critical') return 'petting';
    if (thinking) return 'thinking';
    if (mood === 'critical') return 'critical';
    if (mood === 'attention') return 'attention';
    if (strolling !== 0) return 'strolling';
    if (listening) return 'listening';
    if (mood === 'working') return 'working';
    return this.asleep ? 'asleep' : 'idle';
  }

  private play(id: NexActId, now: number, reaction = false): void {
    const { mood } = this.situation;
    if (mood === 'offline' || (mood === 'critical' && !reaction)) return;
    if (this.act && REACTIONS.has(this.act.id) && !reaction) return;
    this.act = { id, at: now };
    this.nextGameAt = now + NEX_ACTS[id].sec * 1000 + this.gamePause();
  }

  /** Marks presence. Returns true when it had to wake up. */
  private stir(now: number, byPerson: boolean): boolean {
    this.awakeAt = now;
    if (!this.asleep) return false;
    this.asleep = false;
    if (byPerson) this.play('wake', now);
    return byPerson;
  }

  private sleepWhenAlone(now: number): void {
    const { mood, thinking, listening, strolling } = this.situation;
    const alone =
      mood === 'idle' && !thinking && !listening && strolling === 0 && !this.pointer && !this.held;
    if (!alone) {
      this.awakeAt = now;
      if (mood !== 'idle') this.asleep = false;
      return;
    }
    if (this.asleep || now - this.awakeAt < SLEEP_AFTER_MS || this.act) return;
    this.asleep = true;
    this.play('yawn', now);
  }

  private playSometimes(now: number): void {
    const { mood, thinking, listening, strolling } = this.situation;
    const free =
      !this.act &&
      !this.asleep &&
      !this.held &&
      !this.pointer &&
      !thinking &&
      strolling === 0 &&
      now - this.strokedAt > STROKE_MS;
    if (!free || now < this.nextGameAt) return;
    if (mood === 'attention') {
      // A gentle reminder, not a siren.
      this.play('call', now, true);
      this.nextGameAt = now + 25_000;
      return;
    }
    if ((mood !== 'idle' && mood !== 'working') || listening) return;
    const choices = GAMES[mood].filter(
      ([id]) => id !== this.lastGame && now >= (this.restUntil.get(id) ?? 0),
    );
    const total = choices.reduce((sum, [, weight]) => sum + weight, 0);
    let ticket = this.random() * total;
    const picked = choices.find(([, weight]) => (ticket -= weight) < 0) ?? choices[0];
    if (!picked) {
      this.nextGameAt = now + this.gamePause();
      return;
    }
    const [id, , restSec] = picked;
    this.lastGame = id;
    this.restUntil.set(id, now + restSec * 1000);
    this.play(id, now);
  }

  private gamePause(): number {
    const calm = this.situation.mood === 'working' ? 8_000 : 5_000;
    return calm + this.random() * calm;
  }

  private lookAround(now: number): void {
    const { strolling } = this.situation;
    if (strolling !== 0) {
      this.gaze = { yaw: strolling * 0.45, pitch: 0 };
      this.nextGazeAt = now;
      return;
    }
    if (now < this.nextGazeAt) return;
    this.nextGazeAt = now + 1_800 + this.random() * 3_600;
    const away = this.random() > 0.45;
    this.gaze = away
      ? { yaw: (this.random() - 0.5) * 0.9, pitch: (this.random() - 0.5) * 0.3 }
      : AHEAD;
  }
}
