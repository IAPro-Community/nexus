import React from 'react';
import { RemoteConnectionCard } from './RemoteConnectionCard';
import { RemoteDevicesCard } from './RemoteDevicesCard';
import { RemoteRecoveryCard } from './RemoteRecoveryCard';
import { useRemoteOwner } from './useRemoteOwner';
import type { TunnelConnection } from './useTunnelConnection';

/** Nexus Connect: the connection and the devices allowed to use it. */
export const RemoteConnectAccess: React.FC<{ connection: TunnelConnection; origin: string }> = ({
  connection,
  origin,
}) => {
  const owner = useRemoteOwner(origin);
  return (
    <>
      <RemoteConnectionCard
        connection={connection}
        origin={origin}
        devices={owner.state?.devices.length ?? 0}
        manageable={!owner.forbidden}
      />
      {!owner.forbidden && (
        <>
          <RemoteDevicesCard owner={owner} origin={origin} connected={connection.active} />
          <RemoteRecoveryCard connection={connection} />
        </>
      )}
    </>
  );
};
