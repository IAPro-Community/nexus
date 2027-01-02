import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { ProviderAccount } from '../../types';
import type { FlowStepModel } from './flowModel';
import { stopsAtLimit } from './flowStepView';

const keyOf = (provider?: string, profile?: string) => `${provider || ''}/${profile || ''}`;

/** Which account a step uses and what happens when that account runs out. */
export const FlowStepAccount: React.FC<{
  step: FlowStepModel;
  onChange: (patch: Partial<FlowStepModel>) => void;
}> = ({ step, onChange }) => {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<ProviderAccount[]>([]);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let current = true;
    nexus
      .listResources()
      .then((answer) => {
        if (current) setAccounts(asArray<ProviderAccount>(answer.accounts));
      })
      .catch(() => {
        if (current) setFailed(true);
      });
    return () => {
      current = false;
    };
  }, []);

  const fixed = Boolean(step.provider || step.profile);
  const key = keyOf(step.provider, step.profile);
  const options = accounts.map((account) => ({
    value: keyOf(account.provider, account.profile),
    label: account.display_name || keyOf(account.provider, account.profile),
  }));
  // A saved choice stays visible even when that account cannot be found now.
  if (fixed && !options.some(({ value }) => value === key))
    options.push({ value: key, label: key });

  const choose = (value: string) => {
    if (value === 'BALANCED' || value === 'PRESERVE_QUOTA') {
      onChange({ provider: undefined, profile: undefined, resourcePolicy: value });
      return;
    }
    const split = value.indexOf('/');
    onChange({
      provider: value.slice(0, split) || undefined,
      profile: value.slice(split + 1) || undefined,
      resourcePolicy: stopsAtLimit(step) ? 'MANUAL' : 'PREFER_PROVIDER',
    });
  };

  return (
    <>
      <div>
        <Select
          label={t('flow.execution.account')}
          value={
            fixed ? key : step.resourcePolicy === 'PRESERVE_QUOTA' ? 'PRESERVE_QUOTA' : 'BALANCED'
          }
          onChange={choose}
          options={[
            { value: 'BALANCED', label: t('flow.execution.nexusChooses') },
            { value: 'PRESERVE_QUOTA', label: t('flow.editing.saveQuota') },
            ...options,
          ]}
        />
        {failed ? <small role="status">{t('flow.editing.accountsFailed')}</small> : null}
      </div>
      <Select
        label={t('flow.execution.atLimit')}
        value={stopsAtLimit(step) ? 'stop' : 'switch'}
        disabled={!fixed}
        onChange={(value) =>
          onChange({ resourcePolicy: value === 'stop' ? 'MANUAL' : 'PREFER_PROVIDER' })
        }
        options={[
          { value: 'switch', label: t('flow.execution.switches') },
          { value: 'stop', label: t('flow.execution.stops') },
        ]}
      />
    </>
  );
};
