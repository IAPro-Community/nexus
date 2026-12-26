import { useCallback, useEffect, useState } from 'react';

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>;
}

export type PwaInstallMode = 'hidden' | 'prompt' | 'ios';

function isStandaloneMode(): boolean {
  if (typeof window === 'undefined') return false;
  if (window.matchMedia?.('(display-mode: standalone)')?.matches) return true;
  return (window.navigator as { standalone?: boolean }).standalone === true;
}

function isIosSafari(): boolean {
  if (typeof window === 'undefined') return false;
  const ua = window.navigator.userAgent || '';
  const isIosDevice =
    /iPad|iPhone|iPod/.test(ua) ||
    (window.navigator.platform === 'MacIntel' && window.navigator.maxTouchPoints > 1);
  if (!isIosDevice) return false;
  return /Safari/i.test(ua) && !/CriOS|FxiOS|EdgiOS|OPiOS/i.test(ua);
}

// Module-level capture so remounting InstallAppInvite (e.g. when waiting count
// flips 0 <-> >0 or switching tabs) never drops beforeinstallprompt.
let initialized = false;
let standaloneState = false;
let deferredPrompt: BeforeInstallPromptEvent | null = null;
const listeners = new Set<() => void>();
let cleanupListeners: (() => void) | null = null;

function notify() {
  for (const listener of listeners) listener();
}

function ensureStoreInitialized() {
  if (initialized || typeof window === 'undefined') return;
  initialized = true;
  standaloneState = isStandaloneMode();
  const media = window.matchMedia?.('(display-mode: standalone)');
  const onDisplayChange = () => {
    standaloneState = isStandaloneMode();
    notify();
  };
  const onBeforeInstall = (event: Event) => {
    event.preventDefault();
    deferredPrompt = event as BeforeInstallPromptEvent;
    notify();
  };
  const onInstalled = () => {
    standaloneState = true;
    deferredPrompt = null;
    notify();
  };
  window.addEventListener('beforeinstallprompt', onBeforeInstall);
  window.addEventListener('appinstalled', onInstalled);
  media?.addEventListener?.('change', onDisplayChange);
  cleanupListeners = () => {
    window.removeEventListener('beforeinstallprompt', onBeforeInstall);
    window.removeEventListener('appinstalled', onInstalled);
    media?.removeEventListener?.('change', onDisplayChange);
  };
}

/** Reset the module-level capture store in unit tests. */
export function resetPwaInstallStoreForTest(): void {
  cleanupListeners?.();
  cleanupListeners = null;
  initialized = false;
  standaloneState = false;
  deferredPrompt = null;
  listeners.clear();
}

/** Tracks browser installability so phones see guidance only outside standalone mode. */
export function usePwaInstall() {
  ensureStoreInitialized();
  const [, setVersion] = useState(0);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    ensureStoreInitialized();
    const bump = () => setVersion((v) => v + 1);
    listeners.add(bump);
    return () => {
      listeners.delete(bump);
    };
  }, []);

  const install = useCallback(async (): Promise<boolean> => {
    if (!deferredPrompt || busy) return false;
    const promptEvent = deferredPrompt;
    setBusy(true);
    try {
      await promptEvent.prompt();
      const { outcome } = await promptEvent.userChoice;
      if (deferredPrompt === promptEvent) deferredPrompt = null;
      if (outcome === 'accepted') {
        standaloneState = true;
        notify();
        return true;
      }
      notify();
      return false;
    } catch {
      if (deferredPrompt === promptEvent) deferredPrompt = null;
      notify();
      return false;
    } finally {
      setBusy(false);
    }
  }, [busy]);

  let mode: PwaInstallMode = 'hidden';
  if (!standaloneState) {
    if (deferredPrompt) mode = 'prompt';
    else if (isIosSafari()) mode = 'ios';
  }

  return { mode, busy, install };
}

ensureStoreInitialized();
