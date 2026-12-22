import { useTranslation } from 'react-i18next';
import { asStringArray } from '../../lib/safeArray';
import type { ManagerCostEvidence as CostEvidence } from './managerReportModel';
import styles from './ManagerCostEvidence.module.scss';

/**
 * One account's cost evidence for the reporting window.
 *
 * The three classes are shown side by side and never summed: a provider-reported
 * amount is measured spend, an API-equivalent amount is a price-book estimate,
 * and an inferred amount is neither. Showing one blended number would turn an
 * estimate into a bill the provider never sent.
 */
export function ManagerCostEvidence({ evidence }: { evidence: CostEvidence }) {
  const { t, i18n } = useTranslation();
  const amount = (micro: number) =>
    new Intl.NumberFormat(i18n.language, {
      style: 'currency',
      currency: 'USD',
      maximumFractionDigits: 4,
    }).format(micro / 1_000_000);

  // Go encodes an empty slice as null on some paths; never call .length on a
  // value the API may send as null.
  const sources = asStringArray(evidence.sources);

  return (
    <section className={styles.root} aria-label={t('usage.managerCostEvidenceTitle')}>
      <strong>{t('usage.managerCostEvidenceTitle')}</strong>
      {evidence.observation_count > 0 ? (
        <dl className={styles.metrics}>
          <div>
            <dt>{t('usage.managerCostProviderReported')}</dt>
            <dd>
              {evidence.reported_observations > 0
                ? amount(evidence.provider_reported_microusd)
                : t('usage.managerCostNotObserved')}
            </dd>
          </div>
          <div>
            <dt>{t('usage.managerCostApiEquivalent')}</dt>
            <dd>
              {evidence.equivalent_observations > 0
                ? amount(evidence.api_equivalent_microusd)
                : t('usage.managerCostNotObserved')}
            </dd>
          </div>
          <div>
            <dt>{t('usage.managerCostInferred')}</dt>
            <dd>
              {evidence.inferred_observations > 0
                ? amount(evidence.inferred_microusd)
                : t('usage.managerCostNotObserved')}
            </dd>
          </div>
          {evidence.unclassified_microusd > 0 ? (
            <div>
              <dt>{t('usage.managerCostUnclassified')}</dt>
              <dd>{amount(evidence.unclassified_microusd)}</dd>
            </div>
          ) : null}
          <div>
            <dt>{t('usage.managerCostUnknown')}</dt>
            <dd>{evidence.unknown_observations}</dd>
          </div>
        </dl>
      ) : (
        <p>{t('usage.managerReportProviderCostUnavailable')}</p>
      )}
      <small>
        {t('usage.managerCostSources')}:{' '}
        {sources.length ? sources.join(', ') : t('usage.managerCostNotObserved')}
      </small>
      <small>{t('usage.managerCostWindowHint')}</small>
    </section>
  );
}
