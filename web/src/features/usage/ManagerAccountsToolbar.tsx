import { useTranslation } from 'react-i18next';
import { ArrowDown, ArrowUp } from 'lucide-react';
import { Button, Input, Select } from '../../design-system';
import { useProviderName } from './ManagerCharts';
import {
  ACCOUNT_GROUPS,
  ACCOUNT_SORTS,
  filterAccounts,
  type AccountGroup,
  type AccountSort,
  type AccountsFilter,
  type PaceAccount,
} from './managerPaceModel';
import { firstDirection, type AccountsView } from './managerPreferences';
import styles from './ManagerAccountsToolbar.module.scss';

const FILTERS: AccountsFilter[] = ['all', 'ok', 'risk', 'unassigned', 'unknown'];

interface Props {
  /** Accounts left by the search and the two lists, before the situation. */
  accounts: PaceAccount[];
  assignmentsKnown: boolean;
  filter: AccountsFilter;
  onFilter: (filter: AccountsFilter) => void;
  query: string;
  onQuery: (query: string) => void;
  providers: string[];
  provider: string;
  onProvider: (provider: string) => void;
  teams: string[];
  team: string;
  onTeam: (team: string) => void;
  view: AccountsView;
  onView: (view: AccountsView) => void;
}

/** Everything that narrows or arranges the accounts of the Manager page. */
export function ManagerAccountsToolbar(props: Props) {
  const { accounts, assignmentsKnown, filter, providers, teams, view, onView } = props;
  const { t } = useTranslation();
  const providerName = useProviderName();
  const Arrow = view.direction === 'asc' ? ArrowUp : ArrowDown;
  const direction = t(`manager.portal.direction.${view.direction}`);
  return (
    <div className={styles.root} role="search">
      <div className={styles.filters} role="group" aria-label={t('manager.portal.filterLabel')}>
        {FILTERS.map((id) => (
          <button
            key={id}
            type="button"
            data-filter={id}
            aria-pressed={filter === id}
            onClick={() => props.onFilter(id)}
          >
            {t(`manager.portal.filter.${id}`)}{' '}
            <b>
              {id === 'unassigned' && !assignmentsKnown ? '—' : filterAccounts(accounts, id).length}
            </b>
          </button>
        ))}
      </div>
      <div className={styles.controls}>
        <label data-wide="true">
          <span>{t('manager.portal.searchLabel')}</span>
          <Input
            aria-label={t('usage.managerSearch')}
            placeholder={t('usage.managerSearch')}
            value={props.query}
            onChange={props.onQuery}
          />
        </label>
        {providers.length > 1 ? (
          <label>
            <span>{t('usage.managerProvider')}</span>
            <Select
              aria-label={t('usage.managerProvider')}
              value={props.provider}
              onChange={props.onProvider}
              options={[
                { value: '', label: t('manager.portal.allProviders') },
                ...providers.map((value) => ({ value, label: providerName(value) })),
              ]}
            />
          </label>
        ) : null}
        {teams.length ? (
          <label>
            <span>{t('usage.managerTeam')}</span>
            <Select
              aria-label={t('usage.managerTeam')}
              value={props.team}
              onChange={props.onTeam}
              options={[
                { value: '', label: t('manager.portal.allTeams') },
                ...teams.map((value) => ({ value, label: value })),
              ]}
            />
          </label>
        ) : null}
        <label>
          <span>{t('manager.portal.groupLabel')}</span>
          <Select
            aria-label={t('manager.portal.groupLabel')}
            value={view.group}
            onChange={(value) => onView({ ...view, group: value as AccountGroup })}
            options={ACCOUNT_GROUPS.map((value) => ({
              value,
              label: t(`manager.portal.group.${value}`),
            }))}
          />
        </label>
        <div className={styles.sort}>
          <label>
            <span>{t('manager.portal.sortLabel')}</span>
            <Select
              aria-label={t('manager.portal.sortLabel')}
              value={view.sort}
              onChange={(value) => {
                const sort = value as AccountSort;
                onView({ ...view, sort, direction: firstDirection(sort) });
              }}
              options={ACCOUNT_SORTS.map((value) => ({
                value,
                label: t(`manager.portal.sort.${value}`),
              }))}
            />
          </label>
          <Button
            aria-label={direction}
            title={direction}
            onClick={() =>
              onView({ ...view, direction: view.direction === 'asc' ? 'desc' : 'asc' })
            }
          >
            <Arrow size={14} aria-hidden="true" />
          </Button>
        </div>
      </div>
    </div>
  );
}
