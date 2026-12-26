import { useEffect } from 'react';
import { nexus } from '../nexus/api';
import { isStandaloneMode } from './standaloneMode';

const REFRESH_MS = 5000;

/**
 * Keeps the number on the installed app's icon equal to how many requests wait
 * for the user. Notices update it while the app is closed (public/sw.js); this
 * corrects it while the app is open, also after an answer on the computer.
 */
export function useAppBadge(): void {
  useEffect(() => {
    if (!isStandaloneMode() || typeof navigator.setAppBadge !== 'function') return;
    let ended = false;
    let busy = false;
    const show = (waiting: number) => void navigator.setAppBadge(waiting).catch(() => undefined);
    const refresh = async () => {
      if (busy) return;
      busy = true;
      try {
        const { waiting } = await nexus.pushWaiting();
        // Without notices nothing would correct the number once the app closes.
        if (!ended) show(Notification.permission === 'granted' ? waiting : 0);
      } catch {
        // Unreachable computer: the last number is still the best answer.
      } finally {
        busy = false;
      }
    };
    void refresh();
    const timer = window.setInterval(() => void refresh(), REFRESH_MS);
    const onVisible = () => void refresh();
    document.addEventListener('visibilitychange', onVisible);
    return () => {
      ended = true;
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', onVisible);
      // The session ended: this device no longer follows these agents.
      show(0);
    };
  }, []);
}
