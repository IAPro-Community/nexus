import React, { useMemo, useState } from 'react';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { nexus } from '../../nexus/api';
import { RemoteOwnerPanel } from '../../../vendor/sdk-react/remote-owner-panel.js';
import { createRemoteOwnerClient } from '../../../vendor/sdk-react/remote-owner-client.mjs';
import type { OwnerOffer } from '../../../vendor/sdk-react/remote-owner-client.mjs';

type CopyState = 'idle' | 'copied' | 'failed';

/**
 * Pairing panel of the SDK plus the invitation as a link, for devices without
 * a camera. The invitation lives only in memory and leaves the screen together
 * with the QR code: when it is used, canceled, expired or unavailable.
 */
export const RemoteConnectOwnerPanel: React.FC<{ origin: string }> = ({ origin }) => {
  const { t } = useTranslation();
  const [offer, setOffer] = useState<OwnerOffer | null>(null);
  const [copyState, setCopyState] = useState<CopyState>('idle');

  const client = useMemo(() => {
    const base = createRemoteOwnerClient(
      (path, init) => nexus.remoteOwnerRequest(path, init),
      origin,
    );
    return {
      ...base,
      read: async (signal?: AbortSignal) => {
        try {
          const state = await base.read(signal);
          setOffer((current) =>
            current &&
            state.pairable &&
            current.expires_at > Date.now() / 1000 &&
            !state.pending.some((item) => item.id === current.id)
              ? current
              : null,
          );
          return state;
        } catch (error) {
          if (!signal?.aborted) setOffer(null);
          throw error;
        }
      },
      offer: async (scope: string, signal?: AbortSignal) => {
        const created = await base.offer(scope, signal);
        setCopyState('idle');
        setOffer(created);
        return created;
      },
      cancel: async (id: string, signal?: AbortSignal) => {
        await base.cancel(id, signal);
        setOffer(null);
      },
    };
  }, [origin]);

  const copyLink = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url);
      setCopyState('copied');
    } catch {
      setCopyState('failed');
    }
  };

  return (
    <>
      <RemoteOwnerPanel
        client={client}
        scopes={[
          { value: 'viewer', label: t('settings.remote.role.viewer') },
          { value: 'controller', label: t('settings.remote.role.controller') },
        ]}
        labels={{
          title: t('settings.remote.persistent.title'),
          unavailable: t('settings.remote.persistent.unavailable'),
          refresh: t('settings.remote.refresh'),
          pair: t('settings.remote.connect'),
          scope: t('settings.remote.persistent.scope'),
          codeInput: t('settings.remote.persistent.codeInput'),
          deviceLabel: t('settings.remote.persistent.deviceLabel'),
          waiting: t('settings.remote.persistent.waiting'),
          offerExpired: t('settings.remote.persistent.expired'),
          localOnly: t('settings.remote.persistent.localOnly'),
          qrLabel: t('settings.remote.persistent.qrLabel'),
          error: t('settings.remote.persistent.error'),
          pendingDecision: t('settings.remote.persistent.pendingDecision'),
          compare: t('settings.remote.persistent.compare'),
          approve: t('settings.remote.persistent.approve'),
          reject: t('settings.remote.persistent.reject'),
          cancelPair: t('settings.remote.persistent.cancel'),
          active: t('settings.remote.persistent.authorized'),
          unknownDevice: t('settings.remote.persistent.unknownDevice'),
          pairing: t('settings.remote.persistent.pairing'),
          role: t('settings.remote.persistent.requestedAccess'),
          devices: t('settings.remote.persistent.devices'),
          empty: t('settings.remote.persistent.noDevices'),
          revoke: t('settings.remote.persistent.revoke'),
        }}
      />
      {offer && (
        <div>
          <p>{t('settings.remote.sdk.linkHint')}</p>
          <Button tone="ghost" onClick={() => void copyLink(offer.launcher_url)}>
            <Copy size={14} />
            {t('settings.remote.sdk.copyLink')}
          </Button>
        </div>
      )}
      <p role="status">
        {offer && copyState === 'copied' && t('settings.remote.sdk.linkCopied')}
        {offer && copyState === 'failed' && t('settings.remote.sdk.linkCopyFailed')}
      </p>
    </>
  );
};
