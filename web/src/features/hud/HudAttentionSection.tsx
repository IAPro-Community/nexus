import React from 'react';
import { AlertTriangle } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import type { MascotAttention, MascotAttentionGroup } from './mascotModel';
import styles from './NexusHud.module.scss';

export interface HudAttentionSectionProps {
  groups: readonly MascotAttentionGroup[];
  items: readonly MascotAttention[];
  alertActionPending: boolean;
  stale?: boolean;
  lastUpdatedAt?: number | null;
  onOpen: (item: MascotAttention) => void;
  onSnooze: (item: MascotAttention) => void;
  onSnoozeAll: () => void;
}

/**
 * Grouped pending-attention list of the HUD (mascot surfaces). Extracted from
 * NexusHud so the shell stays navigable; behavior is unchanged — it presents
 * already-classified attention, it never derives one.
 */
export const HudAttentionSection: React.FC<HudAttentionSectionProps> = ({
  groups,
  items,
  alertActionPending,
  stale = false,
  lastUpdatedAt = null,
  onOpen,
  onSnooze,
  onSnoozeAll,
}) => {
  const { t } = useTranslation();
  if (groups.length === 0) return null;
  const visible = groups.slice(0, 8);
  const overflowCount = groups
    .slice(visible.length)
    .reduce((total, group) => total + group.count, 0);
  const staleTitle = lastUpdatedAt
    ? t('hud.shell.attentionStaleAt', {
        time: new Intl.DateTimeFormat(undefined, {
          timeStyle: 'short',
        }).format(new Date(lastUpdatedAt)),
      })
    : t('hud.shell.attentionStale');

  return (
    <section
      className={styles.runtimeAttention}
      aria-label={t('hud.mascot.pendingCount', { count: items.length })}
      data-mascot-attention-list
      data-stale={stale ? 'true' : undefined}
    >
      <div className={styles.mascotAttentionHeader}>
        <strong>
          <AlertTriangle size={14} aria-hidden="true" />
          {t('hud.mascot.pendingCount', { count: items.length })}
          {stale && (
            <span
              className={styles.staleBadge}
              data-hud-stale="attention"
              title={staleTitle}
              role="status"
            >
              {t('hud.shell.staleBadge')}
            </span>
          )}
        </strong>
        <button
          type="button"
          onClick={onSnoozeAll}
          disabled={alertActionPending && items.some((item) => item.target === 'usage')}
        >
          {t('hud.mascot.snoozeAll')}
        </button>
      </div>
      {stale && <p className={styles.staleNote}>{staleTitle}</p>}
      <ul>
        {visible.map((group) => {
          const first = group.items[0];
          return (
            <li key={group.key}>
              <span>
                <b>
                  {t(group.titleKey)}
                  {group.count > 1 && <small> ×{group.count}</small>}
                </b>
                <br />
                <small>{t(group.detailKey)}</small>
              </span>
              <div className={styles.mascotAttentionActions}>
                <button type="button" onClick={() => onOpen(first)}>
                  {t('hud.mascot.open')}
                </button>
                <button
                  type="button"
                  onClick={() => group.items.forEach(onSnooze)}
                  disabled={alertActionPending && group.target === 'usage'}
                >
                  {t('hud.mascot.snooze')}
                </button>
              </div>
            </li>
          );
        })}
      </ul>
      {overflowCount > 0 && (
        <small className={styles.overflowNote} data-hud-attention-overflow>
          {t('hud.mascot.morePending', { count: overflowCount })}
        </small>
      )}
    </section>
  );
};
