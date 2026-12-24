import React, { useState } from 'react';
import { Send } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, InlineAlert, Select } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { Agent, GitDiffResult } from '../../types';
import { buildDiffCommentPrompt } from './diffCommentPrompt';
import styles from './PhoneDiffReview.module.scss';

/** Asks an agent to change something in the file being read. */
export const PhoneDiffAsk: React.FC<{
  diff: GitDiffResult;
  file?: string;
  agents: Agent[];
  agentId?: string;
  onSent: (agent: Agent) => void;
}> = ({ diff, file, agents, agentId, onSent }) => {
  const { t } = useTranslation();
  const [target, setTarget] = useState(
    () => (agents.find((agent) => agent.id === agentId) ?? agents[0])?.id ?? '',
  );
  const [comment, setComment] = useState('');
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const agent = agents.find((entry) => entry.id === target);
  if (agents.length === 0) return null;

  const send = async () => {
    if (!agent || !comment.trim() || sending) return;
    setSending(true);
    setError('');
    try {
      await nexus.askAgent(agent.id, buildDiffCommentPrompt(diff, comment, file), true);
      toast.success(t('agents.diffDialog.sentToast', { name: agent.name }));
      setComment('');
      onSent(agent);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setSending(false);
    }
  };

  return (
    <details className={styles.ask}>
      <summary>{t('mobile.review.ask')}</summary>
      <Select
        value={target}
        onChange={setTarget}
        aria-label={t('agents.diffDialog.agentLabel')}
        options={agents.map((entry) => ({ value: entry.id, label: entry.name }))}
      />
      <textarea
        rows={3}
        value={comment}
        aria-label={t('agents.diffDialog.commentLabel')}
        placeholder={t('mobile.review.askPlaceholder')}
        onChange={(event) => setComment(event.target.value)}
      />
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      <Button tone="brand" disabled={!comment.trim() || sending} onClick={() => void send()}>
        <Send size={16} aria-hidden="true" /> {t('agents.diffDialog.sendToAgent')}
      </Button>
    </details>
  );
};
