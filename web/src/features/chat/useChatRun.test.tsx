// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import { useChatRun } from './useChatRun';
import { nexus } from '../../nexus/api';

describe('useChatRun after the computer accepted the message', () => {
  it('does not offer to send it again when only the reload fails', async () => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const done = { id: 'r', session_id: 's', status: 'COMPLETED' };
    const start = vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue(done as never);
    const reload = vi.fn().mockRejectedValue(new Error('network lost'));
    let chat!: ReturnType<typeof useChatRun>;
    const Probe = () => {
      chat = useChatRun({
        projectId: 'p',
        ensureSession: async () => 's',
        reload,
        onChanged: () => undefined,
      });
      return null;
    };
    const root = createRoot(document.createElement('div'));
    await act(async () => root.render(<Probe />));

    await act(async () => {
      await chat.send('deploy it', { provider: 'codex', mode: 'SAFE' } as never);
    });

    expect(start).toHaveBeenCalledTimes(1);
    expect(chat.retryText).toBe('');
    expect(chat.error).toBe('network lost');
    act(() => root.unmount());
  });
});
