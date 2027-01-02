import React, { useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { folderName } from '../../shared/runtimeStatus';
import { SettingsCard } from '../../shared/SettingsCard';
import type { TelemetryHistoryEvent, TelemetryStats } from '../../types';
import { formatDuration } from './sessionRowModel';
import styles from './SessionLog.module.scss';

const KNOWN_EVENTS = new Set([
  'SESSION_STARTED',
  'RATE_LIMIT_DETECTED',
  'FALLBACK_TRIGGERED',
  'PROFILE_SELECTED',
  'QUOTA_REFRESHED',
]);

/** Limits, account changes and starts of the whole computer, read on demand. */
export const SessionLog: React.FC = () => {
  const { t, i18n } = useTranslation();
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [stats, setStats] = useState<TelemetryStats | null>(null);
  const [events, setEvents] = useState<TelemetryHistoryEvent[] | null>(null);
  const [provider, setProvider] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    // A failed read stays null: it must not look like "nothing happened".
    const [nextStats, nextEvents] = await Promise.all([
      nexus.getTelemetryStats(7).catch(() => null),
      nexus.getTelemetryHistory(100).catch(() => null),
    ]);
    setStats(nextStats);
    setEvents(nextEvents && asArray(nextEvents));
    setLoading(false);
  }, []);

  const providers = [...new Set((events ?? []).map((event) => event.provider_id))]
    .filter(Boolean)
    .sort();
  const visible = (events ?? []).filter((event) => !provider || event.provider_id === provider);
  const failed = open && !loading && (stats === null || events === null);

  return (
    <SettingsCard title={t('sessions.log.title')} hint={t('sessions.log.hint')} busy={loading}>
      <div className={styles.controls}>
        <Button
          aria-expanded={open}
          onClick={() => {
            setOpen(!open);
            if (!open) void load();
          }}
        >
          {t(open ? 'sessions.log.hide' : 'sessions.log.show')}
        </Button>
        {open && providers.length > 1 ? (
          <Select
            label={t('sessions.log.provider')}
            value={provider}
            onChange={setProvider}
            options={[
              { value: '', label: t('common.all') },
              ...providers.map((id) => ({ value: id, label: id })),
            ]}
          />
        ) : null}
      </div>
      {open && loading && !events ? (
        <p role="status" className={styles.line}>
          {t('common.loading')}
        </p>
      ) : null}
      {failed ? <InlineAlert tone="warning">{t('sessions.log.unavailable')}</InlineAlert> : null}
      {open && stats ? (
        <p className={styles.line}>
          {t('sessions.log.summary', {
            sessions: stats.total_sessions,
            fallbacks: stats.total_fallbacks,
            limits: stats.total_rate_limits,
          })}
        </p>
      ) : null}
      {open && events && visible.length === 0 ? (
        <p className={styles.line}>{t('sessions.log.empty')}</p>
      ) : null}
      {open && visible.length > 0 ? (
        <ul className={styles.events}>
          {visible.map((event, index) => (
            <li key={`${event.timestamp}-${index}`}>
              <strong>
                {KNOWN_EVENTS.has(event.type) ? t(`sessions.log.event.${event.type}`) : event.type}
              </strong>
              <span>
                {[
                  [
                    event.provider_id,
                    event.profile_id && event.account_name
                      ? `${event.profile_id} (${event.account_name})`
                      : event.profile_id || event.account_name || '',
                  ]
                    .filter(Boolean)
                    .join(', '),
                  event.fallback_profile &&
                    t('sessions.log.changedTo', {
                      profile: event.fallback_account_name
                        ? `${event.fallback_profile} (${event.fallback_account_name})`
                        : event.fallback_profile,
                    }),
                  event.duration_ms && formatDuration(event.duration_ms, i18n.language),
                  folderName(event.workspace || ''),
                ]
                  .filter(Boolean)
                  .join(' · ')}
              </span>
              <time dateTime={event.timestamp}>
                {formatOpenedAgo(event.timestamp, i18n.language, t('common.unknown'))}
              </time>
              {event.reason || event.failure_kind ? (
                <small>{[event.failure_kind, event.reason].filter(Boolean).join(': ')}</small>
              ) : null}
            </li>
          ))}
        </ul>
      ) : null}
    </SettingsCard>
  );
};
