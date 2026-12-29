// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import { NexProactivityControls } from './NexProactivityControls';

it('routes attention to agents only after a click and hides the suggestion in privacy mode', async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const container = document.createElement('div');
  const root = createRoot(container);
  const agents = vi.fn();
  const usage = vi.fn();
  const read = vi.spyOn(nexus, 'getNexProactivity').mockResolvedValue({
    settings: {
      mode: 'contextual',
      quiet_start: '22:00',
      quiet_end: '08:00',
      timezone: 'UTC',
      min_interval_minutes: 15,
    },
    candidates: [
      {
        fingerprint: 'item',
        title: 'raw title',
        description: 'raw detail',
        target: 'agents',
        evidence: 'runtime_attention',
        observed_at: new Date().toISOString(),
      },
    ],
  });
  const panel = (privacyMode: boolean) => (
    <NexProactivityControls
      active
      privacyMode={privacyMode}
      projectId="project-a"
      revision="1"
      onOpenAgents={agents}
      onOpenUsage={usage}
    />
  );
  try {
    await act(async () => root.render(panel(false)));
    expect(read).toHaveBeenCalledWith('project-a');
    expect(container.textContent).not.toContain('raw');
    expect(agents).not.toHaveBeenCalled();
    const button = Array.from(container.querySelectorAll('button')).find((item) =>
      item.textContent?.includes('Um agente está aguardando você'),
    );
    expect(button).toBeDefined();
    await act(async () => button?.click());
    expect(agents).toHaveBeenCalledTimes(1);
    expect(usage).not.toHaveBeenCalled();
    await act(async () => root.render(panel(true)));
    expect(container.textContent).toBe('');
    expect(read).toHaveBeenCalledTimes(1);
  } finally {
    await act(async () => root.unmount());
    read.mockRestore();
    vi.unstubAllGlobals();
  }
});
