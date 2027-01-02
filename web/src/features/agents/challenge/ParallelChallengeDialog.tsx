import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, InlineAlert, Input } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import { canManuallySelectResourceAccount } from '../../../nexus/resourceSelectionModel';
import type { ProviderAccount } from '../../../types';
import { startChallenge } from './startChallenge';
import styles from './ParallelChallenge.module.scss';

const MAX_PARTICIPANTS = 4;

/** Writes the specification once and picks who works on it. */
export function ParallelChallengeDialog({
  open,
  projectId,
  onClose,
  onStarted,
}: {
  open: boolean;
  projectId: string;
  onClose: () => void;
  onStarted: (groupId: string, failed: string[]) => void;
}) {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<ProviderAccount[]>([]);
  const [chosen, setChosen] = useState<string[]>([]);
  const [name, setName] = useState('');
  const [specification, setSpecification] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const fail = (reason: unknown) =>
    setError(reason instanceof Error ? reason.message : String(reason));

  useEffect(() => {
    if (!open) return;
    nexus
      .listResources()
      .then((result) =>
        setAccounts(
          asArray<ProviderAccount>(result.accounts).filter((account) =>
            canManuallySelectResourceAccount(account),
          ),
        ),
      )
      .catch(fail);
  }, [open]);

  const picked = accounts.filter((account) => chosen.includes(account.id));
  const ready = picked.length >= 2 && specification.trim() !== '' && !busy;

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!ready) return;
    setBusy(true);
    setError('');
    try {
      const result = await startChallenge({
        projectId,
        name: name.trim() || t('challenge.defaultName'),
        specification: specification.trim(),
        accounts: picked,
      });
      setSpecification('');
      setChosen([]);
      onStarted(result.groupId, result.failed);
    } catch (reason) {
      fail(reason);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog open={open} onClose={onClose} title={t('challenge.title')}>
      <form className="nx-form-stack" onSubmit={(event) => void submit(event)}>
        <p className={styles.note}>{t('challenge.intro')}</p>
        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        <label>
          {t('challenge.name')}
          <Input
            value={name}
            onChange={setName}
            maxLength={60}
            placeholder={t('challenge.defaultName')}
          />
        </label>
        <label>
          {t('challenge.specification')}
          <textarea
            className={styles.specificationInput}
            value={specification}
            onChange={(event) => setSpecification(event.target.value)}
            maxLength={8000}
            rows={5}
          />
        </label>
        <fieldset className={styles.accounts}>
          <legend>{t('challenge.accounts', { max: MAX_PARTICIPANTS })}</legend>
          {accounts.map((account) => (
            <label key={account.id} className={styles.account}>
              <input
                type="checkbox"
                checked={chosen.includes(account.id)}
                disabled={!chosen.includes(account.id) && chosen.length >= MAX_PARTICIPANTS}
                onChange={(event) =>
                  setChosen((current) =>
                    event.target.checked
                      ? [...current, account.id]
                      : current.filter((id) => id !== account.id),
                  )
                }
              />
              <span>
                {account.provider} · {account.profile}
              </span>
            </label>
          ))}
          {accounts.length < 2 ? <p className={styles.note}>{t('challenge.needTwo')}</p> : null}
        </fieldset>
        <Button type="submit" tone="brand" disabled={!ready}>
          {busy
            ? t('challenge.starting')
            : t('challenge.start', picked.length ? { count: picked.length } : undefined)}
        </Button>
      </form>
    </Dialog>
  );
}
