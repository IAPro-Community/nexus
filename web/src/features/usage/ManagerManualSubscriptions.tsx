import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Input, Select } from '../../design-system';
import { NexusAPIError, nexus } from '../../nexus/api';
import type { ManagerAssignment, ManagerManualSubscription } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import { asArray } from '../../lib/safeArray';
import { managerScope } from './managerAccountsModel';
import {
  formatMonthlyCost,
  parseMonthlyCost,
  renewalState,
  subscriptionCurrencies,
} from './managerReportModel';
import styles from './ManagerReportsPanel.module.scss';

type Props = { accounts: ManagerProviderResource[]; onBack?: () => void };
const empty = (): ManagerManualSubscription => ({
  id: '',
  name: '',
  provider: '',
  assigned_to: '',
  team: '',
  plan_label: '',
  ownership: 'unknown',
  subscription: { monthly_cost_minor: null, currency: '', renewal_date: '' },
  archived: false,
  linked_scope: '',
  revision: 0,
  updated_at: '',
});

// A 409 means another manager stored a newer revision of the declaration or of
// the verified account. The response carries no fresh state, so the panel has
// to reload instead of retrying the rejected write.
const isConflict = (error: unknown) => error instanceof NexusAPIError && error.status === 409;

export function ManagerManualSubscriptions({ accounts, onBack }: Props) {
  const { t, i18n } = useTranslation();
  const [rows, setRows] = useState<ManagerManualSubscription[]>([]);
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [draft, setDraft] = useState<ManagerManualSubscription>();
  const [cost, setCost] = useState('');
  const [currency, setCurrency] = useState('BRL');
  const [targets, setTargets] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  // Both lists travel together: a link writes the declaration and the account,
  // so showing one without the other would misreport who owns the price.
  const load = useCallback(async () => {
    const [subscriptions, allocations] = await Promise.all([
      nexus.listManualSubscriptions(),
      nexus.listManagerAssignments(),
    ]);
    const nextRows = asArray<ManagerManualSubscription>(subscriptions);
    setRows(nextRows);
    setAssignments(asArray<ManagerAssignment>(allocations));
    setError('');
    return nextRows;
  }, []);
  const reload = useCallback(async () => {
    try {
      await load();
    } catch {
      setError(t('usage.managerManualLoadError'));
    }
  }, [load, t]);
  useEffect(() => {
    void reload();
  }, [reload]);
  const edit = (row: ManagerManualSubscription) => {
    setDraft(row);
    setCost(
      row.subscription.monthly_cost_minor == null
        ? ''
        : (row.subscription.monthly_cost_minor / 100).toFixed(2),
    );
    setCurrency(row.subscription.currency || 'BRL');
    setError('');
  };
  // A rejected write keeps the stored record. Reload it so the next attempt
  // targets the current revision, and drop a draft whose revision is gone.
  const recover = async (message: string) => {
    try {
      const fresh = await load();
      setTargets({});
      setDraft((current) =>
        current && fresh.some((row) => row.id === current.id && row.revision === current.revision)
          ? current
          : undefined,
      );
    } catch {
      // The reload failed; keep the draft so the operator can retry.
    }
    // load() clears stale errors, so the recovery notice comes after it.
    setError(message);
  };
  const save = async (row: ManagerManualSubscription) => {
    setBusy(true);
    setError('');
    try {
      await nexus.saveManualSubscription(row);
    } catch (err) {
      if (isConflict(err)) await recover(t('usage.managerManualSaveError'));
      else setError(t('usage.managerManualSaveError'));
      setBusy(false);
      return;
    }
    setDraft(undefined);
    // The write committed; a failed reload must not read as a failed save.
    await reload();
    setBusy(false);
  };
  const amount = parseMonthlyCost(cost);
  const eligible = asArray<ManagerProviderResource>(accounts).filter(
    (account) => account.authenticated && managerScope(account),
  );
  const link = async (row: ManagerManualSubscription) => {
    const target = targets[row.id] ?? '';
    const account = eligible.find((candidate) => candidate.id === target);
    const scope = account && managerScope(account);
    if (!account || !account.authenticated || !scope) return;
    setBusy(true);
    setError('');
    try {
      await nexus.linkManualSubscription({
        id: row.id,
        revision: row.revision,
        provider: account.provider,
        profile: account.profile,
        scope_key: scope,
        assignment_revision: assignments.find((a) => a.scope_key === scope)?.revision ?? 0,
      });
    } catch (err) {
      // A plain failure keeps the target selected for a retry; a conflict
      // reloads the state and clears the selection first.
      if (isConflict(err)) await recover(t('usage.managerManualLinkError'));
      else setError(t('usage.managerManualLinkError'));
      setBusy(false);
      return;
    }
    setTargets((current) => ({ ...current, [row.id]: '' }));
    await reload();
    setBusy(false);
  };
  return (
    <section className={styles.root} aria-label={t('usage.managerManualTitle')}>
      <header className={styles.header}>
        <h2>{t('usage.managerManualTitle')}</h2>
        {onBack ? <Button onClick={onBack}>{t('usage.managerInventory')}</Button> : null}
      </header>
      <p className={styles.note}>{t('usage.managerManualNote')}</p>
      {error ? <p role="alert">{error}</p> : null}
      {!draft ? (
        <Button onClick={() => edit(empty())}>{t('usage.managerManualAdd')}</Button>
      ) : (
        <form
          className={styles.account}
          onSubmit={(event) => {
            event.preventDefault();
            if (!draft.name.trim() || amount === undefined) return;
            void save({
              ...draft,
              subscription: {
                monthly_cost_minor: amount,
                currency: amount == null ? '' : currency,
                renewal_date: draft.subscription.renewal_date,
              },
            });
          }}
        >
          <label>
            {t('usage.managerManualName')}
            <Input
              name="manager-subscription-name"
              value={draft.name}
              maxLength={120}
              onChange={(name) => setDraft({ ...draft, name })}
            />
          </label>
          <label>
            {t('usage.managerProvider')}
            <Input
              name="manager-subscription-provider"
              value={draft.provider}
              maxLength={120}
              onChange={(provider) => setDraft({ ...draft, provider })}
            />
          </label>
          <label>
            {t('usage.managerPerson')}
            <Input
              name="manager-subscription-person"
              value={draft.assigned_to}
              maxLength={120}
              onChange={(assigned_to) => setDraft({ ...draft, assigned_to })}
            />
          </label>
          <label>
            {t('usage.managerTeam')}
            <Input
              name="manager-subscription-team"
              value={draft.team}
              maxLength={120}
              onChange={(team) => setDraft({ ...draft, team })}
            />
          </label>
          <label>
            {t('usage.managerPlan')}
            <Input
              name="manager-subscription-plan"
              value={draft.plan_label}
              maxLength={120}
              onChange={(plan_label) => setDraft({ ...draft, plan_label })}
            />
          </label>
          <label>
            {t('usage.managerOwnership')}
            <Select
              name="manager-subscription-ownership"
              value={draft.ownership}
              onChange={(ownership) => {
                if (ownership === 'company' || ownership === 'personal' || ownership === 'unknown')
                  setDraft({ ...draft, ownership });
              }}
              options={[
                { value: 'unknown', label: t('usage.managerUnspecified') },
                { value: 'company', label: t('usage.managerCompany') },
                { value: 'personal', label: t('usage.managerPersonal') },
              ]}
            />
          </label>
          <label>
            {t('usage.managerMonthlyCost')}
            <Input
              name="manager-subscription-cost"
              inputMode="decimal"
              value={cost}
              onChange={setCost}
            />
          </label>
          <label>
            {t('usage.managerCurrency')}
            <Select
              name="manager-subscription-currency"
              value={currency}
              onChange={setCurrency}
              options={subscriptionCurrencies.map((c) => ({ value: c, label: c }))}
            />
          </label>
          <label>
            {t('usage.managerRenewal')}
            <Input
              name="manager-subscription-renewal"
              type="date"
              value={draft.subscription.renewal_date}
              onChange={(renewal_date) =>
                setDraft({ ...draft, subscription: { ...draft.subscription, renewal_date } })
              }
            />
          </label>
          <div className={styles.toolbar}>
            <Button type="submit" disabled={busy || !draft.name.trim() || amount === undefined}>
              {t('usage.managerSave')}
            </Button>
            <Button disabled={busy} onClick={() => setDraft(undefined)}>
              {t('usage.managerCancel')}
            </Button>
          </div>
        </form>
      )}
      {rows.length === 0 ? <p>{t('usage.managerManualEmpty')}</p> : null}
      {rows.map((row) => (
        <article className={styles.account} key={row.id}>
          <strong>{row.name}</strong>
          <span>
            {row.provider || '—'} · {row.plan_label || '—'} ·{' '}
            {formatMonthlyCost(row.subscription, i18n.language) || '—'}
          </span>
          <span>
            {row.linked_scope
              ? t('usage.managerManualLinked')
              : row.archived
                ? t('usage.managerManualArchived')
                : t('usage.managerManualActive')}
          </span>
          {row.subscription.renewal_date ? (
            <span>
              {t('usage.managerRenewal')}: {row.subscription.renewal_date} ·{' '}
              {t('usage.renewalState.' + renewalState(row.subscription.renewal_date, new Date()))}
            </span>
          ) : null}
          {!row.linked_scope ? (
            <div className={styles.toolbar}>
              <Button disabled={busy} onClick={() => edit(row)}>
                {t('usage.managerManualEdit')}
              </Button>
              <Button
                disabled={busy}
                onClick={() => void save({ ...row, archived: !row.archived })}
              >
                {row.archived ? t('usage.managerManualRestore') : t('usage.managerManualArchive')}
              </Button>
            </div>
          ) : null}
          {!row.linked_scope && !row.archived ? (
            <div className={styles.toolbar}>
              <Select
                aria-label={t('usage.managerManualLinkTarget')}
                value={targets[row.id] ?? ''}
                onChange={(value) => setTargets((current) => ({ ...current, [row.id]: value }))}
                options={[
                  { value: '', label: t('usage.managerManualLinkTarget') },
                  ...eligible.map((account) => ({
                    value: account.id,
                    label: account.display_name || account.profile,
                  })),
                ]}
              />
              <Button disabled={busy || !targets[row.id]} onClick={() => void link(row)}>
                {t('usage.managerManualLink')}
              </Button>
            </div>
          ) : null}
        </article>
      ))}
    </section>
  );
}
