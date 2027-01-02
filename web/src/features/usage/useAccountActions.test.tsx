// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { toast } from 'sonner';
import { afterEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import type { ProviderAccount } from '../../types';
import { useAccountActions } from './useAccountActions';

afterEach(() => vi.restoreAllMocks());

const account = { provider: 'claude', profile: 'a03' } as ProviderAccount;

it('never says the limit was updated when the account reported none', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const success = vi.spyOn(toast, 'success').mockReturnValue('');
  const warning = vi.spyOn(toast, 'warning').mockReturnValue('');
  vi.spyOn(nexus, 'refreshResources').mockResolvedValue({
    accounts: [{ ...account, quota_view: { fetched_at: new Date().toISOString() } }],
  } as never);
  let refresh: () => Promise<void> = async () => {};
  const Probe = () => {
    refresh = useAccountActions(account, {
      canControl: true,
      onRefreshNeeded: async () => {},
    }).refresh;
    return null;
  };
  const root = createRoot(document.createElement('div'));
  act(() => root.render(<Probe />));
  await act(async () => refresh());
  expect(success).not.toHaveBeenCalled();
  expect(warning).toHaveBeenCalledWith('A conta foi consultada, mas não informou o limite.');
  act(() => root.unmount());
});
