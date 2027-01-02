import React, { useEffect, useState } from 'react';
import { USE_NEXUS_ACCOUNT, type UseNexusAccountRequest } from '../../shared/useNexusAccount';
import { UseNexusAccountDialog } from './UseNexusAccountDialog';

/** Opens the change of account wherever the offer was accepted. */
export const TypedAgentAccountHost: React.FC<{ onDone: () => void | Promise<void> }> = ({
  onDone,
}) => {
  const [request, setRequest] = useState<UseNexusAccountRequest | null>(null);
  useEffect(() => {
    const open = (event: Event) =>
      setRequest((event as CustomEvent<UseNexusAccountRequest>).detail ?? null);
    window.addEventListener(USE_NEXUS_ACCOUNT, open);
    return () => window.removeEventListener(USE_NEXUS_ACCOUNT, open);
  }, []);
  return request ? (
    <UseNexusAccountDialog
      key={request.runtimeId}
      runtimeId={request.runtimeId}
      provider={request.provider}
      onClose={() => setRequest(null)}
      onDone={onDone}
    />
  ) : null;
};
