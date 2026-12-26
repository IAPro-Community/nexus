import React, { useEffect, useState } from 'react';
import { CheckCircle2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, InlineAlert, Spinner } from '../../../design-system';
import { RemotePairingApproval } from './RemotePairingApproval';
import { RemotePairingInvite } from './RemotePairingInvite';
import { RemotePairingScope, type RemoteScope } from './RemotePairingScope';
import type { RemoteOwner } from './useRemoteOwner';
import styles from './RemoteAccess.module.scss';

interface RemotePairingDialogProps {
  owner: RemoteOwner;
  origin: string;
  onClose: () => void;
}

/** One question per step: permission, code, comparison, done. */
export const RemotePairingDialog: React.FC<RemotePairingDialogProps> = ({
  owner,
  origin,
  onClose,
}) => {
  const { t } = useTranslation();
  const [scope, setScope] = useState<RemoteScope>('viewer');
  const [invited, setInvited] = useState(false);
  const [approved, setApproved] = useState<{ id: string; label: string } | null>(null);
  const pending = owner.state?.pending[0];
  const enrolled =
    approved !== null && owner.state?.devices.some((device) => device.id === approved.id);

  // Reaching the comparison ends the invitation, so it cannot "expire" later.
  useEffect(() => {
    if (pending) setInvited(false);
  }, [pending]);

  const close = () => {
    // Leaving the window must not leave a usable invitation behind.
    if (owner.offer) void owner.cancel(owner.offer.id);
    onClose();
  };
  const invite = async () => {
    if (await owner.invite(scope)) setInvited(true);
  };

  let title = t('settings.remote.sdk.pair.scopeTitle');
  let step: React.ReactNode;
  if (approved && !pending) {
    title = enrolled
      ? t('settings.remote.sdk.pair.doneTitle')
      : t('settings.remote.sdk.pair.savingTitle');
    step = enrolled ? (
      <div className={styles.done}>
        <CheckCircle2 size={36} aria-hidden="true" />
        <p role="status">{t('settings.remote.sdk.pair.done', { name: approved.label })}</p>
        <Button tone="brand" onClick={onClose}>
          {t('settings.remote.sdk.pair.finish')}
        </Button>
      </div>
    ) : (
      <Spinner label={t('settings.remote.sdk.pair.saving')} />
    );
  } else if (pending) {
    title = t('settings.remote.sdk.pair.compareTitle');
    step = (
      <RemotePairingApproval
        key={pending.id}
        request={pending}
        busy={owner.busy}
        onApprove={async (code, label) => {
          if (await owner.approve(pending, code, label)) {
            setApproved({ id: pending.device_id, label });
          }
        }}
        onReject={async () => {
          if (await owner.reject(pending)) onClose();
        }}
      />
    );
  } else if (owner.offer) {
    title = t('settings.remote.sdk.pair.scanTitle');
    step = <RemotePairingInvite offer={owner.offer} origin={origin} />;
  } else {
    step = (
      <RemotePairingScope
        value={scope}
        onChange={setScope}
        onContinue={() => void invite()}
        busy={owner.busy}
        expired={invited && !owner.busy}
      />
    );
  }

  return (
    <Dialog open title={title} onClose={close} wide={Boolean(owner.offer) && !pending && !approved}>
      <div className={styles.pairing}>
        {owner.failed && (
          <InlineAlert tone="danger">{t('settings.remote.sdk.pair.failed')}</InlineAlert>
        )}
        {step}
      </div>
    </Dialog>
  );
};
