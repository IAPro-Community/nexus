import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Progress } from '../../design-system';
import { NEAR_LIMIT_PERCENT, type AccountMeter } from './accountRowModel';
import { formatResetDescription } from './usageModel';
import styles from './AccountMeterBar.module.scss';

/** One quota window. Only a measured percentage draws a bar. */
export const AccountMeterBar: React.FC<{ meter: AccountMeter }> = ({ meter }) => {
  const { t, i18n } = useTranslation();
  const { reading } = meter;
  const windowName = meter.windowKey
    ? t(meter.windowKey)
    : meter.minutes !== null
      ? t('usage.window.minutes', { count: meter.minutes })
      : meter.label || t('usage.window.unknown');
  const group = meter.groupKey ? t(meter.groupKey) : meter.group;
  const name = [group, windowName].filter(Boolean).join(', ');
  const resetAt = Date.parse(meter.resetTime || '');
  const reset = Number.isNaN(resetAt)
    ? formatResetDescription(meter.resetDescription, i18n.language, (key, options) =>
        t(key, options),
      ) || ''
    : t('usage.capacity.renews', {
        when: new Intl.DateTimeFormat(i18n.language, {
          weekday: 'short',
          hour: '2-digit',
          minute: '2-digit',
        }).format(resetAt),
      });
  const caption = meter.resetsSoon ? t('usage.resetsSoon') : reset;

  return (
    <div
      className={styles.meter}
      role="group"
      aria-label={name}
      data-window-state={reading.state}
      data-low={reading.state === 'measured' && reading.remaining < NEAR_LIMIT_PERCENT}
    >
      <span className={styles.head}>
        <span>{name}</span>
        {reading.state === 'measured' ? (
          <strong className={styles.percent}>
            {t('usage.capacity.free', { percent: Math.round(reading.remaining) })}
          </strong>
        ) : (
          <Badge tone={reading.state === 'limited' ? 'danger' : 'default'}>
            {t(`usage.windowState.${reading.state}`)}
          </Badge>
        )}
      </span>
      {reading.state === 'measured' ? (
        <Progress value={reading.remaining} label={caption} />
      ) : reading.state !== 'expired' && caption ? (
        <small>{caption}</small>
      ) : null}
    </div>
  );
};
