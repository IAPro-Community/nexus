// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';

const options = vi.hoisted(() => [] as Record<string, unknown>[]);
vi.mock('xterm', () => ({
  Terminal: class {
    constructor(value: Record<string, unknown>) {
      options.push(value);
    }
    attachCustomKeyEventHandler = vi.fn();
    registerLinkProvider = () => ({ dispose: vi.fn() });
    loadAddon = vi.fn();
    open = vi.fn();
  },
}));
vi.mock('xterm-addon-fit', () => ({ FitAddon: class {} }));
vi.mock('xterm-addon-search', () => ({ SearchAddon: class {} }));

import { createTerminalBundle } from './terminalFactory';

describe('createTerminalBundle', () => {
  // Marking search matches uses xterm's decorations, which throw without this.
  it('allows the decorations that the search needs', () => {
    createTerminalBundle({
      container: document.createElement('div'),
      fontSize: 13,
      disableStdin: false,
    });
    expect(options[0].allowProposedApi).toBe(true);
  });
});
