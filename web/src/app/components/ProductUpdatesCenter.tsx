import React, { useEffect, useRef, useState } from 'react';
import { Megaphone } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Dialog, DropdownMenu } from '../../design-system';
import {
  announcementStorageKey,
  featureAnnouncements,
  isAnnouncementUnread,
  type FeatureAnnouncement,
} from '../../features/work/featureAnnouncements';
import { requestFeatureReveal } from '../../features/work/featureReveal';
import { useCompactViewport } from '../../shared/useCompactViewport';
import styles from './ProductUpdatesCenter.module.scss';

export function useProductAnnouncements(enabled: boolean): {
  announcements: readonly FeatureAnnouncement[];
  unread: readonly FeatureAnnouncement[];
  markAllRead: () => void;
} {
  const [, refresh] = useState(0);
  const compact = useCompactViewport();
  useEffect(() => {
    const update = () => refresh((current) => current + 1);
    window.addEventListener('storage', update);
    window.addEventListener('nexus:feature-discovery-updated', update);
    return () => {
      window.removeEventListener('storage', update);
      window.removeEventListener('nexus:feature-discovery-updated', update);
    };
  }, []);
  if (!enabled) {
    return { announcements: [], unread: [], markAllRead: () => undefined };
  }
  const announcements = featureAnnouncements.filter((item) => compact || !item.phoneOnly);
  const unread = announcements.filter((item) => {
    try {
      return isAnnouncementUnread(
        item,
        window.localStorage.getItem(announcementStorageKey(item.id)),
      );
    } catch {
      return false;
    }
  });
  const markAllRead = () => {
    for (const item of announcements) {
      try {
        window.localStorage.setItem(announcementStorageKey(item.id), String(item.revision));
      } catch {
        /* Local storage is optional. */
      }
    }
    window.dispatchEvent(new Event('nexus:feature-discovery-updated'));
  };
  return { announcements, unread, markAllRead };
}

/**
 * Global What's New entry. Uses the same local, versioned catalog as the
 * contextual tours; no duplicated news feed or backend polling is required.
 */
export const ProductUpdatesCenter: React.FC<{
  enabled: boolean;
  projectId: string;
  onOpenSurface?: (kind: string) => void;
}> = ({ enabled, projectId, onOpenSurface }) => {
  const { t } = useTranslation();
  const openingFeature = useRef(false);
  const { announcements, unread, markAllRead } = useProductAnnouncements(enabled);
  if (!enabled) return null;

  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button
          type="button"
          className={styles.trigger}
          title={t('discovery.globalHint', 'Veja os novos recursos desta versão')}
          aria-label={t('discovery.globalUnread', '{{count}} novidades do Nexus', {
            count: unread.length,
          })}
        >
          <Megaphone size={16} aria-hidden="true" />
          {unread.length > 0 && <Badge tone="brand">{unread.length}</Badge>}
        </button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          className={styles.menu}
          align="end"
          sideOffset={8}
          onCloseAutoFocus={(event) => {
            // The tour that is about to open owns the focus, not the trigger.
            if (openingFeature.current) event.preventDefault();
            openingFeature.current = false;
          }}
        >
          <div className={styles.heading}>
            <strong>{t('discovery.globalTitle', 'Novidades do Nexus')}</strong>
            <small>
              {t('discovery.globalDescription', 'Descubra melhorias na própria interface')}
            </small>
          </div>
          {announcements.map((item) => {
            const newItem = unread.some((entry) => entry.id === item.id);
            return (
              <DropdownMenu.Item
                key={item.id}
                className={styles.item}
                onSelect={() => {
                  if (!onOpenSurface) return;
                  openingFeature.current = requestFeatureReveal(item.id, projectId);
                  onOpenSurface(item.openSurface);
                }}
                disabled={!onOpenSurface}
              >
                <span className={styles.title}>
                  {t(item.title)}
                  {newItem && (
                    <span className={styles.dot} aria-label={t('discovery.unread', 'Não lida')} />
                  )}
                </span>
                <span className={styles.body}>{t(item.summary)}</span>
                <span className={styles.action}>{t('discovery.openArea', 'Abrir área')}</span>
              </DropdownMenu.Item>
            );
          })}
          {unread.length > 0 && (
            <DropdownMenu.Item className={styles.markRead} onSelect={markAllRead}>
              {t('discovery.markAllRead', 'Marcar todas como lidas')}
            </DropdownMenu.Item>
          )}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};

/** Full-screen phone dialog opened from the overflow menu so the top bar stays roomy. */
export const ProductUpdatesDialog: React.FC<{
  open: boolean;
  enabled: boolean;
  projectId: string;
  onClose: () => void;
  onOpenSurface?: (kind: string) => void;
}> = ({ open, enabled, projectId, onClose, onOpenSurface }) => {
  const { t } = useTranslation();
  const { announcements, unread, markAllRead } = useProductAnnouncements(enabled);
  if (!enabled) return null;
  return (
    <Dialog open={open} onClose={onClose} title={t('discovery.globalTitle')} full>
      <div className={styles.heading}>
        <small>{t('discovery.globalDescription')}</small>
      </div>
      {announcements.map((item) => {
        const newItem = unread.some((entry) => entry.id === item.id);
        return (
          <button
            key={item.id}
            type="button"
            className={styles.item}
            disabled={!onOpenSurface}
            onClick={() => {
              if (!onOpenSurface) return;
              requestFeatureReveal(item.id, projectId);
              onClose();
              onOpenSurface(item.openSurface);
            }}
          >
            <span className={styles.title}>
              {t(item.title)}
              {newItem && (
                <span className={styles.dot} aria-label={t('discovery.unread', 'Não lida')} />
              )}
            </span>
            <span className={styles.body}>{t(item.summary)}</span>
            <span className={styles.action}>{t('discovery.openArea', 'Abrir área')}</span>
          </button>
        );
      })}
      {unread.length > 0 && (
        <button type="button" className={styles.markRead} onClick={markAllRead}>
          {t('discovery.markAllRead', 'Marcar todas como lidas')}
        </button>
      )}
    </Dialog>
  );
};
