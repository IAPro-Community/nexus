// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createTerminalBundle } from './terminalFactory';

afterEach(() => vi.unstubAllGlobals());

// xterm adjusts its scroll area on a timer and then on the next frame, without
// cancelling either when disposed; in a browser that reads a screen that is
// gone ("reading 'dimensions'"). jsdom measures no characters and cannot raise
// it, so this pins the order that avoids it.
describe('a terminal closed right after it opens', () => {
  it('leaves the page at once and is torn down after the next frame', async () => {
    vi.stubGlobal('matchMedia', () => ({
      matches: false,
      addListener: () => undefined,
      removeListener: () => undefined,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    const order: string[] = [];
    vi.stubGlobal('requestAnimationFrame', (frame: FrameRequestCallback) =>
      Number(
        setTimeout(() => {
          order.push('frame');
          frame(0);
        }, 5),
      ),
    );
    const container = document.body.appendChild(document.createElement('div'));
    const bundle = createTerminalBundle({ container, fontSize: 12 } as never);
    const dispose = bundle.term.dispose.bind(bundle.term);
    vi.spyOn(bundle.term, 'dispose').mockImplementation(() => {
      order.push('disposed');
      dispose();
    });

    bundle.dispose();
    // Whatever opens next in the same place must not find the old screen.
    expect(container.children).toHaveLength(0);
    expect(order).not.toContain('disposed');
    await vi.waitFor(() => expect(order).toContain('disposed'));
    expect(order.indexOf('frame')).toBeLessThan(order.indexOf('disposed'));
    container.remove();
  });
});
