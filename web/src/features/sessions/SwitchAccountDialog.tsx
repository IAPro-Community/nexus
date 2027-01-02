import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { api } from '../../api';
import { Button, Dialog, InlineAlert, Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { ProfileInfo, RuntimeSession } from '../../types';
import { runtimeAccount, useSessionMove } from './sessionMove';
import styles from './SessionMove.module.scss';

export const SwitchAccountDialog: React.FC<{
  runtime: RuntimeSession;
  name: string;
  profiles: ProfileInfo[];
  onClose: () => void;
  onDone: () => void | Promise<void>;
}> = ({ runtime, name, profiles, onClose, onDone }) => {
  const { t } = useTranslation();
  const { provider, profile } = runtimeAccount(runtime);
  const others = asArray<ProfileInfo>(profiles).filter(
    (item) => item.provider === provider && item.name !== profile,
  );
  const [chosen, setChosen] = useState(others[0]?.name ?? '');
  const { busy, error, run } = useSessionMove(onDone);

  return (
    <Dialog open onClose={onClose} title={t('sessions.switchTitle', { name })}>
      <div className={styles.body}>
        <p className={styles.hint}>{t('sessions.switchHint', { provider, profile })}</p>
        {others.length > 0 ? (
          <Select
            label={t('sessions.account')}
            value={chosen}
            onChange={setChosen}
            options={others.map((item) => ({
              value: item.name,
              label: item.account_email ? `${item.name} (${item.account_email})` : item.name,
            }))}
          />
        ) : (
          <InlineAlert tone="warning">{t('sessions.noOtherAccount', { provider })}</InlineAlert>
        )}
        {error ? (
          <div role="alert">
            <InlineAlert tone="danger">{error}</InlineAlert>
          </div>
        ) : null}
        <div className="nx-dialog-actions">
          <Button onClick={onClose}>{t('common.cancel')}</Button>
          <Button
            tone="brand"
            disabled={busy || !chosen}
            onClick={() =>
              void run(() => api.accountHandoff(runtime.runtime_id, `${provider}:${chosen}`))
            }
          >
            {t('sessions.switchAction')}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
