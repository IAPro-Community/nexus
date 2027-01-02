import React from 'react';
import { ChevronRight, CircleAlert, CircleCheck, Gauge, Hand, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { IconButton } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { FinishedAgent, LowAccount, MissionTarget } from '../../nexus/api';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { findHarnessProfile } from './terminalProfiles';
import styles from './AgentSummaryBand.module.scss';

const SHOWN = 3;

/** What changed since the last look. Who waits is the first section below. */
export const AgentSummaryBand: React.FC<{
  missions: number;
  missionTargets?: MissionTarget[];
  finished: FinishedAgent[];
  account?: LowAccount;
  onOpenMissions?: (target?: MissionTarget) => void;
  onOpen: (item: FinishedAgent) => void;
  onDismiss: (items: FinishedAgent[]) => void;
}> = ({ missions, missionTargets = [], finished, account, onOpenMissions, onOpen, onDismiss }) => {
  const { t, i18n } = useTranslation();
  if (missions === 0 && finished.length === 0 && !account) return null;
  const targets = asArray<MissionTarget>(missionTargets);
  const hidden = finished.length - SHOWN;
  const left = account?.remaining_percent;
  return (
    <section className={styles.band} aria-label={t('mobile.summary.label')}>
      {missions > 0 ? (
        <button
          type="button"
          className={styles.line}
          data-kind="waiting"
          onClick={() => onOpenMissions?.(targets[0])}
        >
          <Hand size={16} aria-hidden="true" />
          <strong>{t('mobile.summary.missions', { count: missions })}</strong>
          <ChevronRight size={16} className={styles.chevron} aria-hidden="true" />
        </button>
      ) : null}
      {finished.length > 0 ? (
        <div className={styles.finished}>
          <h2>{t('mobile.summary.finished')}</h2>
          <IconButton
            label={t('mobile.summary.dismiss')}
            onClick={() => onDismiss(finished.slice(0, SHOWN))}
          >
            <X size={17} aria-hidden="true" />
          </IconButton>
          <ul>
            {finished.slice(0, SHOWN).map((item) => (
              <li key={item.key}>
                <button
                  type="button"
                  className={styles.line}
                  data-kind={item.failed ? 'failed' : 'done'}
                  onClick={() => onOpen(item)}
                >
                  {item.failed ? (
                    <CircleAlert size={16} aria-hidden="true" />
                  ) : (
                    <CircleCheck size={16} aria-hidden="true" />
                  )}
                  <span className={styles.text}>
                    <strong>{item.title}</strong>
                    <span>
                      {[item.project_name, item.failed ? t('mobile.summary.failed') : '']
                        .filter(Boolean)
                        .join(' · ')}
                    </span>
                  </span>
                  <time dateTime={item.finished_at}>
                    {formatOpenedAgo(item.finished_at, i18n.language, '')}
                  </time>
                </button>
              </li>
            ))}
          </ul>
          {hidden > 0 ? <p>{t('mobile.summary.more', { count: hidden })}</p> : null}
        </div>
      ) : null}
      {account ? (
        <p className={styles.line} data-kind="account">
          <Gauge size={16} aria-hidden="true" />
          <span className={styles.text}>
            <strong>
              {[findHarnessProfile(account.provider)?.name || account.provider, account.profile]
                .filter(Boolean)
                .join(' · ')}
            </strong>
            <span>
              {left === undefined || left <= 0
                ? t('mobile.summary.accountBlocked')
                : t('mobile.summary.accountLow', {
                    percent: new Intl.NumberFormat(i18n.language, {
                      style: 'percent',
                      maximumFractionDigits: 0,
                    }).format(left / 100),
                  })}
              {account.reset_at
                ? ` ${t('mobile.summary.accountReset', {
                    when: formatOpenedAgo(account.reset_at, i18n.language, ''),
                  })}`
                : null}
            </span>
          </span>
        </p>
      ) : null}
    </section>
  );
};
