import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexus } from '../../nexus/api';
import { getPlatformBridge } from '../../platform';

export type SystemUpdates = Awaited<ReturnType<typeof nexus.getSystemUpdates>> & {
  maestro_version_status?: 'detected' | 'missing';
};
export type MaestroUpdateResult = Awaited<ReturnType<typeof nexus.performSystemUpdate>>;

const OFFICIAL_RELEASES = 'https://github.com/IAPro-Community/nexus/releases/';
const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

/** Versions reported by the server, and the only two update actions it offers. */
export function useSystemUpdates() {
  const { t } = useTranslation();
  const [info, setInfo] = useState<SystemUpdates | null>(null);
  const [checking, setChecking] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [result, setResult] = useState<MaestroUpdateResult | null>(null);
  const [error, setError] = useState('');

  const check = useCallback(async (refresh = false) => {
    setChecking(true);
    setError('');
    try {
      setInfo(await nexus.getSystemUpdates({ refresh }));
    } catch (reason) {
      setInfo(null);
      setError(message(reason));
    } finally {
      setChecking(false);
    }
  }, []);

  useEffect(() => {
    void check();
  }, [check]);

  const openRelease = async () => {
    const url = info?.nexus_installer_url || info?.nexus_release_url;
    if (!url || !`${url}/`.startsWith(OFFICIAL_RELEASES)) {
      setError(t('settings.versions.linkMissing'));
      return;
    }
    try {
      await getPlatformBridge().openExternal(url);
    } catch (reason) {
      setError(message(reason));
    }
  };

  const updateMaestro = async () => {
    setUpdating(true);
    setError('');
    setResult(null);
    try {
      setResult(await nexus.performSystemUpdate());
      window.dispatchEvent(new CustomEvent('nexus:system-updates'));
      void check();
    } catch (reason) {
      setError(message(reason));
    } finally {
      setUpdating(false);
    }
  };

  return { info, checking, updating, result, error, check, openRelease, updateMaestro };
}
