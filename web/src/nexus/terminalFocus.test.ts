// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { mayTakeFocus } from './terminalFocus';

afterEach(() => {
  document.body.innerHTML = '';
});

describe('mayTakeFocus', () => {
  it('yields to a field or another terminal, and not to its own controls', () => {
    document.body.innerHTML = `
      <div data-terminal-role="VIEW_ONLY"><button id="own"></button><div id="screen"></div></div>
      <input id="elsewhere" />`;
    const screen = document.getElementById('screen');
    expect(mayTakeFocus(screen)).toBe(true);
    document.getElementById('own')!.focus();
    expect(mayTakeFocus(screen)).toBe(true);
    document.getElementById('elsewhere')!.focus();
    expect(mayTakeFocus(screen)).toBe(false);
  });
});
