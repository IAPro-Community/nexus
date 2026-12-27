// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { api } from '../../api';
import { nexus } from '../../nexus/api';
import { StopAgentButton } from './StopAgentButton';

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
});
