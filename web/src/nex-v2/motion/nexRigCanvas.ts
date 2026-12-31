import { NEX_ACTIVITIES, NEX_ACTS, type NexActId, type NexParticle } from './nexActs';
import { NexBrain, type NexIntent, type NexSituation } from './nexBrain';
import { NexMotionClock, type NexClockMetrics, type NexPacingMode } from './nexMotionClock';
import { NexPainter, STAGE_SIZE } from './nexPainter';
import { NexParticles } from './nexParticles';
import { NexSprings, addPose } from './nexPose';
import { createNexRandom } from './nexRandom';
import { NexSprites } from './nexSprites';
import type { NexFace } from './nexFace';

export interface NexRigCanvasOptions {
  onReady?: () => void;
  onError?: (error: Error) => void;
  /** Called when Nex changes what it is doing, not on every frame. */
  onIntent?: (intent: NexIntent) => void;
  onMetrics?: (metrics: NexClockMetrics) => void;
  seed?: number;
}

const MAX_BACKING_PX = 512;
const PRESCALE_HEADROOM = 1.12;
/** Gestures that answer a touch. */
const TOUCH_ACTS: ReadonlySet<NexActId> = new Set(['poke', 'dizzy', 'land', 'greet', 'wake']);
const BLINK_SEC = 0.16;
const STILL_SEC = 0.4;

/** Square backing size for a canvas shown at `cssPx`. */
export const backingSize = (cssPx: number, dpr: number): number =>
  Math.max(32, Math.min(MAX_BACKING_PX, Math.round((cssPx || 160) * Math.max(1, dpr || 1))));

/**
 * Runs Nex on a canvas: the brain decides, the springs move and the painter
 * draws. Nothing runs while hidden, offline or with reduced motion; those show
 * one still pose with the right face.
 */
export class NexRigCanvas {
  readonly brain: NexBrain;
  private readonly ctx: CanvasRenderingContext2D;
  private readonly clock: NexMotionClock;
  private readonly springs = new NexSprings();
  private readonly motes: NexParticles;
  private readonly random: () => number;
  private painter: NexPainter | null = null;
  private sprites: NexSprites | null = null;
  private destroyed = false;
  private animated = false;
  private simSec = 0;
  private face: NexFace = 'open';
  private lids = 1;
  private blinkAt = 2;
  private blinkSec = 0;
  private lastKey = '';

  constructor(
    private readonly canvas: HTMLCanvasElement,
    private readonly options: NexRigCanvasOptions = {},
  ) {
    // Hands frames straight to the screen; without it each one costs a page commit.
    const ctx = canvas.getContext('2d', { alpha: true, desynchronized: true });
    if (!ctx) throw new Error('Canvas 2D context unavailable');
    this.ctx = ctx;
    this.random = createNexRandom(options.seed ?? Date.now());
    this.brain = new NexBrain(this.random);
    this.motes = new NexParticles(this.random);
    this.clock = new NexMotionClock((_, dtSec) => this.tick(dtSec));
  }

  /** Time of the brain, in milliseconds; it stops with the animation. */
  get now(): number {
    return this.simSec * 1000;
  }

  async load(): Promise<void> {
    try {
      const sprites = await NexSprites.load();
      if (this.destroyed) return;
      this.sprites = sprites;
      this.painter = new NexPainter(sprites);
      this.resize();
      this.options.onReady?.();
    } catch (error) {
      if (!this.destroyed)
        this.options.onError?.(error instanceof Error ? error : new Error(String(error)));
    }
  }

  resize(): void {
    if (this.destroyed || !this.sprites) return;
    const box = this.canvas.getBoundingClientRect();
    const size = backingSize(Math.min(box.width, box.height), window.devicePixelRatio);
    if (this.canvas.width !== size || this.canvas.height !== size)
      this.canvas.width = this.canvas.height = size;
    this.sprites.setRatio((size / STAGE_SIZE) * PRESCALE_HEADROOM);
    this.refresh();
  }

  setSituation(situation: NexSituation, animated: boolean): void {
    this.animated = animated && situation.mood !== 'offline';
    this.brain.setSituation(situation, this.now);
    this.refresh();
  }

  /** Being carried: the body swings against the movement. */
  sway(dx: number, dy: number): void {
    if (!this.animated) return;
    this.springs.push('roll', Math.max(-2.5, Math.min(2.5, dx * 0.05)));
    this.springs.push('lift', Math.max(-160, Math.min(160, -dy * 3)));
  }

  getMetrics(): NexClockMetrics {
    return this.clock.getMetrics();
  }

  destroy(): void {
    this.destroyed = true;
    this.clock.destroy();
    this.painter?.release();
    this.painter = null;
    this.sprites = null;
  }

  /** Repaints now when nothing animates and sets the right pace otherwise. */
  private refresh(): void {
    if (!this.painter) return;
    if (this.animated) {
      const intent = this.brain.step(this.now);
      this.clock.setMode(this.pace(intent));
      if (this.clock.getMetrics().frameCount === 0) this.draw(intent, 0);
      return;
    }
    this.clock.setMode('paused');
    this.motes.clear();
    const intent = this.brain.step(this.now);
    const still = { ...intent, act: null, face: NEX_ACTIVITIES[intent.activity].face };
    this.springs.settle(this.target({ ...still, activitySec: STILL_SEC }));
    this.face = still.face;
    this.lids = 1;
    this.publish(still);
    this.paint(still);
  }

  private tick(dtSec: number): void {
    this.simSec += dtSec;
    const intent = this.brain.step(this.now);
    this.draw(intent, dtSec);
    this.clock.setMode(this.pace(intent));
    this.options.onMetrics?.(this.clock.getMetrics());
  }

  private pace(intent: NexIntent): NexPacingMode {
    if (intent.activity === 'asleep' && !intent.act) return 'asleep';
    // Full pace is for what the person does with Nex; it is not worth it all day.
    if (
      ['petting', 'held', 'strolling'].includes(intent.activity) ||
      (intent.act && TOUCH_ACTS.has(intent.act))
    )
      return 'interactive';
    return intent.act || this.motes.alive > 0 || intent.activity === 'thinking'
      ? 'playful'
      : 'idle';
  }

  private draw(intent: NexIntent, dtSec: number): void {
    this.springs.step(this.target(intent), dtSec);
    this.moveLids(intent.face, dtSec);
    this.motes.step(...this.particles(intent), dtSec);
    this.publish(intent);
    this.paint(intent);
  }

  private paint(intent: NexIntent): void {
    this.painter?.paint(
      this.ctx,
      this.canvas.width,
      {
        pose: this.springs.pose,
        face: this.face,
        tone: intent.tone,
        lids: this.lids,
        eyes: { x: intent.gaze.yaw * 3.2, y: intent.gaze.pitch * 4 },
      },
      this.motes,
    );
  }

  private target(intent: NexIntent) {
    const base = NEX_ACTIVITIES[intent.activity].pose(intent.activitySec, intent.gaze);
    if (!intent.act) return addPose(base);
    const act = NEX_ACTS[intent.act];
    const p = Math.min(1, intent.actSec / act.sec);
    return addPose(base, act.pose(p, intent.actSec));
  }

  /** Blinks now and then, and always between two faces. */
  private moveLids(face: NexFace, dtSec: number): void {
    this.blinkAt -= dtSec;
    if (this.blinkSec <= 0 && (face !== this.face || this.blinkAt <= 0)) {
      this.blinkSec = BLINK_SEC;
      this.blinkAt = 2.2 + this.random() * 3.8;
    }
    if (this.blinkSec > 0) {
      this.blinkSec -= dtSec;
      if (this.blinkSec <= BLINK_SEC / 2) this.face = face;
      this.lids = Math.min(1, Math.abs(this.blinkSec / BLINK_SEC - 0.5) * 2);
      if (this.blinkSec <= 0) this.lids = 1;
    }
  }

  private particles(intent: NexIntent): [NexParticle | null, number] {
    if (intent.act) return [NEX_ACTS[intent.act].particle ?? null, 0.4];
    if (intent.activity === 'petting') return ['heart', 0.42];
    if (intent.activity === 'asleep') return ['sleep', 2.4];
    return [null, 1];
  }

  private publish(intent: NexIntent): void {
    const key = `${intent.activity}:${intent.act}:${intent.face}:${intent.tone}`;
    if (key === this.lastKey) return;
    this.lastKey = key;
    this.options.onIntent?.(intent);
  }
}
