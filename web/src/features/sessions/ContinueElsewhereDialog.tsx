import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { api } from '../../api';
import { Button, Dialog, InlineAlert, Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { ProfileInfo, ProviderInfo, RuntimeSession } from '../../types';
import { runtimeAccount, useSessionMove } from './sessionMove';
import styles from './SessionMove.module.scss';

export const ContinueElsewhereDialog: React.FC<{
  runtime: RuntimeSession;
  name: string;
  providers: ProviderInfo[];
  profiles: ProfileInfo[];
  onClose: () => void;
  onDone: () => void | Promise<void>;
}> = ({ runtime, name, providers, profiles, onClose, onDone }) => {
  const { t } = useTranslation();
  const current = runtimeAccount(runtime).provider;
  const others = asArray<ProviderInfo>(providers).filter(
    (item) => item.installed && item.id !== current && item.id !== 'shell',
  );
  const accountsOf = (id: string) =>
    asArray<ProfileInfo>(profiles).filter((item) => item.provider === id);
  const [provider, setProvider] = useState(others[0]?.id ?? '');
  const [profile, setProfile] = useState(() => accountsOf(provider)[0]?.name ?? 'default');
  const { busy, error, run } = useSessionMove(onDone);
  const accounts = accountsOf(provider);

  return (
    <Dialog open onClose={onClose} title={t('sessions.continueTitle', { name })}>
      <div className={styles.body}>
        <InlineAlert tone="warning">{t('sessions.continueNotice')}</InlineAlert>
        {others.length > 0 ? (
          <>
            <Select
              label={t('sessions.ai')}
              value={provider}
              onChange={(id) => {
                setProvider(id);
                setProfile(accountsOf(id)[0]?.name ?? 'default');
              }}
              options={others.map((item) => ({
                value: item.id,
                label: item.display_name || item.id,
              }))}
            />
            {accounts.length > 0 ? (
              <Select
                label={t('sessions.account')}
                value={profile}
                onChange={setProfile}
                options={accounts.map((item) => ({ value: item.name, label: item.name }))}
              />
            ) : null}
          </>
        ) : (
          <p className={styles.hint}>{t('sessions.noOtherAI')}</p>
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
            disabled={busy || !provider}
            onClick={() =>
              void run(() => api.contextContinue(runtime.runtime_id, provider, profile))
            }
          >
            {t('sessions.continueAction')}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
