import React, { useCallback, useEffect, useState } from 'react';
import { ChevronRight, Gauge } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { asArray } from '../../lib/safeArray';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { nexus } from '../../nexus/api';
import type { ProviderAccount } from '../../types';
import { accountGlances, accountsGlance } from '../usage/accountGlance';
import { useQuotaText } from '../usage/useQuotaText';
import { findHarnessProfile } from './terminalProfiles';
import styles from './AgentSummaryBand.module.scss';

const REFRESH_MS = 60_000;

/** The tightest limit of all accounts, one tap away from the full list. */
export const AccountsGlance: React.FC<{ onOpen: () => void }> = ({ onOpen }) => {
  const { t } = useTranslation();
  const quotaText = useQuotaText();
  const [accounts, setAccounts] = useState<ProviderAccount[] | null>(null);
  const [failed, setFailed] = useState(false);
  const refresh = useCallback(
    () =>
      nexus.listResources().then(
        (result) => {
          setAccounts(asArray<ProviderAccount>(result?.accounts));
          setFailed(false);
        },
        () => setFailed(true),
      ),
    [],
  );
  useEffect(() => void refresh(), [refresh]);
  useVisibilityInterval(() => void refresh(), REFRESH_MS);

  const { total, unknown, tightest } = accountsGlance(accountGlances(accounts ?? [], Date.now()));
  const name = tightest
    ? [findHarnessProfile(tightest.provider)?.name || tightest.provider, tightest.profile]
        .filter(Boolean)
        .join(' · ')
    : '';
  let detail: string;
  if (accounts === null) detail = t(failed ? 'quotaGlance.failed' : 'quotaGlance.reading');
  else if (total === 0) detail = t('quotaGlance.none');
  else if (tightest) detail = `${name}: ${quotaText(tightest)}`;
  else detail = t('quotaGlance.allUnknown', { count: total });
  return (
    <section className={styles.band} aria-label={t('quotaGlance.title')}>
      <button
        type="button"
        className={styles.line}
        data-kind="quota"
        data-tour="mobile-accounts"
        onClick={onOpen}
      >
        <Gauge size={16} aria-hidden="true" />
        <span className={styles.text}>
          <strong>{t('quotaGlance.title')}</strong>
          <span>
            {detail}
            {tightest && unknown > 0 ? ` · ${t('quotaGlance.others', { count: unknown })}` : ''}
            {failed && accounts !== null ? ` · ${t('quotaGlance.stale')}` : ''}
          </span>
        </span>
        <ChevronRight size={16} className={styles.chevron} aria-hidden="true" />
      </button>
    </section>
  );
};
