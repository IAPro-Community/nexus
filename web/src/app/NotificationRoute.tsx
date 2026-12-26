import { useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { landingRoute } from '../shared/landingRoute';

/** Follows a tapped notification inside the page that is already open. */
export const NotificationRoute: React.FC = () => {
  const navigate = useNavigate();
  useEffect(() => {
    const worker = typeof navigator === 'undefined' ? undefined : navigator.serviceWorker;
    if (!worker) return;
    const open = (event: MessageEvent<{ type?: string; url?: string } | null>) => {
      const route = event.data?.type === 'nexus:open-route' ? landingRoute(event.data.url) : '';
      if (route) navigate(route);
    };
    worker.addEventListener('message', open);
    return () => worker.removeEventListener('message', open);
  }, [navigate]);
  return null;
};
