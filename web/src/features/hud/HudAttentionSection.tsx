import React from 'react';
import { AlertTriangle } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import type { MascotAttention, MascotAttentionGroup } from './mascotModel';
import styles from './NexusHud.module.scss';

export interface HudAttentionSectionProps {
  groups: readonly MascotAttentionGroup[];
  items: readonly MascotAttention[];
  alertActionPending: boolean;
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
  onOpen,
  onSnooze,
  onSnoozeAll,
}) => {
  const { t } = useTranslation();
  if (groups.length === 0) return null;
  const visible = groups.slice(0, 8);

  return (
    <section
      className={styles.runtimeAttention}
      aria-label={t('hud.mascot.pendingCount', { count: items.length })}
      data-mascot-attention-list
    >
      <div className={styles.mascotAttentionHeader}>
        <strong>
          <AlertTriangle size={14} aria-hidden="true" />
          {t('hud.mascot.pendingCount', { count: items.length })}
        </strong>
        <button
          type="button"
          onClick={onSnoozeAll}
          disabled={alertActionPending && items.some((item) => item.target === 'usage')}
        >
          {t('hud.mascot.snoozeAll')}
        </button>
      </div>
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
      {groups.length > visible.length && <small>{groups.length - visible.length}</small>}
    </section>
  );
};
