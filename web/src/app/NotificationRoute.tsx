import { useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { landingRoute } from '../shared/landingRoute';

interface LaunchParams {
  targetURL?: string;
}

interface LaunchQueue {
  setConsumer: (consumer: (params: LaunchParams) => void) => void;
}

/** Follows a tapped notification or PWA launch inside the window already open. */
export const NotificationRoute: React.FC = () => {
  const navigate = useNavigate();
  useEffect(() => {
    const worker = typeof navigator === 'undefined' ? undefined : navigator.serviceWorker;
    const openMessage = (event: MessageEvent<{ type?: string; url?: string } | null>) => {
      const route = event.data?.type === 'nexus:open-route' ? landingRoute(event.data.url) : '';
      if (route) navigate(route);
    };
    worker?.addEventListener('message', openMessage);

    const queue =
      typeof window === 'undefined'
        ? undefined
        : (window as Window & { launchQueue?: LaunchQueue }).launchQueue;
    queue?.setConsumer((params) => {
      if (!params?.targetURL) return;
      try {
        const parsed = new URL(params.targetURL, window.location.origin);
        if (parsed.origin !== window.location.origin) return;
        const route = landingRoute(`${parsed.pathname}${parsed.search}${parsed.hash}`);
        if (route) navigate(route);
      } catch {
        // Ignore malformed launch URLs.
      }
    });

    return () => {
      worker?.removeEventListener('message', openMessage);
    };
  }, [navigate]);
  return null;
};
