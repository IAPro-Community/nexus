import { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { nexus } from '../../nexus/api';
import { Switch } from '../../design-system';
import type { ResetPolicy } from '../../typeDefs/resets';
import styles from './CapacityMonitorSettings.module.scss';

export function ResetSettings() {
  const { t } = useTranslation();
  const [policy, setPolicy] = useState<ResetPolicy>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  useEffect(() => {
    let active = true;
    async function load() {
      try {
        const view = await nexus.resets();
        if (active) setPolicy(view.policy);
      } catch {
        if (active) setError(true);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, []);
  const save = async (p: ResetPolicy) => {
    setBusy(true);
    setError(false);
    try {
      setPolicy((await nexus.resets({ operation: 'policy', policy: p })).policy);
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className={styles.section} aria-label={t('resets.automatic')} aria-busy={busy}>
      <h3>{t('resets.automatic')}</h3>
      {error ? <p role="alert">{t('resets.error')}</p> : null}
      {policy ? (
        <fieldset disabled={busy} className={styles.section}>
          <legend>{t('resets.saved')}</legend>
          <Switch
            checked={policy.automatic}
            label={t('resets.enable')}
            description={t('resets.rules')}
            onChange={(automatic) => void save({ ...policy, automatic })}
          />
          <Switch
            checked={policy.claude}
            label={t('resets.claude')}
            description={t('resets.experimental')}
            onChange={(claude) => void save({ ...policy, claude })}
          />
          <Switch
            checked={!!policy.web}
            label={t('resets.allowBrowser')}
            description={t('resets.browserRule')}
            onChange={(web) => void save({ ...policy, web })}
          />
        </fieldset>
      ) : null}
    </section>
  );
}
