import { useState } from 'react';
import type { RuntimeSession } from '../../types';

export const runtimeAccount = (runtime: RuntimeSession) => ({
  provider: runtime.provider_id || runtime.provider || '',
  profile: runtime.profile_id || runtime.profile || 'default',
});

/** Sends one change and keeps the dialog open, with the reason, when it fails. */
export function useSessionMove(onDone: () => void | Promise<void>) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const run = async (change: () => Promise<unknown>) => {
    setBusy(true);
    setError('');
    try {
      await change();
      await onDone();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setBusy(false);
    }
  };
  return { busy, error, run };
}
