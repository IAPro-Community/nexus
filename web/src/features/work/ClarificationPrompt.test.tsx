// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { ClarificationPrompt, nextOptionFocusIndex } from './ClarificationPrompt';

const item = {
  id: 'u1',
  question: 'Qual login manter?',
  suggested_options: ['OAuth', 'Sessão local'],
  default_choice: 'Sessão local',
};
const mount = (props: Partial<React.ComponentProps<typeof ClarificationPrompt>> = {}) => {
  const host = document.body.appendChild(document.createElement('div'));
  const onAnswer = vi.fn();
  act(() =>
    createRoot(host).render(<ClarificationPrompt item={item} onAnswer={onAnswer} {...props} />),
  );
  const button = (name: string) =>
    [...host.querySelectorAll('button')].find((node) => node.textContent === name)!;
  return { host, onAnswer, button };
};
const press = (node: Element, key: string) =>
  act(() => void node.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true })));

afterEach(() => (document.body.innerHTML = ''));

describe('ClarificationPrompt', () => {
  it('wraps keyboard focus over the options', () => {
    expect(nextOptionFocusIndex(0, 3, 1)).toBe(1);
    expect(nextOptionFocusIndex(2, 3, 1)).toBe(0);
    expect(nextOptionFocusIndex(0, 3, -1)).toBe(2);
  });

  it('answers with the chosen option and moves real focus with the arrows', () => {
    const { host, onAnswer, button } = mount();
    expect(
      [...host.querySelectorAll('[role="listbox"] > *')].map((n) => n.getAttribute('role')),
    ).toEqual(['option', 'option']);
    act(() => button('Sessão local').focus());
    press(button('Sessão local'), 'ArrowDown');
    expect(document.activeElement).toBe(button('OAuth'));
    act(() => button('OAuth').click());
    expect(onAnswer).toHaveBeenCalledWith('OAuth');
  });

  it('never answers when Enter is pressed on another control', () => {
    const onDismiss = vi.fn();
    const { onAnswer, button } = mount({ allowDismiss: true, onDismiss });
    press(button('Dispensar'), 'Enter');
    expect(onAnswer).not.toHaveBeenCalled();
  });

  it('asks for text when there are no options', () => {
    const { host } = mount({
      item: { id: 'u2', question: 'Qual prazo?', suggested_options: null },
    });
    expect(host.querySelector('form input')).not.toBeNull();
    expect(host.querySelector('[role="listbox"]')).toBeNull();
  });
});
