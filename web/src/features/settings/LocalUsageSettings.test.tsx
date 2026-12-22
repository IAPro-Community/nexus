// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { LocalUsageStatus } from '../../types';

const mocks = vi.hoisted(() => ({
  getLocalUsage: vi.fn(),
  setLocalUsageEnabled: vi.fn(),
  clearLocalUsage: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus: mocks }));

import { LocalUsageSettings } from './LocalUsageSettings';

const status = (extra: Partial<LocalUsageStatus> = {}): LocalUsageStatus => ({
  enabled: true,
  can_enable: true,
  days: 30,
  messages: 3,
  input_tokens: 10,
  output_tokens: 5,
  cache_read_tokens: 0,
  cache_write_tokens: 0,
  ...extra,
});
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.restoreAllMocks();
  vi.clearAllMocks();
});
const render = async (initial: LocalUsageStatus) => {
  mocks.getLocalUsage.mockResolvedValue(initial);
  await act(async () => root.render(<LocalUsageSettings />));
};
const toggle = () => container.querySelector<HTMLButtonElement>('[role="switch"]')!;

describe('LocalUsageSettings', () => {
  it('can be turned off and shows the server answer', async () => {
    await render(status());
    mocks.setLocalUsageEnabled.mockResolvedValue(status({ enabled: false }));
    await act(async () => toggle().click());
    expect(mocks.setLocalUsageEnabled).toHaveBeenCalledWith(false);
    expect(toggle().getAttribute('aria-checked')).toBe('false');
  });

  it('does not ask a remote browser to turn it on', async () => {
    await render(status({ enabled: false, can_enable: false }));
    await act(async () => toggle().click());
    expect(mocks.setLocalUsageEnabled).not.toHaveBeenCalled();
    expect(container.textContent).toContain('no computador que executa o Nexus');
  });

  it('deletes only after confirmation', async () => {
    await render(status());
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);
    const clear = [...container.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('apagar'),
    )!;
    await act(async () => clear.click());
    expect(mocks.clearLocalUsage).not.toHaveBeenCalled();
    confirm.mockReturnValue(true);
    mocks.clearLocalUsage.mockResolvedValue(status({ enabled: false, messages: 0 }));
    await act(async () => clear.click());
    expect(mocks.clearLocalUsage).toHaveBeenCalledTimes(1);
  });
});
