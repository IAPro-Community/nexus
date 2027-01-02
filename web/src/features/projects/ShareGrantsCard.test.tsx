// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { nexus } from '../../nexus/api';
import { ShareGrantsCard } from './ShareGrantsCard';

const session = vi.hoisted(() => ({ role: 'controller' as string }));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => session.role }));
vi.mock('../../nexus/api', () => ({
  nexus: { listProjectShares: vi.fn(), listAgents: vi.fn(), createProjectShare: vi.fn() },
}));

let host: HTMLDivElement;
let root: Root;
const render = () => act(async () => root.render(<ShareGrantsCard projectId="p" />));

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  vi.clearAllMocks();
  vi.mocked(nexus.listProjectShares).mockResolvedValue({ grants: [] });
  vi.mocked(nexus.listAgents).mockResolvedValue([
    { id: 'a1', name: 'Backend', project_id: 'p' },
  ] as Awaited<ReturnType<typeof nexus.listAgents>>);
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
});

describe('ShareGrantsCard', () => {
  it('lists and creates links for a controller', async () => {
    session.role = 'controller';
    await render();
    expect(nexus.listProjectShares).toHaveBeenCalledWith('p');
    expect(host.querySelector('form')).not.toBeNull();
  });

  it('shows and requests nothing on a read-only device', async () => {
    session.role = 'viewer';
    await render();
    expect(nexus.listProjectShares).not.toHaveBeenCalled();
    expect(host.textContent).toBe('');
  });

  it('copies the link that opens the shared view, with the agent of the grant', async () => {
    session.role = 'controller';
    const writeText = vi.fn(async () => undefined);
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    vi.mocked(nexus.listProjectShares).mockResolvedValue({
      grants: [
        { id: 'abc123', project_id: 'p', agent_id: 'a1', role: 'viewer', created_at: '2027-01-01' },
      ],
    });
    await render();
    const copy = [...host.querySelectorAll('button')].find((item) =>
      item.textContent?.includes(i18n.t('projects.shareGrants.copyLink')),
    )!;
    await act(async () => copy.click());
    expect(writeText).toHaveBeenCalledWith(
      `${window.location.origin}/shared#grant=abc123&agent=a1`,
    );
  });

  it('shares only the chosen agent', async () => {
    session.role = 'controller';
    vi.mocked(nexus.createProjectShare).mockResolvedValue(
      {} as Awaited<ReturnType<typeof nexus.createProjectShare>>,
    );
    await render();
    const select = host.querySelector('select')!;
    await act(async () => {
      select.value = 'a1';
      select.dispatchEvent(new Event('change', { bubbles: true }));
    });
    await act(async () => host.querySelector('form')!.requestSubmit());
    expect(nexus.createProjectShare).toHaveBeenCalledWith('p', { agent_id: 'a1' });
  });
});
