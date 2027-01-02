// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { toast } from 'sonner';
import '../../i18n';
import { api } from '../../api';
import { nexus } from '../../nexus/api';
import { StopAgentButton } from './StopAgentButton';
import { StopAgentRequest } from './StopAgentRequest';

describe('stopping one agent', () => {
  let host: HTMLDivElement;
  let root: Root;
  const onStopped = vi.fn();
  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    onStopped.mockReset();
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
  });
  const show = (agentId?: string) =>
    act(() =>
      root.render(
        <StopAgentButton
          runtimeId="rt-1"
          agentId={agentId}
          name="Emissor"
          projectName="Loja"
          onStopped={onStopped}
        />,
      ),
    );
  const trigger = () => host.querySelector<HTMLButtonElement>('[data-stop-state]')!;
  const confirm = () =>
    [
      ...document.querySelectorAll<HTMLButtonElement>(
        '[role="dialog"] button, [role="alertdialog"] button',
      ),
    ].find((button) => /Parar agente|Tentar de novo/.test(button.textContent ?? ''))!;

  it('asks first, naming the agent and project, and stops only that agent', async () => {
    const stop = vi.spyOn(nexus, 'stopAgent').mockResolvedValue(undefined as never);
    show('agent-1');
    act(() => trigger().click());
    expect(stop).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('Parar Emissor?');
    expect(document.body.textContent).toContain('Projeto Loja');
    await act(async () => confirm().click());
    expect(stop).toHaveBeenCalledExactlyOnceWith('agent-1');
    expect(onStopped).toHaveBeenCalledOnce();
  });

  it('never claims a stop that the server did not confirm', async () => {
    vi.spyOn(api, 'stopRuntime').mockRejectedValue(new Error('timeout'));
    show();
    act(() => trigger().click());
    await act(async () => confirm().click());
    expect(onStopped).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('Parada não confirmada');
    expect(trigger().dataset.stopState).toBe('unconfirmed');
  });

  it('asked from the search, stops only after the same question', async () => {
    const stop = vi.spyOn(nexus, 'stopAgent').mockResolvedValue(undefined as never);
    const onClose = vi.fn();
    const item = {
      title: 'Emissor',
      projectName: 'Loja',
      runtime: { runtime_id: 'rt-1', agent_id: 'agent-1' },
    } as never;
    act(() =>
      root.render(<StopAgentRequest item={item} onStopped={onStopped} onClose={onClose} />),
    );
    expect(document.body.textContent).toContain('Parar Emissor?');
    expect(stop).not.toHaveBeenCalled();
    await act(async () => confirm().click());
    expect(stop).toHaveBeenCalledExactlyOnceWith('agent-1');
    expect(onStopped).toHaveBeenCalledOnce();
    expect(onClose).toHaveBeenCalledOnce();
  });

  it('asked from the search, stays to say that the stop was not confirmed', async () => {
    vi.spyOn(nexus, 'stopAgent').mockRejectedValue(new Error('timeout'));
    const onClose = vi.fn();
    const item = {
      title: 'Emissor',
      projectName: 'Loja',
      runtime: { runtime_id: 'rt-1', agent_id: 'agent-1' },
    } as never;
    act(() =>
      root.render(<StopAgentRequest item={item} onStopped={onStopped} onClose={onClose} />),
    );
    await act(async () => confirm().click());
    expect(onClose).not.toHaveBeenCalled();
    expect(onStopped).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('Parada não confirmada');
  });

  it('says that a stop was not confirmed even after the screen that asked is gone', async () => {
    let fail: (cause: Error) => void = () => undefined;
    vi.spyOn(nexus, 'stopAgent').mockReturnValue(
      new Promise((_, reject) => {
        fail = reject;
      }) as never,
    );
    const notice = vi.spyOn(toast, 'error').mockReturnValue('notice');
    const item = {
      title: 'Emissor',
      projectName: 'Loja',
      runtime: { runtime_id: 'rt-1', agent_id: 'agent-1' },
    } as never;
    act(() =>
      root.render(<StopAgentRequest item={item} onStopped={onStopped} onClose={() => undefined} />),
    );
    act(() => confirm().click());
    act(() => root.render(null));
    await act(async () => fail(new Error('timeout')));
    expect(notice).toHaveBeenCalledOnce();
    expect(onStopped).not.toHaveBeenCalled();
  });
});
