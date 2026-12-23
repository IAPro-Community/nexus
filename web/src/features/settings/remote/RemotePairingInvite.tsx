import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RemotePairingQRCode } from '../../../../vendor/sdk-react/remote-qr.js';
import type { OwnerOffer } from '../../../../vendor/sdk-react/remote-owner-client.mjs';
import { CopyButton } from './CopyButton';
import { nowSeconds } from './useRemoteOwner';
import styles from './RemoteAccess.module.scss';

export const RemotePairingInvite: React.FC<{ offer: OwnerOffer; origin: string }> = ({
  offer,
  origin,
}) => {
  const { t } = useTranslation();
  const [now, setNow] = useState(nowSeconds);
  useEffect(() => {
    const timer = window.setInterval(() => setNow(nowSeconds()), 1000);
    return () => window.clearInterval(timer);
  }, []);
  const left = Math.max(0, offer.expires_at - now);

  return (
    <div className={styles.invite}>
      <div className={styles.qr}>
        <RemotePairingQRCode
          offerURL={offer.launcher_url}
          expectedOrigin={origin}
          expiresAt={offer.expires_at}
          now={now}
          label={t('settings.remote.sdk.pair.qrLabel')}
          unavailableLabel={t('settings.remote.sdk.pair.expired')}
        />
      </div>
      <div className={styles.inviteSteps}>
        <ol>
          <li>
            {t('settings.remote.sdk.pair.stepOpen')} <code>{origin.replace('https://', '')}</code>
          </li>
          <li>{t('settings.remote.sdk.pair.stepInstall')}</li>
          <li>{t('settings.remote.sdk.pair.stepScan')}</li>
          <li>{t('settings.remote.sdk.pair.stepConfirm')}</li>
        </ol>
        <p className={styles.muted}>
          {t('settings.remote.sdk.pair.expiresIn', {
            time: `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`,
          })}
        </p>
        <div className={styles.noCamera}>
          <p>{t('settings.remote.sdk.linkHint')}</p>
          <CopyButton value={offer.launcher_url} label={t('settings.remote.sdk.copyLink')} />
        </div>
      </div>
    </div>
  );
};
