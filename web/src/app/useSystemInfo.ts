import { useEffect, useState } from 'react';
import { nexus } from '../nexus/api';

export type SystemUpdateInfo = {
  nexus_version: string;
  maestro_version: string;
  maestro_available: boolean;
  update_available: boolean;
  nexus_update_available?: boolean;
};

/**
 * Single subscription for installed version and available updates across the
 * rail, top bar, and status bar. Detection only; installing remains explicit.
 */
export function useSystemInfo(): SystemUpdateInfo | null {
  const [sysInfo, setSysInfo] = useState<SystemUpdateInfo | null>(null);

  useEffect(() => {
    let active = true;
    const load = () => {
      nexus
        .getSystemUpdates()
        .then((info) => {
          if (active) setSysInfo(info);
        })
        .catch(() => undefined);
    };
    load();
    window.addEventListener('nexus:system-updates', load);
    window.addEventListener('focus', load);
    const refreshInterval = window.setInterval(load, 60 * 60 * 1000);
    return () => {
      active = false;
      window.removeEventListener('nexus:system-updates', load);
      window.removeEventListener('focus', load);
      window.clearInterval(refreshInterval);
    };
  }, []);

  return sysInfo;
}
