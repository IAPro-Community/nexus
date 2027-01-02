export type NexPacingMode = 'paused' | 'asleep' | 'idle' | 'playful' | 'interactive';

export interface NexClockMetrics {
  mode: NexPacingMode;
  targetFps: number;
  frameCount: number;
  p50FrameMs: number;
  p95FrameMs: number;
  maxFrameMs: number;
  longStuttersOver100ms: number;
}

const FPS: Readonly<Record<NexPacingMode, number>> = {
  paused: 0,
  asleep: 8,
  idle: 15,
  playful: 30,
  interactive: 60,
};
// 60 FPS uses 16 ms so a 16.67 ms screen refresh is never skipped.
const intervalMs = (mode: NexPacingMode) => (mode === 'interactive' ? 16 : 1000 / FPS[mode]);
const MAX_DELTA_SEC = 0.15;
/** Slow paces sleep between frames instead of waking on every screen refresh. */
const NAP_MARGIN_MS = 12;
const SAMPLE_CAPACITY = 120;

/**
 * Single animation clock of Nex.
 * - Pauses completely (0 RAF callbacks) when hidden, offline, or reduced-motion.
 * - Draws 8 FPS asleep, 15 idle and 30 while Nex plays by itself; CPU budgets
 *   must be measured per renderer.
 * - Paces what the person does with Nex up to 60 FPS with rolling frame stats.
 */
export class NexMotionClock {
  private rafId: number | null = null;
  private napId: ReturnType<typeof setTimeout> | null = null;
  private mode: NexPacingMode = 'paused';
  private lastDrawMs: number | null = null;
  private simTimeSec = 0;
  private readonly frameDeltas: number[] = [];
  private totalFrames = 0;
  private stutters = 0;
  private readonly onTick: (simTimeSec: number, dtSec: number) => void;

  constructor(onTick: (simTimeSec: number, dtSec: number) => void) {
    this.onTick = onTick;
  }

  setMode(next: NexPacingMode): void {
    if (this.mode === next) return;
    this.mode = next;
    if (next === 'paused') {
      this.stopRaf();
      this.lastDrawMs = null;
      return;
    }
    // A faster pace must not wait for the nap of the slower one.
    this.stopNap();
    if (this.rafId === null) this.request();
  }

  getMode(): NexPacingMode {
    return this.mode;
  }

  isRunning(): boolean {
    return this.rafId !== null || this.napId !== null;
  }

  /**
   * Advances the clock deterministically for unit tests or RAF callbacks.
   */
  step(timestampMs: number): void {
    this.rafId = null;
    if (this.mode === 'paused') return;

    const wait = intervalMs(this.mode);
    const elapsed = this.lastDrawMs === null ? null : Math.max(0, timestampMs - this.lastDrawMs);
    if (elapsed === null || elapsed >= wait - 0.5) {
      const dtSec = Math.min(MAX_DELTA_SEC, (elapsed ?? 0) / 1000);
      if (elapsed !== null) this.recordFrameInterval(elapsed);
      this.lastDrawMs = timestampMs;
      this.simTimeSec += dtSec;
      this.onTick(this.simTimeSec, dtSec);
      if (!this.isPaused() && this.rafId === null) this.schedule();
      return;
    }
    // Woke a moment too early: another nap would skip a whole frame.
    this.request();
  }

  private schedule(): void {
    const nap = intervalMs(this.mode) - NAP_MARGIN_MS;
    if (nap <= 16) {
      this.request();
      return;
    }
    if (this.napId !== null) return;
    this.napId = setTimeout(() => {
      this.napId = null;
      this.request();
    }, nap);
  }

  private request(): void {
    if (this.rafId !== null || typeof requestAnimationFrame !== 'function') return;
    this.rafId = requestAnimationFrame((ts) => this.step(ts));
  }

  private stopNap(): void {
    if (this.napId !== null) clearTimeout(this.napId);
    this.napId = null;
  }

  private isPaused(): boolean {
    return this.mode === 'paused';
  }

  private recordFrameInterval(ms: number): void {
    this.totalFrames += 1;
    if (ms > Math.max(100, intervalMs(this.mode) * 2)) this.stutters += 1;
    this.frameDeltas.push(ms);
    if (this.frameDeltas.length > SAMPLE_CAPACITY) {
      this.frameDeltas.shift();
    }
  }

  getMetrics(): NexClockMetrics {
    const sorted = [...this.frameDeltas].sort((a, b) => a - b);
    const percentile = (p: number) => {
      if (sorted.length === 0) return 0;
      const idx = Math.min(sorted.length - 1, Math.floor(sorted.length * p));
      return Number(sorted[idx].toFixed(2));
    };
    const targetFps = FPS[this.mode];
    return {
      mode: this.mode,
      targetFps,
      frameCount: this.totalFrames,
      p50FrameMs: percentile(0.5),
      p95FrameMs: percentile(0.95),
      maxFrameMs: sorted.length > 0 ? Number(sorted[sorted.length - 1].toFixed(2)) : 0,
      longStuttersOver100ms: this.stutters,
    };
  }

  destroy(): void {
    this.mode = 'paused';
    this.stopRaf();
  }

  private stopRaf(): void {
    this.stopNap();
    if (this.rafId !== null && typeof cancelAnimationFrame === 'function') {
      cancelAnimationFrame(this.rafId);
    }
    this.rafId = null;
  }
}
