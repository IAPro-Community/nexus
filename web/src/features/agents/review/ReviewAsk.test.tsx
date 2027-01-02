// @vitest-environment jsdom
import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../../i18n';
import type { Agent, GitDiffResult } from '../../../types';

const api = vi.hoisted(() => ({ askAgent: vi.fn() }));
vi.mock('../../../nexus/api', () => ({ nexus: api }));
vi.mock('sonner', () => ({ toast: { success: vi.fn() } }));
vi.mock('./useLastAgentInFolder', () => ({ useLastAgentInFolder: () => '' }));
vi.mock('../../voice/VoiceCaptureButton', () => ({ VoiceCaptureButton: () => null }));

import { ReviewAsk, type PickedLine } from './ReviewAsk';

const diff = {
  branch: 'main',
  dir: '/work/shop',
  files: ['a.go', 'b.go', 'docs/Meu Plano.md'].map((path) => ({ path })),
} as GitDiffResult;
const agents = [{ id: 'a1', name: 'Backend' }] as Agent[];
let node: HTMLDivElement;
let root: Root;
const Ask = (props: { selectedFile: string; pickedLine?: PickedLine }) => {
  const [notes, setNotes] = useState<string[]>([]);
  return (
    <ReviewAsk
      diff={diff}
      agents={agents}
      folder="/work/shop"
      notes={notes}
      onNotes={setNotes}
      {...props}
    />
  );
};
const show = (selectedFile: string, pickedLine?: PickedLine) =>
  act(async () => root.render(<Ask selectedFile={selectedFile} pickedLine={pickedLine} />));
const field = () => node.querySelector('textarea')!;
const type = (value: string) =>
  act(async () => {
    const set = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!;
    set.call(field(), value);
    field().dispatchEvent(new Event('input', { bubbles: true }));
  });
const button = (name: string | RegExp) =>
  [...node.querySelectorAll('button')].find((item) => {
    const label = item.getAttribute('aria-label') || item.textContent?.trim() || '';
    return typeof name === 'string' ? label === name : name.test(label);
  })!;
const click = (name: string | RegExp) => act(async () => button(name).click());

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  api.askAgent.mockResolvedValue({});
  node = document.body.appendChild(document.createElement('div'));
  root = createRoot(node);
});
afterEach(() => {
  act(() => root.unmount());
  node.remove();
  vi.unstubAllGlobals();
});

describe('notes on a review', () => {
  it('sends the notes of several files in one message', async () => {
    await show('a.go');
    await type('@a.go:3 valide o limite');
    await click('Juntar nota');
    expect(field().value).toBe('');
    await show('b.go');
    await type('renomeie');
    await click('Juntar nota');
    await click('Enviar 2 notas ao agente');
    expect(api.askAgent).toHaveBeenCalledTimes(1);
    const prompt = api.askAgent.mock.calls[0][1] as string;
    expect(prompt).toContain('1. @a.go:3 valide o limite');
    expect(prompt).toContain('2. @b.go renomeie');
  });

  it('can take a note back before sending', async () => {
    await show('a.go');
    await type('primeira');
    await click('Juntar nota');
    await click('Retirar a nota 1');
    expect(node.textContent).not.toContain('primeira');
  });

  it('does not take a file name alone for a note', async () => {
    await show('a.go');
    expect(button('Juntar nota').disabled).toBe(true);
    await show('b.go');
    expect(field().value).toBe('@b.go ');
  });

  it('starts a note on the line picked in the diff', async () => {
    await show('a.go');
    await show('a.go', { path: 'a.go', line: 12, at: 1 });
    expect(field().value).toBe('@a.go:12 ');
    await type('@a.go:12 confira');
    await show('a.go', { path: 'a.go', line: 30, at: 2 });
    expect(field().value).toBe('@a.go:30 confira');
  });

  it('keeps the notes when the message is refused', async () => {
    api.askAgent.mockRejectedValue(new Error('sem resposta'));
    await show('a.go');
    await type('primeira');
    await click('Juntar nota');
    await click('Enviar 1 nota ao agente');
    expect(node.textContent).toContain('primeira');
    expect(node.textContent).toContain('sem resposta');
  });

  it('keeps the file of a note while another file is looked at', async () => {
    await show('a.go');
    await type('@a.go valide o limite');
    await show('b.go');
    expect(field().value).toBe('@a.go valide o limite');
  });

  it('refers a written text to the file clicked after it', async () => {
    await show('');
    await type('valide o limite');
    await show('b.go');
    expect(field().value).toBe('@b.go valide o limite');
  });

  it('changes only the leading reference when a line is picked', async () => {
    await show('a.go');
    await type('@a.go:10 compare com @a.go:50 e unifique');
    await show('a.go', { path: 'a.go', line: 12, at: 1 });
    expect(field().value).toBe('@a.go:12 compare com @a.go:50 e unifique');
  });

  it('does not take a file name with spaces for a note', async () => {
    await show('docs/Meu Plano.md');
    expect(button('Juntar nota').disabled).toBe(true);
  });
});
