import React, { useState } from 'react';
import { Bell, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton } from '../../design-system';
import { ConnectReturn } from '../../shared/ConnectReturn';
import { usePushNotifications } from '../../shared/usePushNotifications';
import styles from './PushInvite.module.scss';

const DISMISSED_KEY = 'iapro:nexus:push-invite:v1';

function wasDismissed(): boolean {
  try {
    return window.localStorage.getItem(DISMISSED_KEY) === 'true';
  } catch {
    return false;
  }
}

/**
 * Offers notifications where they matter. The permission is asked only after a
 * tap. Phones that came through Connect subscribe there, because that address
 * survives a new tunnel link.
 */
export const PushInvite: React.FC = () => {
  const { t } = useTranslation();
  const push = usePushNotifications();
  const [dismissed, setDismissed] = useState(wasDismissed);
  const throughConnect = push.info?.connect_device === true;
  const alreadyOn = push.subscribed || push.info?.connect_subscribed === true;
  if (dismissed || !push.info || alreadyOn || (!throughConnect && !push.supported)) return null;
  const dismiss = () => {
    setDismissed(true);
    try {
      window.localStorage.setItem(DISMISSED_KEY, 'true');
    } catch {
      // Private mode: hidden while this screen is open.
    }
  };
  return (
    <aside className={styles.invite} aria-label={t('mobile.push.title')}>
      <span className={styles.badge} aria-hidden="true">
        <Bell size={18} strokeWidth={1.8} />
      </span>
      <div>
        <strong>{t('mobile.push.title')}</strong>
        <p>{push.message || t(throughConnect ? 'mobile.push.connectHint' : 'mobile.push.hint')}</p>
        {throughConnect ? (
          <ConnectReturn message={{ type: 'remoteconnect:notifications' }} hash="/#notifications">
            {t('mobile.push.openConnect')}
          </ConnectReturn>
        ) : (
          <Button onClick={() => void push.enable()} disabled={push.busy}>
            {t('mobile.push.enable')}
          </Button>
        )}
      </div>
      <IconButton label={t('mobile.push.dismiss')} onClick={dismiss}>
        <X size={18} strokeWidth={1.75} aria-hidden="true" />
      </IconButton>
    </aside>
  );
};
