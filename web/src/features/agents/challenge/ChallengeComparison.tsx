import { useCallback, useEffect, useState } from 'react';
import { RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import type { ChallengeParticipant, ChallengeView } from '../../../types';
import styles from './ParallelChallenge.module.scss';

const REFRESH_MS = 10_000;
const STATES = ['working', 'blocked', 'idle', 'done', 'error', 'unknown'];

/** What each participant did, side by side. Nothing here merges or picks. */
export function ChallengeComparison({
  projectId,
  groupId,
}: {
  projectId: string;
  groupId: string;
}) {
  const { t, i18n } = useTranslation();
  const [view, setView] = useState<ChallengeView | null>(null);
  const [error, setError] = useState('');
  const money = new Intl.NumberFormat(i18n.language, { style: 'currency', currency: 'USD' });

  const load = useCallback(async () => {
    try {
      setView(await nexus.getChallengeComparison(projectId, groupId));
      setError('');
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    }
  }, [projectId, groupId]);

  useEffect(() => {
    void load();
    const timer = window.setInterval(() => void load(), REFRESH_MS);
    return () => window.clearInterval(timer);
  }, [load]);

  const cost = (item: ChallengeParticipant) => {
    if (typeof item.cost_microusd !== 'number') return t('challenge.unknownCost');
    const value = money.format(item.cost_microusd / 1_000_000);
    return item.cost_known ? value : t('challenge.partialCost', { value });
  };

  return (
    <div className={styles.comparison}>
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      {view ? <p className={styles.specification}>{view.specification}</p> : null}
      <div className={styles.tableScroll}>
        <table className={styles.table}>
          <thead>
            <tr>
              {['participant', 'state', 'changes', 'cost'].map((column) => (
                <th key={column} scope="col">
                  {t(`challenge.columns.${column}`)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {asArray<ChallengeParticipant>(view?.participants).map((item) => (
              <tr key={item.agent_id}>
                <th scope="row">
                  {item.name}
                  {item.account ? <span className={styles.account}>{item.account}</span> : null}
                  <span className={styles.folder} title={item.isolated ? item.folder : undefined}>
                    {item.isolated
                      ? item.folder?.split(/[\\/]/).filter(Boolean).pop()
                      : t('challenge.notIsolated')}
                  </span>
                </th>
                <td>
                  {t(`challenge.states.${STATES.includes(item.state) ? item.state : 'unknown'}`)}
                </td>
                <td>
                  {typeof item.files === 'number'
                    ? `${t('challenge.files', { count: item.files })} · +${item.additions} −${item.deletions}`
                    : t('challenge.notCompared')}
                </td>
                <td>{cost(item)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className={styles.note}>{t('challenge.noMerge')}</p>
      <Button size="sm" onClick={() => void load()}>
        <RefreshCw size={13} aria-hidden="true" /> {t('challenge.refresh')}
      </Button>
    </div>
  );
}
