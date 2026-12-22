import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Switch } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { ManagerUsageReport } from '../../typeDefs/usage';
import styles from './ManagerUsagePanel.module.scss';

interface Props {
  report: ManagerUsageReport;
  onChanged: () => void;
}

/** Says since when there is history and controls the regular recording. */
export function ManagerCollectionNotice({ report, onChanged }: Props) {
  const { t, i18n } = useTranslation();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const toggle = async (enabled: boolean) => {
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      const preferences = await nexus.getCapacityPreferences();
      await nexus.putCapacityPreferences({
        ...preferences,
        // Alerts also depend on "enabled", so stopping only ends the recording.
        enabled: enabled || preferences.enabled,
        background_enabled: enabled,
      });
      onChanged();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className={styles.collection} aria-label={t('manager.usage.collectionTitle')}>
      <p>
        {report.history_since
          ? t('manager.usage.historySince', {
              date: new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium' }).format(
                Date.parse(report.history_since),
              ),
            })
          : t('manager.usage.historyEmpty')}
      </p>
      {report.collection.can_change ? (
        <Switch
          checked={report.collection.enabled}
          onChange={(enabled) => void toggle(enabled)}
          label={t('manager.usage.collectionTitle')}
          description={t('manager.usage.collectionHint')}
        />
      ) : (
        <p>
          {t(
            report.collection.enabled
              ? 'manager.usage.collectionOn'
              : 'manager.usage.collectionOff',
          )}
        </p>
      )}
      {error ? <p role="alert">{error}</p> : null}
    </section>
  );
}
