// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { useSessionRole } from './useSessionRole';

const request = vi.hoisted(() => vi.fn());
vi.mock('../api', () => ({ request }));

afterEach(() => vi.useRealTimers());

describe('useSessionRole', () => {
  it('asks again after a failed read instead of hiding the controls for good', async () => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    vi.useFakeTimers();
    request.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ role: 'controller' });
    let role: ReturnType<typeof useSessionRole> = null;
    const Probe = () => {
      role = useSessionRole();
      return null;
    };
    const root = createRoot(document.createElement('div'));
    await act(async () => root.render(<Probe />));
    expect(role).toBeNull();

    await act(async () => vi.advanceTimersByTimeAsync(2000));
    expect(role).toBe('controller');
    act(() => root.unmount());
    await act(async () => vi.advanceTimersByTimeAsync(60_000));
    expect(request).toHaveBeenCalledTimes(2);
  });
});
