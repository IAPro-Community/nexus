import React, { useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ChevronRight } from 'lucide-react';
import { isExperimentalComposerFlowSurface, useOptionalFeatures } from '../../app/composerFlowFlag';
import { visibleRailGroups, type RailSurface } from './railTools';
import { readMoreOpen, writeMoreOpen } from './railMoreState';
import styles from './RailNav.module.scss';

/** The only list of places in Nexus. `active` marks where the user is now. */
export const RailNav: React.FC<{
  active?: string;
  /** Agents and plans of this project waiting for an answer. */
  decisions?: number;
  onOpen: (surface: RailSurface) => void;
}> = ({ active, decisions = 0, onOpen }) => {
  const { t } = useTranslation();
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  const groups = visibleRailGroups(
    (id) => COMPOSER_FLOW_ENABLED || !isExperimentalComposerFlowSurface(id),
  );
  const moreId = useId();
  const activeInMore = groups.some(
    (group) => group.collapsible && group.items.some((item) => item.id === active),
  );
  const [moreOpen, setMoreOpen] = useState(() => readMoreOpen() || activeInMore);
  // Arriving at a hidden place (Ctrl K, a link) must show where the person is.
  useEffect(() => {
    if (activeInMore) setMoreOpen(true);
  }, [activeInMore]);
  const toggleMore = () => {
    setMoreOpen(!moreOpen);
    writeMoreOpen(!moreOpen);
  };

  return (
    <nav className={styles.nav} aria-label={t('rail.places')}>
      {groups.map((group) => (
        <React.Fragment key={group.id}>
          {group.collapsible ? (
            <button
              type="button"
              className={styles.more}
              aria-expanded={moreOpen}
              aria-controls={moreId}
              onClick={toggleMore}
            >
              <ChevronRight size={15} aria-hidden="true" />
              <span className={styles.label}>{t(group.titleKey)}</span>
            </button>
          ) : null}
          <ul
            id={group.collapsible ? moreId : undefined}
            className={styles.group}
            aria-label={t(group.titleKey)}
            hidden={group.collapsible && !moreOpen}
          >
            {group.items.map(({ id, labelKey, icon: Icon }) => (
              <li key={id}>
                <button
                  type="button"
                  className={styles.item}
                  data-surface={id}
                  aria-current={active === id ? 'page' : undefined}
                  onClick={() => onOpen(id)}
                >
                  <Icon size={17} aria-hidden="true" />
                  <span className={styles.label}>{t(labelKey)}</span>
                  {id === 'overview' && decisions > 0 ? (
                    <span className={styles.badge}>
                      <span aria-hidden="true">{decisions}</span>
                      <span className="nx-sr-only">
                        {t('overview.decisionsTitle', { count: decisions })}
                      </span>
                    </span>
                  ) : null}
                </button>
              </li>
            ))}
          </ul>
        </React.Fragment>
      ))}
    </nav>
  );
};
