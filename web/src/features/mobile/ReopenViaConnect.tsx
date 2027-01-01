import React from 'react';
import { useTranslation } from 'react-i18next';
import { isLoopbackHostname } from '../../app/remoteRecovery';
import { ConnectReturn } from '../../shared/ConnectReturn';
import styles from './ReopenViaConnect.module.scss';

/**
 * A remote address can change while the app is open, and then retrying never
 * answers. Connect knows the new one. On the computer itself there is no need.
 */
export const ReopenViaConnect: React.FC = () => {
  const { t } = useTranslation();
  const hostname = window.location.hostname;
  if (!hostname || isLoopbackHostname(hostname)) return null;
  return (
    <ConnectReturn
      message={{ type: 'remoteconnect:reconnect' }}
      className={`nx-button ${styles.link}`}
    >
      {t('auth.reopenViaConnect')}
    </ConnectReturn>
  );
};
