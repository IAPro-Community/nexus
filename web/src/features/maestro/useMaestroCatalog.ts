import { useCallback, useEffect, useRef, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { MaestroCatalog, MaestroSkill, MaestroStatus } from '../../types';

const TIMEOUT_MS = 10_000;

const withTimeout = <T>(work: Promise<T>) =>
  new Promise<T>((resolve, reject) => {
    const timer = window.setTimeout(() => reject(new Error('timeout')), TIMEOUT_MS);
    work.then(resolve, reject).finally(() => window.clearTimeout(timer));
  });

type State = { status: MaestroStatus | null; catalog: MaestroCatalog | null };

/** Status and skills are read apart: one failing does not hide the other. */
export function useMaestroCatalog() {
  const [state, setState] = useState<State | null>(null);
  const [loading, setLoading] = useState(true);
  const latest = useRef(0);

  const refresh = useCallback(async () => {
    const turn = ++latest.current;
    setLoading(true);
    const [status, catalog] = await Promise.allSettled([
      withTimeout(nexus.getMaestroStatus()),
      withTimeout(nexus.getMaestroCatalog()),
    ]);
    if (turn !== latest.current) return;
    setState({
      status: status.status === 'fulfilled' ? status.value : null,
      catalog: catalog.status === 'fulfilled' ? catalog.value : null,
    });
    setLoading(false);
  }, []);

  useEffect(() => {
    void refresh();
    // Installing or updating the Maestro changes the version and the skills.
    const changed = () => void refresh();
    window.addEventListener('nexus:system-updates', changed);
    return () => {
      window.removeEventListener('nexus:system-updates', changed);
      latest.current += 1;
    };
  }, [refresh]);

  const status = state?.status ?? null;
  return {
    status,
    skills: asArray<MaestroSkill>(state?.catalog?.operational ?? status?.capabilities?.skills),
    /** Neither answer arrived, so "no skills" would be a guess. */
    failed: Boolean(state && !state.catalog && !status?.capabilities),
    ready: state !== null,
    loading,
    refresh,
  };
}
