// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '../../types';

const nexus = vi.hoisted(() => ({ listResources: vi.fn(), recommendResources: vi.fn() }));
vi.mock('../../nexus/api', () => ({ nexus }));
vi.mock('../voice/VoiceCaptureButton', () => ({ VoiceCaptureButton: () => null }));

import { PhoneSessionLauncher } from './PhoneSessionLauncher';

const account = (id: string) => ({
  id,
  provider: 'claude',
  profile: id,
  display_name: `conta-${id}`,
  authenticated: true,
  available: true,
  health: 'healthy',
});
const project = (canonical_path: string) =>
  ({ id: 'p1', name: 'demo', canonical_path, resource_policy: '' }) as Project;

describe('phone session launcher account', () => {
  let root: Root;
  let host: HTMLDivElement;

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    window.localStorage.clear();
    nexus.listResources.mockResolvedValue({ accounts: [account('a'), account('b')] });
    nexus.recommendResources.mockImplementation((_req, _policy, workspace) =>
      Promise.resolve({ recommended: { account: { id: workspace === '/bound' ? 'b' : 'a' } } }),
    );
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.clearAllMocks();
  });

  it('suggests again when the workspace of the project changes', async () => {
    const render = (path: string) =>
      act(async () =>
        root.render(
          <PhoneSessionLauncher
            project={project(path)}
            projects={[project(path)]}
            onClose={() => {}}
            onStarted={async () => {}}
            onMoreOptions={() => {}}
            onChat={() => {}}
          />,
        ),
      );
    await render('/free');
    expect(document.body.textContent).toContain('conta-a');
    await render('/bound');
    expect(nexus.recommendResources).toHaveBeenLastCalledWith(
      expect.anything(),
      expect.anything(),
      '/bound',
    );
    const selected = document.body.querySelectorAll('select, [role="combobox"]');
    expect(selected[selected.length - 1].textContent ?? '').toContain('conta-b');
  });
});
