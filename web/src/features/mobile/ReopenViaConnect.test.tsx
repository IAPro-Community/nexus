// @vitest-environment jsdom
// @vitest-environment-options { "url": "https://old-link.trycloudflare.com/" }
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import { AgentInbox } from './AgentInbox';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key, i18n: { language: 'pt-BR' } }),
}));
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));
vi.mock('./PushInvite', () => ({ PushInvite: () => null }));
vi.mock('./InstallAppInvite', () => ({ InstallAppInvite: () => null }));

const inbox = (state: 'ready' | 'stale') => (
  <AgentInbox
    {...({
      projectId: 'p',
      sections: [],
      finished: [],
      summary: null,
      missions: 0,
      summaryStatus: 'ready',
      reading: { state, at: 0 },
      onRefresh: () => undefined,
      onOpen: () => undefined,
      onNewAgent: () => undefined,
      onSearch: () => undefined,
    } as unknown as React.ComponentProps<typeof AgentInbox>)}
  />
);

describe('a phone whose remote address stopped answering', () => {
  it('can reopen through Connect, and only then', async () => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const host = document.createElement('div');
    const root = createRoot(host);
    await act(async () => root.render(inbox('ready')));
    expect(host.textContent).not.toContain('auth.reopenViaConnect');
    await act(async () => root.render(inbox('stale')));
    expect(host.querySelector('a[href="https://connect.nexus.iapro.club"]')?.textContent).toBe(
      'auth.reopenViaConnect',
    );
    act(() => root.unmount());
  });
});
