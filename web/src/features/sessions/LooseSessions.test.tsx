// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { RuntimeSession } from '../../types';
import { LooseSessions } from './LooseSessions';

const typed = (over: Partial<RuntimeSession> = {}) =>
  ({
    runtime_id: 'r',
    title: 'Terminal 2',
    provider_id: 'shell',
    profile_id: 'local',
    workspace: '/home/x/loja',
    state: 'RUNNING',
    foreground_agent: { provider_id: 'claude', started_at: 'x', login: 'computer' },
    ...over,
  }) as RuntimeSession;

let host: HTMLDivElement;
let root: Root;
const show = async (runtime: RuntimeSession, accounts: string[] = []) => {
  await act(async () =>
    root.render(
      <LooseSessions
        runtimes={[runtime]}
        accountProviders={new Set(accounts)}
        onTerminal={vi.fn()}
        onMove={vi.fn()}
      />,
    ),
  );
  return host.querySelector('li')!;
};

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

describe('an agent typed into a terminal', () => {
  it('is named with the login it uses and claims no state it did not report', async () => {
    const row = await show(typed());
    expect(row.textContent).toContain('Claude · login deste computador · loja');
    expect(row.textContent).not.toMatch(/shell|local/);
    // Moving and stopping act on a whole session, which here is the terminal.
    expect(row.querySelectorAll('button')).toHaveLength(1);
  });

  it('offers a Nexus account only when there is one for that service', async () => {
    const asked = vi.fn();
    window.addEventListener('nexus:use-nexus-account', asked);
    const row = await show(typed(), ['claude']);
    const use = [...row.querySelectorAll('button')].find(
      (b) => b.textContent === 'Usar conta do Nexus',
    );
    await act(async () => use!.click());
    expect(asked.mock.calls[0]![0].detail).toEqual({ runtimeId: 'r', provider: 'claude' });
    window.removeEventListener('nexus:use-nexus-account', asked);
  });

  it('shows that it waits for a person', async () => {
    const row = await show(
      typed({
        state: 'WAITING',
        attention_kind: 'needs_user',
        attention_reason: 'APPROVAL',
        prompt_kind: 'native_status',
        attention_context: 'Posso apagar?',
        attention_source: 'SIGNALLED',
        needs_you: true,
      }),
    );
    expect(row.textContent).toContain(i18n.t('agents.needsYou'));
  });

  it('keeps every action of a session opened with nx', async () => {
    const row = await show(
      typed({ foreground_agent: undefined, provider_id: 'claude', profile_id: 'ia7' }),
    );
    expect(row.textContent).toContain('claude · ia7 · loja');
    expect(row.querySelectorAll('button')).toHaveLength(2);
  });
});
