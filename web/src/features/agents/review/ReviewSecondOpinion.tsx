import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Select } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus, type WorkspaceChatRunView, type WorkspaceChatTurn } from '../../../nexus/api';
import type { Agent } from '../../../types';
import styles from './ReviewPanel.module.scss';

const POLL_MS = 2000;
const running = (status: string) => status === 'QUEUED' || status === 'RUNNING';

/**
 * Asks an agent other than the author what it thinks of the changes. It only
 * reads: nothing it says changes the project or reaches the author by itself.
 */
export const ReviewSecondOpinion: React.FC<{
  projectId: string;
  worktree: string;
  authorId?: string;
  /** Who the request is going to; suggested last, as the point is another view. */
  receiverId?: string;
  agents: Agent[];
  /** What is written in the request box, if anything. */
  question: string;
}> = ({ projectId, worktree, authorId, receiverId, agents, question }) => {
  const { t } = useTranslation();
  const others = agents.filter((agent) => agent.id !== authorId);
  const [chosen, setChosen] = useState('');
  const [run, setRun] = useState<WorkspaceChatRunView | null>(null);
  const [answer, setAnswer] = useState('');
  const [error, setError] = useState('');
  const [asking, setAsking] = useState(false);
  const target =
    others.find((agent) => agent.id === chosen) ??
    others.find((agent) => agent.id !== receiverId) ??
    others[0];
  const busy = asking || (!!run && running(run.status));

  const text = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

  /** Shows a consultation as it stands, fetching what a finished one said. */
  const settle = useCallback(
    async (next: WorkspaceChatRunView, current: () => boolean) => {
      if (next.status === 'COMPLETED') {
        const turns = asArray<WorkspaceChatTurn>(
          await nexus.listWorkspaceChatTurns(projectId, next.session_id),
        );
        if (!current()) return;
        setAnswer(turns.filter((turn) => turn.role === 'ASSISTANT').pop()?.content ?? '');
      } else if (next.status === 'FAILED') {
        setError(next.error || t('review.secondOpinion.failed'));
      }
      setRun(next);
    },
    [projectId, t],
  );

  useEffect(() => {
    if (!run || !running(run.status)) return;
    let current = true;
    const timer = window.setTimeout(async () => {
      try {
        const next = await nexus.getWorkspaceChatRun(projectId, run.session_id, run.id);
        if (!current) return;
        await settle(next, () => current);
      } catch {
        // The answer is still being written: ask again.
        if (current) setRun({ ...run });
      }
    }, POLL_MS);
    return () => {
      current = false;
      window.clearTimeout(timer);
    };
  }, [projectId, run, settle]);

  if (!target) return <p className={styles.hint}>{t('review.secondOpinion.noOther')}</p>;

  const ask = async () => {
    setAsking(true);
    setError('');
    setAnswer('');
    try {
      const next = await nexus.consultAgent(projectId, {
        requester_agent_id: authorId ?? '',
        target_agent_id: target.id,
        question,
        worktree,
        title: t('review.secondOpinion.conversation', { name: target.name }),
      });
      await settle(next, () => true);
    } catch (reason) {
      setError(text(reason));
    } finally {
      setAsking(false);
    }
  };

  const cancel = async () => {
    if (!run) return;
    try {
      setRun(await nexus.cancelWorkspaceChatRun(projectId, run.session_id, run.id));
    } catch (reason) {
      setError(text(reason));
    }
  };

  return (
    <section className={styles.section} aria-label={t('review.secondOpinion.title')}>
      <p className={styles.hint}>{t('review.secondOpinion.note')}</p>
      <div className={styles.row}>
        <Select
          aria-label={t('review.secondOpinion.who')}
          value={target.id}
          onChange={setChosen}
          options={others.map((agent) => ({ value: agent.id, label: agent.name }))}
        />
        <Button size="sm" disabled={busy} onClick={() => void ask()}>
          {t('review.secondOpinion.ask')}
        </Button>
        {run && running(run.status) ? (
          <Button size="sm" tone="ghost" onClick={() => void cancel()}>
            {t('review.secondOpinion.cancel')}
          </Button>
        ) : null}
      </div>
      {busy ? (
        <p className={styles.hint} role="status">
          {t('review.secondOpinion.waiting')}
        </p>
      ) : null}
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      {answer ? <pre className={styles.answer}>{answer}</pre> : null}
    </section>
  );
};
