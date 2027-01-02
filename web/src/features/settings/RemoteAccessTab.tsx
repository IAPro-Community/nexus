import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Card, Spinner } from '../../design-system';
import { nexus } from '../../nexus/api';
import { connectOrigin } from './remoteAccessModel';
import { RemoteConnectAccess } from './remote/RemoteConnectAccess';
import { RemotePushCard } from './remote/RemotePushCard';
import { RemoteTunnelAccess } from './remote/RemoteTunnelAccess';
import { useTunnelConnection } from './remote/useTunnelConnection';
import styles from './remote/RemoteAccess.module.scss';

export const RemoteAccessTab: React.FC = () => {
  const { t } = useTranslation();
  const connection = useTunnelConnection();
  // Unknown until the server answers, so the wrong screen never flashes.
  const [connect, setConnect] = useState<boolean | null>(null);

  useEffect(() => {
    let left = false;
    nexus
      .getSystemInfo()
      .then((info) => {
        if (!left) setConnect(info?.remote_connect_sdk === true);
      })
      .catch(() => {
        if (!left) setConnect(false);
      });
    return () => {
      left = true;
    };
  }, []);

  if (connect === null) {
    return (
      <Card className={`nx-settings-card ${styles.card}`} data-tour="remote-tunnel-card">
        <Spinner label={t('settings.remote.loading')} />
      </Card>
    );
  }
  return (
    <>
      {connect ? (
        <RemoteConnectAccess
          connection={connection}
          origin={connectOrigin(connection.status?.remote_origin)}
        />
      ) : (
        <RemoteTunnelAccess connection={connection} />
      )}
      <RemotePushCard />
    </>
  );
};
