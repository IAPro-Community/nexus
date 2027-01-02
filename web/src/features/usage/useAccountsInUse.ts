import { useCallback, useEffect, useState } from 'react';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { nexus } from '../../nexus/api';
import { groupAccountsInUse, type AccountInUse } from './accountsInUseModel';

const REFRESH_MS = 10_000;

/** Null while unknown: a failed read must not look like "nobody is using it". */
export function useAccountsInUse(): Record<string, AccountInUse> | null {
  const [inUse, setInUse] = useState<Record<string, AccountInUse> | null>(null);
  const load = useCallback(async () => {
    try {
      setInUse(groupAccountsInUse(await nexus.getAllRuntimes()));
    } catch {
      setInUse(null);
    }
  }, []);
  useEffect(() => {
    void load();
  }, [load]);
  useVisibilityInterval(() => void load(), REFRESH_MS, { refreshOnVisible: true });
  return inUse;
}
