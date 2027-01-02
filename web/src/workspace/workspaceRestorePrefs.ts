const AUTO_RESTORE_KEY = 'iapro:nexus:auto-restore:v1';
const AUTO_RESTORE_EVENT = 'nexus:auto-restore-changed';

export function isWorkspaceAutoRestoreEnabled(): boolean {
  if (typeof window === 'undefined') return false;
  try {
    return window.localStorage.getItem(AUTO_RESTORE_KEY) === '1';
  } catch {
    return false;
  }
}

export function setWorkspaceAutoRestoreEnabled(enabled: boolean): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(AUTO_RESTORE_KEY, enabled ? '1' : '0');
  } catch {
    // Storage may be unavailable in restricted contexts.
  }
  window.dispatchEvent(new CustomEvent(AUTO_RESTORE_EVENT, { detail: { enabled } }));
}

export function subscribeWorkspaceAutoRestore(listener: (enabled: boolean) => void): () => void {
  if (typeof window === 'undefined') return () => undefined;
  const onCustom = (event: Event) => {
    const detail = (event as CustomEvent<{ enabled?: boolean }>).detail;
    listener(
      typeof detail?.enabled === 'boolean' ? detail.enabled : isWorkspaceAutoRestoreEnabled(),
    );
  };
  const onStorage = (event: StorageEvent) => {
    if (event.key === AUTO_RESTORE_KEY) {
      listener(isWorkspaceAutoRestoreEnabled());
    }
  };
  window.addEventListener(AUTO_RESTORE_EVENT, onCustom);
  window.addEventListener('storage', onStorage);
  return () => {
    window.removeEventListener(AUTO_RESTORE_EVENT, onCustom);
    window.removeEventListener('storage', onStorage);
  };
}
