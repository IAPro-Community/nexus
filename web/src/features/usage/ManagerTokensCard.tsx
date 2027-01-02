import { useState, type CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';
import { Segmented } from '../../design-system';
import type { ManagerTokenUsage } from '../../typeDefs/usage';
import { groupTokens, sumTokens, type TokenDimension } from './managerUsageModel';
import styles from './ManagerTokensCard.module.scss';
import cardStyles from './ManagerUsagePanel.module.scss';

const PROVIDERS = ['claude', 'codex'] as const;
const VISIBLE_GROUPS = 8;

interface Props {
  rows: ManagerTokenUsage[];
  days: string[];
  enabled: boolean;
  projectsHidden: boolean;
  accountName: (key: string) => string;
}

/** Tokens counted from the local transcripts, by day and by dimension. */
export function ManagerTokensCard({ rows, days, enabled, projectsHidden, accountName }: Props) {
  const { t, i18n } = useTranslation();
  const [dimension, setDimension] = useState<TokenDimension>('model');
  const compact = (value: number) =>
    new Intl.NumberFormat(i18n.language, { notation: 'compact', maximumFractionDigits: 1 }).format(
      value,
    );
  const day = (value: string) =>
    new Intl.DateTimeFormat(i18n.language, { day: 'numeric', month: 'short' }).format(
      new Date(`${value}T00:00:00`),
    );
  const total = sumTokens(rows);
  const daily = days.map((value) => {
    const ofDay = rows.filter((row) => row.day === value);
    return {
      day: value,
      total: sumTokens(ofDay).fresh,
      providers: PROVIDERS.map(
        (provider) => sumTokens(ofDay.filter((row) => row.provider === provider)).fresh,
      ),
    };
  });
  const highest = Math.max(1, ...daily.map((item) => item.total));
  const groups = groupTokens(rows, dimension);
  const largest = Math.max(1, groups[0]?.fresh ?? 0);
  const groupName = (key: string) =>
    key === ''
      ? t(dimension === 'account' ? 'manager.usage.unattributed' : 'manager.usage.unknown')
      : dimension === 'account'
        ? accountName(key)
        : key;

  return (
    <section className={cardStyles.card} aria-labelledby="manager-tokens-title">
      <h2 id="manager-tokens-title">{t('manager.usage.tokensTitle')}</h2>
      <p className={cardStyles.hint}>{t('manager.usage.tokensHint')}</p>
      {rows.length === 0 ? (
        <p className={cardStyles.hint}>
          {t(enabled ? 'manager.usage.tokensEmpty' : 'manager.usage.tokensOff')}
        </p>
      ) : (
        <>
          <dl className={styles.totals}>
            <div>
              <dt>{t('manager.usage.tokensFresh')}</dt>
              <dd>{compact(total.fresh)}</dd>
            </div>
            <div>
              <dt>{t('manager.usage.tokensOutput')}</dt>
              <dd>{compact(total.output)}</dd>
            </div>
            <div>
              <dt>{t('manager.usage.tokensCached')}</dt>
              <dd>{compact(total.cacheRead)}</dd>
            </div>
            <div>
              <dt>{t('manager.usage.responses')}</dt>
              <dd>{compact(total.messages)}</dd>
            </div>
          </dl>
          <ul className={styles.legend}>
            {PROVIDERS.map((provider) => (
              <li key={provider} data-provider={provider}>
                {t(`manager.usage.provider.${provider}`)}
              </li>
            ))}
          </ul>
          <ol className={styles.days} aria-label={t('manager.usage.tokensPerDay')}>
            {daily.map((item) => (
              <li
                key={item.day}
                title={[
                  `${day(item.day)}: ${compact(item.total)}`,
                  ...PROVIDERS.map(
                    (provider, index) =>
                      `${t(`manager.usage.provider.${provider}`)}: ${compact(item.providers[index])}`,
                  ),
                ].join('\n')}
              >
                <span className="nx-sr-only">{`${day(item.day)}: ${compact(item.total)}`}</span>
                {PROVIDERS.map((provider, index) =>
                  item.providers[index] > 0 ? (
                    <i
                      key={provider}
                      data-provider={provider}
                      style={
                        {
                          '--bar-size': `${(100 * item.providers[index]) / highest}%`,
                        } as CSSProperties
                      }
                    />
                  ) : null,
                )}
              </li>
            ))}
          </ol>
          <div className={styles.dates} aria-hidden="true">
            <span>{day(days[0])}</span>
            <span>{t('manager.usage.tokensHighest', { tokens: compact(highest) })}</span>
            <span>{day(days[days.length - 1])}</span>
          </div>
          <Segmented
            ariaLabel={t('manager.usage.groupBy')}
            value={dimension}
            onChange={(value) => setDimension(value as TokenDimension)}
            options={(['model', 'project', 'account'] as const)
              .filter((value) => value !== 'project' || !projectsHidden)
              .map((value) => ({ value, label: t(`manager.usage.by.${value}`) }))}
          />
          <div className={styles.tableScroll}>
            <table className={styles.table}>
              <caption className="nx-sr-only">{t('manager.usage.tokensTitle')}</caption>
              <thead>
                <tr>
                  <th scope="col">{t(`manager.usage.by.${dimension}`)}</th>
                  <th scope="col">{t('manager.usage.tokensFresh')}</th>
                  <th scope="col">{t('manager.usage.tokensOutput')}</th>
                  <th scope="col">{t('manager.usage.tokensCached')}</th>
                </tr>
              </thead>
              <tbody>
                {groups.slice(0, VISIBLE_GROUPS).map((group) => (
                  <tr key={group.key}>
                    <th scope="row">
                      {groupName(group.key)}
                      <i
                        aria-hidden="true"
                        style={
                          { '--bar-size': `${(100 * group.fresh) / largest}%` } as CSSProperties
                        }
                      />
                    </th>
                    <td data-label={t('manager.usage.tokensFresh')}>{compact(group.fresh)}</td>
                    <td data-label={t('manager.usage.tokensOutput')}>{compact(group.output)}</td>
                    <td data-label={t('manager.usage.tokensCached')}>{compact(group.cacheRead)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {groups.length > VISIBLE_GROUPS ? (
            <p className={cardStyles.hint}>
              {t('manager.usage.moreGroups', {
                count: groups.length - VISIBLE_GROUPS,
                tokens: compact(
                  groups.slice(VISIBLE_GROUPS).reduce((sum, group) => sum + group.fresh, 0),
                ),
              })}
            </p>
          ) : null}
        </>
      )}
    </section>
  );
}
