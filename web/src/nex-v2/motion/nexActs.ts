import type { NexFace } from './nexFace';
import type { NexPoseTarget } from './nexPose';

export type NexParticle = 'heart' | 'spark' | 'sleep' | 'bang' | 'question' | 'code';

/** What Nex keeps doing until something changes. */
export type NexActivity =
  | 'idle'
  | 'working'
  | 'thinking'
  | 'listening'
  | 'attention'
  | 'critical'
  | 'offline'
  | 'petting'
  | 'held'
  | 'strolling'
  | 'asleep';

/** A short gesture that plays once over the activity. */
export type NexActId =
  | 'greet'
  | 'glance'
  | 'tilt'
  | 'stretch'
  | 'twitch'
  | 'juggle'
  | 'peek'
  | 'wink'
  | 'type'
  | 'read'
  | 'poke'
  | 'dizzy'
  | 'land'
  | 'yawn'
  | 'wake'
  | 'start'
  | 'finish'
  | 'call'
  | 'worry'
  | 'celebrate'
  | 'proud'
  | 'speak';

export interface NexAct {
  sec: number;
  face: NexFace;
  particle?: NexParticle;
  /** `p` runs from 0 to 1 and `s` is the time in seconds. */
  pose: (p: number, s: number) => NexPoseTarget;
}

const TAU = Math.PI * 2;
const bump = (p: number) => Math.sin(Math.PI * Math.max(0, Math.min(1, p)));
/** Rises, holds and returns. */
const hold = (p: number, edge = 0.2) => {
  const k = Math.min(1, Math.min(p, 1 - p) / edge);
  return k * k * (3 - 2 * k);
};
const hops = (p: number, count: number) => Math.abs(Math.sin(Math.PI * count * p));
const eased = (p: number) => p * p * (3 - 2 * p);

export const NEX_ACTS: Readonly<Record<NexActId, NexAct>> = {
  greet: {
    sec: 1.5,
    face: 'happy',
    pose: (p, s) => ({
      y: -14 * hops(p, 2) * (1 - p),
      tilt: 0.13 * hold(p),
      finL: 0.3 * hold(p) + 0.12 * Math.sin(s * 15) * hold(p),
      finR: 0.3 * hold(p) - 0.12 * Math.sin(s * 15) * hold(p),
      spread: 8 * hold(p),
    }),
  },
  glance: {
    sec: 2.4,
    face: 'open',
    pose: (p) => ({ yaw: (p < 0.5 ? -0.5 : 0.5) * hold((p * 2) % 1, 0.25), pitch: -0.05 }),
  },
  tilt: { sec: 1.9, face: 'curious', pose: (p) => ({ tilt: 0.2 * hold(p), finR: 0.25 * hold(p) }) },
  stretch: {
    sec: 2.4,
    face: 'sleepy',
    pose: (p) => ({
      pitch: -0.14 * hold(p),
      neck: -9 * hold(p),
      squash: 0.07 * hold(p),
      finL: 0.45 * hold(p),
      finR: 0.45 * hold(p),
      spread: 20 * hold(p),
      lift: -16 * hold(p),
    }),
  },
  twitch: {
    sec: 0.9,
    face: 'open',
    pose: (p, s) => ({ finL: 0.3 * Math.sin(s * 34) * (1 - p), yaw: -0.15 * hold(p) }),
  },
  juggle: {
    sec: 3.4,
    face: 'happy',
    pose: (p) => ({
      orbit: TAU * 2 * eased(p),
      spread: 10 * hold(p),
      lift: -10 * hold(p),
      pitch: -0.1 * hold(p),
      yaw: 0.35 * Math.sin(TAU * 2 * p) * hold(p),
    }),
  },
  peek: {
    sec: 2.2,
    face: 'curious',
    pose: (p) => ({
      x: -14 * hold(p),
      roll: -0.1 * hold(p),
      yaw: -0.45 * hold(p),
      pitch: 0.1 * hold(p),
      finL: 0.2 * hold(p),
    }),
  },
  wink: { sec: 1.1, face: 'wink', pose: (p) => ({ tilt: -0.12 * hold(p), neck: 3 * bump(p) }) },
  type: {
    sec: 3.2,
    face: 'code',
    particle: 'code',
    pose: (p, s) => ({
      pitch: 0.1 * hold(p),
      neck: 1.6 * Math.sin(s * 19) * hold(p),
      lift: 4 * Math.sin(s * 22) * hold(p),
    }),
  },
  read: {
    sec: 3.6,
    face: 'reading',
    pose: (p, s) => ({ pitch: 0.16 * hold(p), yaw: 0.3 * Math.sin(s * 3.5) * hold(p) }),
  },
  poke: {
    sec: 0.95,
    face: 'surprised',
    pose: (p, s) => ({
      squash: -0.13 * bump(p * 2.4) + 0.06 * Math.sin(s * 26) * (1 - p),
      y: -10 * bump(p * 1.4),
      finL: 0.4 * (1 - p),
      finR: 0.4 * (1 - p),
      spread: 14 * bump(p),
    }),
  },
  dizzy: {
    sec: 3.2,
    face: 'dizzy',
    pose: (p, s) => ({
      tilt: 0.2 * Math.sin(s * 5) * (1 - p),
      yaw: 0.35 * Math.cos(s * 5) * (1 - p),
      roll: 0.08 * Math.sin(s * 4) * (1 - p),
      orbit: TAU * eased(p),
    }),
  },
  land: {
    sec: 0.9,
    face: 'happy',
    pose: (p, s) => ({
      squash: -0.14 * bump(p * 2) + 0.05 * Math.sin(s * 22) * (1 - p),
      y: 8 * bump(p * 2),
      spread: 12 * bump(p),
    }),
  },
  yawn: {
    sec: 2.8,
    face: 'sleepy',
    pose: (p) => ({
      pitch: -0.14 * bump(p) + 0.1 * p,
      neck: -6 * bump(p),
      finL: -0.25 * p,
      finR: -0.25 * p,
    }),
  },
  wake: {
    sec: 1.3,
    face: 'surprised',
    pose: (p, s) => ({
      y: -12 * bump(p * 1.6),
      yaw: 0.35 * Math.sin(s * 14) * (1 - p),
      finL: 0.3 * hold(p),
      finR: 0.3 * hold(p),
    }),
  },
  start: {
    sec: 1.5,
    face: 'focus',
    pose: (p) => ({ pitch: 0.2 * hops(p, 2) * hold(p), lift: -8 * hold(p), glow: 0.4 * hold(p) }),
  },
  // Turn over: a wave to be noticed, never a claim that the work is right.
  finish: {
    sec: 2,
    face: 'open',
    pose: (p, s) => ({
      y: -12 * hops(p, 3) * (1 - p),
      tilt: 0.12 * Math.sin(s * 7) * hold(p),
      finR: 0.4 * hold(p) + 0.2 * Math.sin(s * 16) * hold(p),
      spread: 8 * hold(p),
    }),
  },
  call: {
    sec: 2.2,
    face: 'question',
    particle: 'question',
    pose: (p, s) => ({
      y: -14 * hops(p, 3),
      tilt: 0.14 * Math.sin(s * 6) * hold(p),
      finL: 0.3 * hold(p),
      finR: 0.3 * hold(p),
    }),
  },
  worry: {
    sec: 2.6,
    face: 'worried',
    particle: 'bang',
    pose: (p, s) => ({
      yaw: 0.22 * Math.sin(s * 8) * (1 - p),
      pitch: 0.12 * hold(p),
      neck: 4 * hold(p),
      finL: -0.35 * hold(p),
      finR: -0.35 * hold(p),
      spread: -8 * hold(p),
    }),
  },
  celebrate: {
    sec: 2.8,
    face: 'proud',
    particle: 'spark',
    pose: (p, s) => ({
      y: -16 * hops(p, 4) * (1 - p * 0.5),
      orbit: TAU * 2 * eased(p),
      spread: 16 * hold(p),
      tilt: 0.12 * Math.sin(s * 9) * hold(p),
      finL: 0.4 * hold(p),
      finR: 0.4 * hold(p),
      glow: 0.4 * hold(p),
    }),
  },
  proud: {
    sec: 1.6,
    face: 'happy',
    pose: (p) => ({
      pitch: -0.16 * hold(p),
      neck: -5 * hold(p),
      squash: 0.04 * hold(p),
      finL: 0.2 * hold(p),
      finR: 0.2 * hold(p),
    }),
  },
  speak: {
    sec: 1.8,
    face: 'happy',
    pose: (p, s) => ({
      neck: 2.4 * Math.sin(s * 13) * hold(p),
      tilt: 0.08 * Math.sin(s * 4) * hold(p),
      pitch: -0.06 * hold(p),
    }),
  },
};

export interface NexGaze {
  yaw: number;
  pitch: number;
}

/** Face and pose of an activity; the gaze is where Nex happens to look. */
export const NEX_ACTIVITIES: Readonly<
  Record<NexActivity, { face: NexFace; pose: (s: number, gaze: NexGaze) => NexPoseTarget }>
> = {
  idle: {
    face: 'open',
    pose: (s, gaze) => ({
      y: 4 * Math.sin(s * 1.5),
      roll: 0.018 * Math.sin(s * 0.7),
      yaw: gaze.yaw,
      pitch: gaze.pitch,
      finL: 0.05 * Math.sin(s * 1.5 + 1),
      finR: 0.05 * Math.sin(s * 1.5 + 1),
      lift: 3 * Math.sin(s * 1.5 - 0.8),
      glow: 0.2 * Math.sin(s * 1.6),
    }),
  },
  working: {
    face: 'focus',
    pose: (s, gaze) => ({
      y: 3 * Math.sin(s * 2),
      yaw: gaze.yaw * 0.7 + 0.12 * Math.sin(s * 1.1),
      pitch: 0.08 + gaze.pitch * 0.6,
      lift: -4 + 3 * Math.sin(s * 2 - 0.8),
      orbit: s * 0.55,
      glow: 0.25 + 0.15 * Math.sin(s * 3),
    }),
  },
  thinking: {
    face: 'reading',
    pose: (s) => ({
      y: 3 * Math.sin(s * 2),
      yaw: 0.28 * Math.sin(s * 0.9),
      pitch: -0.18,
      tilt: 0.09 * Math.sin(s * 0.9 + 0.6),
      orbit: s * 1.5,
      lift: -6,
      glow: 0.35 + 0.2 * Math.sin(s * 5),
    }),
  },
  listening: {
    face: 'open',
    pose: (s, gaze) => ({
      y: 2.5 * Math.sin(s * 1.5),
      yaw: gaze.yaw * 0.5,
      tilt: 0.07,
      finL: 0.12,
      finR: 0.12,
    }),
  },
  attention: {
    face: 'question',
    pose: (s, gaze) => ({
      y: 4 * Math.sin(s * 2.4),
      yaw: gaze.yaw * 0.6,
      tilt: 0.07 * Math.sin(s * 1.2),
      finL: 0.14,
      finR: 0.14,
      glow: 0.3 + 0.25 * Math.sin(s * 4),
    }),
  },
  critical: {
    face: 'worried',
    pose: (s, gaze) => ({
      x: 0.8 * Math.sin(s * 31),
      y: 2 * Math.sin(s * 2),
      yaw: gaze.yaw * 0.5,
      pitch: 0.08,
      finL: -0.22,
      finR: -0.22,
      spread: -5,
      glow: 0.3 * Math.sin(s * 6),
    }),
  },
  offline: {
    face: 'asleep',
    pose: () => ({ y: 8, pitch: 0.26, finL: -0.35, finR: -0.35, lift: 10, glow: -0.6 }),
  },
  petting: {
    face: 'love',
    pose: (s, gaze) => ({
      y: 2 * Math.sin(s * 3),
      yaw: gaze.yaw * 0.4,
      pitch: -0.1,
      tilt: gaze.yaw * 0.3 + 0.04 * Math.sin(s * 5),
      finL: -0.28 + 0.05 * Math.sin(s * 9),
      finR: -0.28 - 0.05 * Math.sin(s * 9),
      squash: -0.02,
      glow: 0.3,
    }),
  },
  held: {
    face: 'surprised',
    pose: (s) => ({
      squash: 0.05,
      finL: 0.35 + 0.05 * Math.sin(s * 11),
      finR: 0.35 - 0.05 * Math.sin(s * 11),
      lift: 9 + 3 * Math.sin(s * 9),
      pitch: 0.1,
    }),
  },
  strolling: {
    face: 'happy',
    pose: (s, gaze) => ({
      y: -7 * Math.abs(Math.sin(s * 6)),
      roll: 0.06 * Math.sin(s * 6),
      yaw: gaze.yaw,
      finL: 0.12 * Math.sin(s * 12),
      finR: -0.12 * Math.sin(s * 12),
      lift: 4 * Math.sin(s * 12),
    }),
  },
  asleep: {
    face: 'asleep',
    pose: (s) => ({
      y: 9 + 3 * Math.sin(s * 0.9),
      pitch: 0.26,
      tilt: 0.12,
      squash: 0.012 * Math.sin(s * 0.9),
      finL: -0.4,
      finR: -0.4,
      spread: -10,
      lift: 12,
      glow: -0.35 + 0.15 * Math.sin(s * 0.9),
    }),
  },
};
