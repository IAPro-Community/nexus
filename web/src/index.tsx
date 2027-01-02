import React from 'react';
import { createRoot } from 'react-dom/client';
import { App } from './App';
import { SharedViewPage } from './features/shared/SharedViewPage';
import './i18n';
import './styles/globals.scss';
import './app/workspace-os.css';
import { initPlatformBridge } from './platform';

const platformBridge = initPlatformBridge();
if (typeof document !== 'undefined') {
  document.documentElement.dataset.nexusPlatform = platformBridge.kind;
}

const container = document.getElementById('root');
if (container) {
  const root = createRoot(container);
  // A share link has no account: it never goes through the application session.
  root.render(window.location.pathname === '/shared' ? <SharedViewPage /> : <App />);
}

if (typeof navigator !== 'undefined' && 'serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js').catch(() => undefined);
  });
}
