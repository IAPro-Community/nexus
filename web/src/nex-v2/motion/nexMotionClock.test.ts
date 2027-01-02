import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { NexMotionClock } from './nexMotionClock';

describe('NexMotionClock single animation clock', () => {
  beforeEach(() => {
    vi.stubGlobal('requestAnimationFrame', () => 42);
    vi.stubGlobal('cancelAnimationFrame', vi.fn());
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('paces idle mode at ~15 FPS and stops RAF when paused', () => {
    let draws = 0;
    const clock = new NexMotionClock(() => {
      draws += 1;
    });

    clock.setMode('idle');
    expect(clock.isRunning()).toBe(true);

    for (let ts = 0; ts <= 200; ts += 16) {
      clock.step(ts);
    }
    expect(draws).toBeGreaterThanOrEqual(3);
    expect(draws).toBeLessThanOrEqual(4);
    expect(clock.getMetrics().targetFps).toBe(15);

    clock.setMode('paused');
    expect(clock.isRunning()).toBe(false);
    const frozenDraws = draws;
    clock.step(300);
    expect(draws).toBe(frozenDraws);
  });

  it('draws less asleep than idle and less idle than playing', () => {
    const drawsIn = (mode: 'asleep' | 'idle' | 'playful') => {
      let draws = 0;
      const clock = new NexMotionClock(() => {
        draws += 1;
      });
      clock.setMode(mode);
      for (let ts = 0; ts <= 2000; ts += 1000 / 60) clock.step(ts);
      return draws;
    };
    const [asleep, idle, playful] = [drawsIn('asleep'), drawsIn('idle'), drawsIn('playful')];
    expect(asleep).toBeLessThanOrEqual(17);
    expect(idle).toBeGreaterThan(asleep);
    expect(idle).toBeLessThanOrEqual(31);
    expect(playful).toBeGreaterThan(idle);
    expect(playful).toBeLessThanOrEqual(61);
  });

  it('keeps its pace when it wakes a moment too early', () => {
    vi.useFakeTimers();
    const frame = vi.fn(() => 7);
    vi.stubGlobal('requestAnimationFrame', frame);
    const clock = new NexMotionClock(() => {});
    clock.setMode('idle');
    clock.step(0);
    vi.advanceTimersByTime(60);
    frame.mockClear();
    clock.step(65);
    expect(frame).toHaveBeenCalledTimes(1);
    clock.destroy();
    vi.useRealTimers();
  });

  it('paces interactive mode up to 60 FPS and tracks frame percentiles', () => {
    let draws = 0;
    const clock = new NexMotionClock(() => {
      draws += 1;
    });

    clock.setMode('interactive');
    for (let ts = 0; ts <= 320; ts += 16) {
      clock.step(ts);
    }
    const metrics = clock.getMetrics();
    expect(draws).toBeGreaterThanOrEqual(16);
    expect(metrics.targetFps).toBe(60);
    expect(metrics.p95FrameMs).toBeLessThanOrEqual(33);
    expect(metrics.longStuttersOver100ms).toBe(0);
    clock.destroy();
  });
});
