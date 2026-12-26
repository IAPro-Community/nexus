import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Switch } from '../../design-system';
import { nexus, type AccountPreferences } from '../../nexus/api';
import styles from './UsageBalancingPanel.module.scss';

/** Whether Nexus may move work to another account by itself, and when. */
export const UsageBalancingPanel: React.FC = () => {
  const { t } = useTranslation();
  const [prefs, setPrefs] = useState<AccountPreferences | null>(null);
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    nexus
      .getAccountPreferences()
      .then((next) => {
        if (!cancelled) setPrefs(next);
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const toggleFallback = useCallback(
    async (next: boolean) => {
      if (saving) return;
      setSaving(true);
      try {
        setPrefs(await nexus.setAccountPreferences({ automatic_fallback: next }));
        toast.success(
          next ? t('usage.balancing.fallbackEnabled') : t('usage.balancing.fallbackDisabled'),
        );
      } catch (err) {
        toast.error(err instanceof Error ? err.message : String(err));
      } finally {
        setSaving(false);
      }
    },
    [saving, t],
  );

  const togglePreventiveSwitching = useCallback(
    async (next: boolean) => {
      if (saving) return;
      setSaving(true);
      try {
        setPrefs(await nexus.setAccountPreferences({ preventive_switching: next }));
        toast.success(
          next ? t('usage.balancing.preventiveEnabled') : t('usage.balancing.preventiveDisabled'),
        );
      } catch (err) {
        toast.error(err instanceof Error ? err.message : String(err));
      } finally {
        setSaving(false);
      }
    },
    [saving, t],
  );

  if (!prefs && !failed) return null;

  return (
    <section
      className={styles.panel}
      aria-labelledby="usage-balancing-title"
      data-tour="usage-balancing"
      data-feature-tour-scope="usage-balancing"
    >
      <h2 id="usage-balancing-title" className={styles.title}>
        {t('usage.balancing.title')}
      </h2>
      {prefs ? (
        <div className={styles.switches}>
          <Switch
            checked={prefs.automatic_fallback}
            onChange={(next) => void toggleFallback(next)}
            label={t('usage.balancing.fallbackLabel')}
            description={t('usage.balancing.fallbackDescription')}
          />
          <Switch
            checked={prefs.preventive_switching}
            onChange={(next) => void togglePreventiveSwitching(next)}
            label={t('usage.balancing.preventiveLabel')}
            description={t('usage.balancing.preventiveDescription', {
              percent: prefs.switch_at_used_percent,
            })}
          />
        </div>
      ) : (
        <p className={styles.note}>{t('usage.balancing.unavailable')}</p>
      )}
    </section>
  );
};
