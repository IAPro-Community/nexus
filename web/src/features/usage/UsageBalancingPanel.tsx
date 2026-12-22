import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Badge, Switch } from '../../design-system';
import { nexus, type AccountPreferences } from '../../nexus/api';
import { groupAccountsInUse, type AccountInUse } from './accountsInUseModel';
import styles from './UsageBalancingPanel.module.scss';

const REFRESH_MS = 10_000;

/**
 * Account balancing at a glance: which accounts terminal sessions are using
 * right now (provider-scoped runtimes the dashboard otherwise hides) and the
 * automatic account switching switch.
 */
export const UsageBalancingPanel: React.FC = () => {
  const { t } = useTranslation();
  const [inUse, setInUse] = useState<AccountInUse[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [prefs, setPrefs] = useState<AccountPreferences | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let cancelled = false;
    const load = async () => {
      try {
        const runtimes = await nexus.getAllRuntimes();
        if (!cancelled) setInUse(groupAccountsInUse(runtimes));
      } catch {
        if (!cancelled) setInUse([]);
      } finally {
        if (!cancelled) setLoaded(true);
      }
    };
    void load();
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') void load();
    }, REFRESH_MS);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, []);

  useEffect(() => {
    let cancelled = false;
    nexus
      .getAccountPreferences()
      .then((next) => {
        if (!cancelled) setPrefs(next);
      })
      .catch(() => {
        if (!cancelled) setPrefs(null);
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

  if (!loaded && !prefs) return null;

  return (
    <section
      className={styles.panel}
      aria-labelledby="usage-balancing-title"
      data-tour="usage-balancing"
      data-feature-tour-scope="usage-balancing"
    >
      <div className={styles.column}>
        <h3 id="usage-balancing-title" className={styles.title}>
          {t('usage.balancing.inUseTitle')}
        </h3>
        <p className={styles.hint}>{t('usage.balancing.inUseHint')}</p>
        {inUse.length === 0 ? (
          <p className={styles.empty}>{t('usage.balancing.inUseEmpty')}</p>
        ) : (
          <ul className={styles.list}>
            {inUse.map((account) => (
              <li key={account.key} className={styles.item}>
                <span className={styles.account}>
                  {account.provider} · {account.profile}
                </span>
                <span className={styles.count}>
                  {t('usage.balancing.sessions', { count: account.sessions })}
                </span>
                {account.needsUser > 0 ? (
                  <Badge tone="warning">
                    {t('usage.balancing.needsUser', { count: account.needsUser })}
                  </Badge>
                ) : null}
              </li>
            ))}
          </ul>
        )}
      </div>
      {prefs ? (
        <div className={styles.column}>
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
      ) : null}
    </section>
  );
};
