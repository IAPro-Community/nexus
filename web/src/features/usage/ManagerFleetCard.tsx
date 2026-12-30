import { useTranslation } from 'react-i18next';
import type { ManagerFleetUsage } from '../../typeDefs/usage';
import { limitGroup } from './managerPaceModel';
import { useWindowKindLabel } from './useWindowKindLabel';
import styles from './ManagerUsagePanel.module.scss';

/** How many accounts the observed work really needed at the same time. */
export function ManagerFleetCard({ fleet }: { fleet: ManagerFleetUsage[] }) {
  const { t, i18n } = useTranslation();
  const windowLabel = useWindowKindLabel();
  const number = (value: number) =>
    new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 1 }).format(value);
  const date = (value: string) =>
    new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' }).format(
      Date.parse(value),
    );
  return (
    <section className={styles.card} aria-labelledby="manager-fleet-title">
      <h2 id="manager-fleet-title">{t('manager.usage.fleetTitle')}</h2>
      <p className={styles.hint}>{t('manager.usage.fleetHint')}</p>
      <ul className={styles.fleet}>
        {fleet.map((item) => (
          <li key={[item.provider, item.group, item.kind].join('/')}>
            <strong>
              {[
                item.provider,
                limitGroup(
                  item.group,
                  fleet.filter((other) => other.provider === item.provider),
                ),
                windowLabel(item.kind),
              ]
                .filter(Boolean)
                .join(' · ')}
            </strong>
            <span>
              {t('manager.usage.fleetPeak', {
                peak: number(item.peak_accounts),
                total: item.accounts,
                date: date(item.peak_at),
              })}
            </span>
            <small>
              {item.recommended === undefined
                ? t('manager.usage.fleetInsufficient', {
                    observed: item.observed_days,
                    required: item.required_days,
                  })
                : t('manager.usage.fleetRecommended', { count: item.recommended })}
            </small>
          </li>
        ))}
      </ul>
    </section>
  );
}
