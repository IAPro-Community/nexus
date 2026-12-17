import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Input, Progress, Select } from '../../design-system';
import type { ManagerAssignment, ProviderAccount } from '../../types';
import { nexus } from '../../nexus/api';
import { managerRows, managerWindows } from './managerAccountsModel';
import styles from './ManagerAccountsPanel.module.scss';

interface Props {
  accounts: ProviderAccount[];
  now: number;
  onRegister: () => void;
}

type Edit = { account: ProviderAccount; assignment: ManagerAssignment };

const emptyAssignment = (scope: string): ManagerAssignment => ({
  scope_key: scope,
  ownership: 'unknown',
  assigned_to: '',
  team: '',
  plan_label: '',
  revision: 0,
  updated_at: '',
});

export function ManagerAccountsPanel({ accounts, now, onRegister }: Props) {
  const { t, i18n } = useTranslation();
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const [edit, setEdit] = useState<Edit>();
  const [busy, setBusy] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const reload = useCallback(async () => {
    setError('');
    setBusy(true);
    try {
      setAssignments(await nexus.listManagerAssignments());
      setLoaded(true);
    } catch (err) {
      setLoaded(false);
      setAssignments([]);
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

  const rows = useMemo(() => managerRows(accounts, assignments), [accounts, assignments]);
  const assigned = rows.filter((row) => row.assignment?.assigned_to).length;
  const visible = rows.filter(({ account, assignment }) =>
    (filter !== 'unassigned' || !assignment?.assigned_to) &&
    [account.display_name, account.provider, account.profile, assignment?.assigned_to, assignment?.team]
      .filter(Boolean)
      .join(' ')
      .toLocaleLowerCase()
      .includes(query.trim().toLocaleLowerCase()),
  );
  const formatter = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' });
  const formatDate = (value?: string) => {
    const parsed = value ? Date.parse(value) : NaN;
    return Number.isFinite(parsed) ? formatter.format(parsed) : '—';
  };

  const save = async () => {
    if (!edit || busy || !loaded) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await nexus.saveManagerAssignment(
        edit.account.provider,
        edit.account.profile,
        edit.assignment,
      );
      setAssignments((old) => [...old.filter((item) => item.scope_key !== result.scope_key), result]);
      setEdit(undefined);
      setMessage(t('usage.managerSaved'));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className={styles.root} aria-label={t('usage.managerTitle')}>
      <header className={styles.header}>
        <div>
          <h2>{t('usage.managerTitle')}</h2>
          <p>{t('usage.managerIntro')}</p>
        </div>
        <Button tone="brand" onClick={onRegister}>{t('usage.managerRegister')}</Button>
      </header>
      <div className={styles.summary}>
        <div><small>{t('usage.managerTotal')}</small><strong>{accounts.length}</strong></div>
        <div><small>{t('usage.managerAssigned')}</small><strong>{loaded ? assigned : '—'}</strong></div>
        <div><small>{t('usage.managerUnassigned')}</small><strong>{loaded ? accounts.length - assigned : '—'}</strong></div>
      </div>
      <p className={styles.note}>{t('usage.managerNotActivity')}</p>
      <div className={styles.toolbar}>
        <Input aria-label={t('usage.managerSearch')} placeholder={t('usage.managerSearch')} value={query} onChange={setQuery} />
        <Select aria-label={t('usage.managerAll')} value={filter} onChange={setFilter} options={[
          {value:'all',label:t('usage.managerAll')},
          {value:'unassigned',label:t('usage.managerUnallocatedFilter')},
        ]} />
        <Button disabled={busy} onClick={() => void reload()}>{t('usage.managerReload')}</Button>
      </div>
      {error ? <p role="alert" className="nx-inline-error">{error}</p> : null}
      {message ? <p role="status">{message}</p> : null}
      {edit ? (
        <form className={styles.editor} onSubmit={(event) => {event.preventDefault(); void save();}}>
          <strong>{edit.account.display_name || edit.account.profile}</strong>
          <div className={styles.fields}>
            <label>{t('usage.managerPerson')}<Input value={edit.assignment.assigned_to} maxLength={120} onChange={(value) => setEdit({...edit, assignment:{...edit.assignment, assigned_to:value}})} /></label>
            <label>{t('usage.managerTeam')}<Input value={edit.assignment.team} maxLength={120} onChange={(value) => setEdit({...edit, assignment:{...edit.assignment, team:value}})} /></label>
            <label>{t('usage.managerPlan')}<Input value={edit.assignment.plan_label} maxLength={120} onChange={(value) => setEdit({...edit, assignment:{...edit.assignment, plan_label:value}})} /></label>
            <label>{t('usage.managerOwnership')}<Select value={edit.assignment.ownership} onChange={(value) => {
              if (value === 'company' || value === 'personal' || value === 'unknown') setEdit({...edit, assignment:{...edit.assignment, ownership:value}});
            }} options={[
              {value:'unknown',label:t('usage.managerUnspecified')},
              {value:'company',label:t('usage.managerCompany')},
              {value:'personal',label:t('usage.managerPersonal')},
            ]} /></label>
          </div>
          <div className={styles.toolbar}>
            <Button type="submit" tone="brand" disabled={busy || !loaded}>{t('usage.managerSave')}</Button>
            <Button disabled={busy} onClick={() => setEdit(undefined)}>{t('usage.managerCancel')}</Button>
          </div>
        </form>
      ) : null}
      <div className={styles.tableWrap}>
        <table className={styles.table}>
          <thead><tr>
            <th scope="col">{t('usage.managerAccount')}</th>
            <th scope="col">{t('usage.managerPerson')}</th>
            <th scope="col">{t('usage.managerQuota')}</th>
            <th scope="col">{t('usage.managerUpdated')}</th>
            <th scope="col">{t('usage.managerEdit')}</th>
          </tr></thead>
          <tbody>
            {visible.map(({account,scope,assignment}) => {
              const windows = managerWindows(account, now);
              const canEdit = loaded && !!scope && account.authenticated;
              return <tr key={account.id}>
                <td><strong>{account.display_name || account.profile}</strong><small>{account.provider} · {assignment?.plan_label || account.quota_view?.plan || '—'}</small></td>
                <td><strong>{loaded ? assignment?.assigned_to || t('usage.managerUnassigned') : '—'}</strong>
                  {assignment?.team ? <small>{assignment.team}</small> : null}
                  {assignment?.ownership === 'company' ? <Badge tone="info">{t('usage.managerCompany')}</Badge> : assignment?.ownership === 'personal' ? <Badge>{t('usage.managerPersonal')}</Badge> : null}
                  {!account.authenticated && assignment ? <small>{t('usage.managerUnknown')}</small> : null}
                </td>
                <td>{windows.length ? windows.map((window) => <div className={styles.window} key={window.key}>
                  <small>{window.label}</small><Progress value={window.remaining} label={`${Math.round(window.remaining)}%`} />
                  {window.reset !== undefined ? <small>{formatter.format(window.reset)}</small> : null}
                </div>) : <small>{t('usage.managerMissingQuota')}</small>}</td>
                <td>{formatDate(account.quota_view?.fetched_at)}</td>
                <td><Button size="sm" disabled={!canEdit || busy} title={!canEdit ? t('usage.managerIdentity') : undefined} onClick={() => {
                  if (scope) {setEdit({account,assignment:assignment || emptyAssignment(scope)});setMessage('');}
                }}>{t('usage.managerEdit')}</Button></td>
              </tr>;
            })}
          </tbody>
        </table>
        {!visible.length ? <p className={styles.note}>{t('usage.managerEmpty')}</p> : null}
      </div>
    </section>
  );
}
