import React, { useState } from 'react';
import { Smartphone, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton } from '../../design-system';
import { usePwaInstall } from './usePwaInstall';
import styles from './PushInvite.module.scss';

const DISMISSED_KEY = 'iapro:nexus:pwa-install-invite:v1';

function wasDismissed(): boolean {
  try {
    return window.localStorage.getItem(DISMISSED_KEY) === 'true';
  } catch {
    return false;
  }
}

/** Platform-specific guidance to install Nexus on the phone home screen. */
export const InstallAppInvite: React.FC = () => {
  const { t } = useTranslation();
  const { mode, busy, install } = usePwaInstall();
  const [dismissed, setDismissed] = useState(wasDismissed);

  if (dismissed || mode === 'hidden') return null;

  const dismiss = () => {
    setDismissed(true);
    try {
      window.localStorage.setItem(DISMISSED_KEY, 'true');
    } catch {
      // Private mode: hidden while this screen is open.
    }
  };

  return (
    <aside
      className={styles.invite}
      aria-label={t('mobile.install.title')}
      data-install-mode={mode}
    >
      <span className={styles.badge} aria-hidden="true">
        <Smartphone size={18} strokeWidth={1.8} />
      </span>
      <div>
        <strong>{t('mobile.install.title')}</strong>
        <p>{t(mode === 'prompt' ? 'mobile.install.promptHint' : 'mobile.install.iosHint')}</p>
        {mode === 'prompt' ? (
          <Button onClick={() => void install()} disabled={busy}>
            {t('mobile.install.action')}
          </Button>
        ) : null}
      </div>
      <IconButton label={t('mobile.install.dismiss')} onClick={dismiss}>
        <X size={18} strokeWidth={1.75} aria-hidden="true" />
      </IconButton>
    </aside>
  );
};
