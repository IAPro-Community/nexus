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

const mount = async (options: Partial<Parameters<typeof useChatRun>[0]>) => {
  let chat!: ReturnType<typeof useChatRun>;
  const Probe = () => {
    chat = useChatRun({
      projectId: 'p',
      ensureSession: async () => 's',
      reload: async () => undefined,
      onChanged: () => undefined,
      ...options,
    });
    return null;
  };
  const root = createRoot(document.createElement('div'));
  await act(async () => root.render(<Probe />));
  return { chat: () => chat, unmount: () => act(() => root.unmount()) };
};
const options = { provider: 'codex', mode: 'SAFE' } as never;

describe('useChatRun with a connection that comes and goes', () => {
  it('shows an accepted message once when only the first reload fails', async () => {
    const done = { id: 'r', session_id: 's', status: 'COMPLETED' };
    vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue(done as never);
    const reload = vi.fn().mockRejectedValueOnce(new Error('lost')).mockResolvedValue(undefined);
    const view = await mount({ reload });
    await act(async () => view.chat().send('deploy it', options));
    expect(view.chat().pending).toBe('');
    view.unmount();
  });

  it('hands back a message that was not delivered, even after leaving', async () => {
    let fail!: (reason: Error) => void;
    vi.spyOn(nexus, 'startWorkspaceChatRun').mockReturnValue(
      new Promise((_, reject) => (fail = reject)),
    );
    const onDelivery = vi.fn();
    const view = await mount({ onDelivery });
    let sending!: Promise<void>;
    await act(async () => {
      sending = view.chat().send('deploy it', options);
    });
    view.unmount();
    await act(async () => {
      fail(new Error('offline'));
      await sending;
    });
    expect(onDelivery).toHaveBeenLastCalledWith('deploy it', false);
  });
});
