// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import './i18n';
import { NexAvatarView } from './NexAvatarView';

const rigState = vi.hoisted(() => ({
  updates: [] as Array<{ expression: string; animated: boolean }>,
}));

vi.mock('./motion/nexRigCanvas', () => ({
  NexRigCanvas: class {
    private readonly onReady?: () => void;

    constructor(_canvas: HTMLCanvasElement, options: { onReady?: () => void }) {
      this.onReady = options.onReady;
    }

    async load() {
      this.onReady?.();
    }

    resize() {}

    updatePresentation(next: { expression: string; animated: boolean }) {
      rigState.updates.push({ expression: next.expression, animated: next.animated });
    }

    getMetrics() {
      return {
        mode: 'idle' as const,
        targetFps: 20,
        frameCount: 0,
        p50FrameMs: 50,
        p95FrameMs: 50,
        maxFrameMs: 50,
        longStuttersOver100ms: 0,
      };
    }

    destroy() {}
  },
}));

class VisibilityObserverMock {
  private readonly callback: IntersectionObserverCallback;
  private target: Element | null = null;

  constructor(callback: IntersectionObserverCallback) {
    this.callback = callback;
  }

  observe(target: Element) {
    this.target = target;
    observers.push(this);
  }

  disconnect() {}

  setIntersecting(isIntersecting: boolean) {
    if (!this.target) throw new Error('No observed target');
    const rect = this.target.getBoundingClientRect();
    this.callback(
      [
        {
          target: this.target,
          isIntersecting,
          intersectionRatio: isIntersecting ? 1 : 0,
          boundingClientRect: rect,
          intersectionRect: isIntersecting ? rect : new DOMRect(),
          rootBounds: null,
          time: 0,
        },
      ],
      this as unknown as IntersectionObserver,
    );
  }
}

let root: Root;
let mount: HTMLDivElement;
let observers: VisibilityObserverMock[];

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.stubGlobal('IntersectionObserver', VisibilityObserverMock);
  rigState.updates.length = 0;
  observers = [];
  mount = document.body.appendChild(document.createElement('div'));
  root = createRoot(mount);
});

afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('NexAvatarView viewport visibility', () => {
  it('pauses motion while outside the viewport and resumes when visible again', async () => {
    await act(async () => root.render(<NexAvatarView />));
    const observer = observers[0];
    expect(observer).toBeDefined();
    expect(mount.querySelector('[data-nex-motion]')?.getAttribute('data-nex-motion')).toBe('off');

    await act(async () => observer.setIntersecting(true));
    expect(mount.querySelector('[data-nex-motion]')?.getAttribute('data-nex-motion')).toBe('on');

    await act(async () => observer.setIntersecting(false));
    expect(mount.querySelector('[data-nex-motion]')?.getAttribute('data-nex-motion')).toBe('off');

    await act(async () => observer.setIntersecting(true));
    expect(mount.querySelector('[data-nex-motion]')?.getAttribute('data-nex-motion')).toBe('on');
  });

  it('does not replay a resolution signal received while offscreen', async () => {
    await act(async () => root.render(<NexAvatarView resolvedSignal={0} />));
    const observer = observers[0];
    await act(async () => observer.setIntersecting(false));

    await act(async () => root.render(<NexAvatarView resolvedSignal={1} />));
    expect(mount.querySelector('[data-nex-expression]')?.getAttribute('data-nex-expression')).toBe(
      'still',
    );

    await act(async () => observer.setIntersecting(true));
    expect(mount.querySelector('[data-nex-expression]')?.getAttribute('data-nex-expression')).toBe(
      'ambient',
    );
    expect(rigState.updates.some((update) => update.expression === 'resolved')).toBe(false);

    await act(async () => root.render(<NexAvatarView resolvedSignal={2} />));
    expect(mount.querySelector('[data-nex-expression]')?.getAttribute('data-nex-expression')).toBe(
      'resolved',
    );
  });

  it('stays still when viewport observation is unavailable', async () => {
    vi.stubGlobal('IntersectionObserver', undefined);

    await act(async () => root.render(<NexAvatarView />));

    expect(mount.querySelector('[data-nex-motion]')?.getAttribute('data-nex-motion')).toBe('off');
    expect(rigState.updates.every((update) => !update.animated)).toBe(true);
  });
});
