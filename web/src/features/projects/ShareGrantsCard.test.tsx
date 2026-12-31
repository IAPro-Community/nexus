// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import { ShareGrantsCard } from './ShareGrantsCard';

const session = vi.hoisted(() => ({ role: 'controller' as string }));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => session.role }));
vi.mock('../../nexus/api', () => ({ nexus: { listProjectShares: vi.fn() } }));

let host: HTMLDivElement;
let root: Root;
const render = () => act(async () => root.render(<ShareGrantsCard projectId="p" />));

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  vi.clearAllMocks();
  vi.mocked(nexus.listProjectShares).mockResolvedValue({ grants: [] });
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
});
