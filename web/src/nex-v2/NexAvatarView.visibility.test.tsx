// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import './i18n';
import { NexAvatarView } from './NexAvatarView';

const rig = vi.hoisted(() => ({
  acts: [] as string[],
  situations: [] as Record<string, unknown>[],
}));
vi.mock('./motion/nexRigCanvas', () => ({
  NexRigCanvas: class {
    now = 0;
    brain = {
      react: (act: string) => rig.acts.push(act),
      look() {},
      leave() {},
      poke() {},
      stroke() {},
      grab() {},
      drop() {},
    };
    constructor(_: HTMLCanvasElement, options: { onReady?: () => void }) {
      this.ready = options.onReady;
    }
    ready?: () => void;
    async load() {
      this.ready?.();
    }
    resize() {}
    sway() {}
    setSituation(situation: object, animated: boolean) {
      rig.situations.push({ ...situation, animated });
    }
    getMetrics() {
      return null;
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
  rig.acts.length = 0;
  rig.situations.length = 0;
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

  it('plays each request once and again only with a new tick', async () => {
    const request = { act: 'proud', tick: 1 } as const;
    await act(async () => root.render(<NexAvatarView request={request} />));
    await act(async () => root.render(<NexAvatarView request={request} mood="working" />));
    expect(rig.acts).toEqual(['proud']);
    await act(async () => root.render(<NexAvatarView request={{ act: 'proud', tick: 2 }} />));
    expect(rig.acts).toEqual(['proud', 'proud']);
  });

  it('stays still when viewport observation is unavailable', async () => {
    vi.stubGlobal('IntersectionObserver', undefined);

    await act(async () => root.render(<NexAvatarView />));

    expect(mount.querySelector('[data-nex-motion]')?.getAttribute('data-nex-motion')).toBe('off');
    expect(rig.situations.every((situation) => !situation.animated)).toBe(true);
  });
});
