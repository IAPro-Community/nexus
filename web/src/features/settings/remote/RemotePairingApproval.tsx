import React, { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Input } from '../../../design-system';
import type { PendingOwnerApproval } from '../../../../vendor/sdk-react/remote-owner-client.mjs';
import styles from './RemoteAccess.module.scss';

interface RemotePairingApprovalProps {
  request: PendingOwnerApproval;
  busy: boolean;
  onApprove: (code: string, label: string) => void;
  onReject: () => void;
}

/**
 * The expected code is not shown here: typing what the phone displays is the
 * comparison, and it cannot be skipped by copying the number next to it.
 */
export const RemotePairingApproval: React.FC<RemotePairingApprovalProps> = ({
  request,
  busy,
  onApprove,
  onReject,
}) => {
  const { t } = useTranslation();
  const id = useId();
  const [code, setCode] = useState('');
  const [name, setName] = useState(() => t('settings.remote.sdk.pair.defaultName'));
  const label = name.trim();
  const complete = code.length === request.verification_code.length;
  const matches = code === request.verification_code;
  const nameFits = label.length > 0 && new TextEncoder().encode(label).length <= 128;

  return (
    <form
      className={styles.approval}
      onSubmit={(event) => {
        event.preventDefault();
        if (matches && nameFits && !busy) onApprove(code, label);
      }}
    >
      <label htmlFor={`${id}-code`}>{t('settings.remote.sdk.pair.codeLabel')}</label>
      <Input
        id={`${id}-code`}
        className={styles.codeInput}
        value={code}
        onChange={(value) => setCode(value.replace(/\D/g, '').slice(0, 6))}
        inputMode="numeric"
        autoComplete="off"
        autoFocus
        disabled={busy}
        aria-invalid={complete && !matches}
      />
      {complete && !matches && (
        <InlineAlert tone="danger">{t('settings.remote.sdk.pair.mismatch')}</InlineAlert>
      )}
      <label htmlFor={`${id}-name`}>{t('settings.remote.sdk.pair.nameLabel')}</label>
      <Input id={`${id}-name`} value={name} onChange={setName} maxLength={128} disabled={busy} />
      <p className={styles.muted}>
        {t(`settings.remote.sdk.scope.${request.requested_scope}.hint`, {
          defaultValue: request.requested_scope,
        })}
      </p>
      <div className={styles.dialogActions}>
        <Button onClick={onReject} disabled={busy}>
          {t('settings.remote.sdk.pair.reject')}
        </Button>
        <Button tone="brand" type="submit" disabled={busy || !matches || !nameFits}>
          {t('settings.remote.sdk.pair.approve')}
        </Button>
      </div>
    </form>
  );
};
