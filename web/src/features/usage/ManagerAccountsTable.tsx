import { useTranslation } from 'react-i18next';
import { ArrowDown, ArrowUp, ArrowUpDown } from 'lucide-react';
import { Badge, Button } from '../../design-system';
import { useManagerFormat, useProviderName } from './ManagerCharts';
import { managerScope } from './managerAccountsModel';
import {
  accountAdvice,
  accountSections,
  type AccountSort,
  type PaceAccount,
} from './managerPaceModel';
import { firstDirection, type AccountsView } from './managerPreferences';
import { formatMonthlyCost } from './managerReportModel';
import { PaceHint } from './PaceHint';
import styles from './ManagerAccountsTable.module.scss';

const COLUMNS: Array<{ sort: AccountSort; label: string }> = [
  { sort: 'name', label: 'account' },
  { sort: 'person', label: 'person' },
  { sort: 'used', label: 'usage' },
  { sort: 'reset', label: 'renews' },
  { sort: 'status', label: 'status' },
];

interface Props {
  accounts: PaceAccount[];
  now: number;
  view: AccountsView;
  onView: (view: AccountsView) => void;
  assignmentsKnown: boolean;
  busy: boolean;
  showCosts: boolean;
  onEdit: (account: PaceAccount) => void;
  onClear: () => void;
}

function Advice({ account, now }: { account: PaceAccount; now: number }) {
  const { t } = useTranslation();
  const { percent, when } = useManagerFormat();
  const { kind, endsAt, reset, free } = accountAdvice(account, now);
  return (
    <>
      <span>
        {t(`manager.portal.advice.${kind}`, {
          percent: percent(free ?? 0),
          when: reset === null ? '' : when(reset, now),
        })}
      </span>
      {endsAt === null ? null : (
        <span>{t('manager.portal.advice.ends', { when: when(endsAt, now) })}</span>
      )}
    </>
  );
}

/** Accounts of the Manager page: what was used, when it renews, what to do. */
export function ManagerAccountsTable({
  accounts,
  now,
  view,
  onView,
  assignmentsKnown,
  busy,
  showCosts,
  onEdit,
  onClear,
}: Props) {
  const { t, i18n } = useTranslation();
  const { percent, when, within } = useManagerFormat();
  const providerName = useProviderName();
  const column = (id: string) => t(`manager.portal.guide.columns.${id}.name`);

  const groupName = (key: string) => {
    if (view.group === 'provider') return providerName(key);
    if (view.group === 'status') {
      const filter = key === 'attention' ? 'risk' : key === 'ok' ? 'ok' : 'unknown';
      return t(`manager.portal.filter.${filter}`);
    }
    if (key) return key;
    return view.group === 'team' ? t('manager.portal.noTeam') : t('manager.portal.unassignedTitle');
  };

  const renderRow = (item: PaceAccount) => {
    const { account, assignment } = item.row;
    const canEdit = assignmentsKnown && account.authenticated && !!managerScope(account);
    const cost = showCosts ? formatMonthlyCost(assignment?.subscription, i18n.language) : undefined;
    const ownership =
      assignment?.ownership === 'company'
        ? t('usage.managerCompany')
        : assignment?.ownership === 'personal'
          ? t('usage.managerPersonal')
          : '';
    return (
      <tr
        key={item.id}
        data-clickable={canEdit ? 'true' : undefined}
        onClick={(event) => {
          // A click inside the floating hint reaches this row through React.
          if (canEdit && event.currentTarget.contains(event.target as Node)) onEdit(item);
        }}
      >
        <td data-cell="account">
          <strong>{item.name}</strong>
          <small>
            {[providerName(item.provider), assignment?.plan_label || account.quota_view?.plan]
              .filter(Boolean)
              .join(' · ')}
          </small>
          {cost ? (
            <small>
              {t('usage.managerMonthlyCost')}: {cost}
            </small>
          ) : null}
        </td>
        <td data-cell="person">
          {!assignmentsKnown ? (
            '—'
          ) : assignment?.assigned_to ? (
            <>
              <strong>{assignment.assigned_to}</strong>
              <small>{[assignment.team, ownership].filter(Boolean).join(' · ')}</small>
            </>
          ) : (
            <small>{t('manager.portal.unassignedTitle')}</small>
          )}
        </td>
        <td data-cell="usage" data-label={column('usage')}>
          {item.status !== 'unknown' && item.windows.length ? (
            item.windows.map((window) => (
              <PaceHint
                key={`${window.group}/${window.kind}`}
                account={item}
                window={window}
                now={now}
              />
            ))
          ) : (
            <small>{t('manager.portal.status.stale')}</small>
          )}
        </td>
        <td data-cell="renews" data-label={column('renews')}>
          {item.status !== 'unknown' && item.main?.reset ? (
            <>
              <strong>{when(item.main.reset, now)}</strong>
              <small>{within(item.main.reset, now)}</small>
            </>
          ) : (
            '—'
          )}
        </td>
        <td data-cell="status">
          <Badge
            tone={
              item.status === 'ok'
                ? 'info'
                : item.status === 'unknown'
                  ? 'default'
                  : item.reason === 'limited'
                    ? 'danger'
                    : 'warning'
            }
          >
            {t(`manager.portal.status.${item.reason ?? 'ok'}`)}
          </Badge>
          <Advice account={item} now={now} />
        </td>
        <td data-cell="action">
          <Button
            size="sm"
            disabled={!canEdit || busy}
            title={!canEdit ? t('usage.managerIdentity') : undefined}
            onClick={(event) => {
              event.stopPropagation();
              if (canEdit) onEdit(item);
            }}
          >
            {t('usage.managerEdit')}
          </Button>
        </td>
      </tr>
    );
  };

  return (
    <div className={styles.wrap}>
      <table className={styles.table}>
        <caption className="nx-sr-only">{t('manager.portal.tableCaption')}</caption>
        <thead>
          <tr>
            {COLUMNS.map(({ sort, label }) => {
              const active = view.sort === sort;
              const Arrow = !active ? ArrowUpDown : view.direction === 'asc' ? ArrowUp : ArrowDown;
              return (
                <th
                  key={sort}
                  scope="col"
                  aria-sort={
                    active ? (view.direction === 'asc' ? 'ascending' : 'descending') : undefined
                  }
                >
                  <button
                    type="button"
                    title={t(`manager.portal.guide.columns.${label}.text`)}
                    onClick={() =>
                      onView({
                        ...view,
                        sort,
                        direction: !active
                          ? firstDirection(sort)
                          : view.direction === 'asc'
                            ? 'desc'
                            : 'asc',
                      })
                    }
                  >
                    {column(label)} <Arrow size={13} aria-hidden="true" />
                  </button>
                </th>
              );
            })}
            <th scope="col">
              <span className="nx-sr-only">{t('usage.managerEdit')}</span>
            </th>
          </tr>
        </thead>
        {accounts.length ? (
          accountSections(accounts, view.group).map((section) => (
            <tbody key={section.key}>
              {view.group === 'none' ? null : (
                <tr data-group="true">
                  <th scope="rowgroup" colSpan={6}>
                    {groupName(section.key)}
                    <span>
                      {[
                        t('manager.portal.groupAccounts', { count: section.accounts }),
                        section.used === null
                          ? t('manager.portal.noReading')
                          : t('manager.portal.groupUsed', { percent: percent(section.used) }),
                        section.attention
                          ? t('manager.portal.groupAttention', { count: section.attention })
                          : '',
                      ]
                        .filter(Boolean)
                        .join(' · ')}
                    </span>
                  </th>
                </tr>
              )}
              {section.items.map(renderRow)}
            </tbody>
          ))
        ) : (
          <tbody>
            <tr data-empty="true">
              <td colSpan={6}>
                <p>{t('manager.portal.emptyFiltered')}</p>
                <Button size="sm" onClick={onClear}>
                  {t('manager.portal.clearFilters')}
                </Button>
              </td>
            </tr>
          </tbody>
        )}
      </table>
    </div>
  );
}
