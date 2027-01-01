// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { Agent } from '../../types';
import { IdleAgentsCard } from './IdleAgentsCard';

describe('IdleAgentsCard', () => {
  it('names the role in the language of the person, as the agents list does', async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    await i18n.changeLanguage('pt-BR');
    const host = document.body.appendChild(document.createElement('div'));
    const root = createRoot(host);
    const agents = [{ id: 'a1', name: 'Backend', role: 'developer', status: 'IDLE' }] as Agent[];
    await act(async () =>
      root.render(
        <IdleAgentsCard
          agents={agents}
          busy=""
          onOpen={vi.fn()}
          onStart={vi.fn()}
          onRecover={vi.fn()}
        />,
      ),
    );
    expect(host.textContent).toContain('Desenvolvedor');
    expect(host.textContent).not.toContain('developer');
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });
});
