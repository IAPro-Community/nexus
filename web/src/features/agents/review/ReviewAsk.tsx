import React, { useEffect, useState } from 'react';
import { Send } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, InlineAlert, Select } from '../../../design-system';
import { nexus } from '../../../nexus/api';
import type { Agent, GitDiffResult } from '../../../types';
import { buildDiffCommentPrompt } from '../diffCommentPrompt';
import { appendDictation } from '../../voice/appendDictation';
import { VoiceCaptureButton } from '../../voice/VoiceCaptureButton';
import styles from './ReviewPanel.module.scss';
import { useLastAgentInFolder } from './useLastAgentInFolder';

/** Sends a request about the changes to an agent. It alters nothing by itself. */
export const ReviewAsk: React.FC<{
  diff: GitDiffResult | null;
  agents: Agent[];
  selectedFile: string;
  /** Folder under review, used to suggest who made the change. */
  folder: string;
  onSent?: (agent: Agent) => void;
}> = ({ diff, agents, selectedFile, folder, onSent }) => {
  const { t } = useTranslation();
  const [agentId, setAgentId] = useState('');
  const [comment, setComment] = useState('');
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const author = useLastAgentInFolder(folder);
  const target =
    agents.find((agent) => agent.id === agentId) ??
    agents.find((agent) => agent.id === author) ??
    agents[0];

  useEffect(() => {
    if (!selectedFile) return;
    const mark = `@${selectedFile} `;
    setComment((current) => (current.includes(mark) ? current : `${mark}${current}`));
  }, [selectedFile]);

  if (!target) return <p className={styles.hint}>{t('review.noAgents')}</p>;

  const send = async () => {
    if (!diff) return;
    setSending(true);
    setError('');
    try {
      const prompt = buildDiffCommentPrompt(diff, comment, selectedFile || undefined);
      await nexus.askAgent(target.id, prompt, true);
      toast.success(t('agents.diffDialog.sentToast', { name: target.name }));
      setComment('');
      onSent?.(target);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setSending(false);
    }
  };

  return (
    <div className={styles.section}>
      <textarea
        className={styles.comment}
        aria-label={t('agents.diffDialog.commentLabel')}
        placeholder={t('agents.diffDialog.commentPlaceholder')}
        value={comment}
        onChange={(event) => setComment(event.currentTarget.value)}
      />
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      <div className={styles.row}>
        <Select
          aria-label={t('agents.diffDialog.agentLabel')}
          value={target.id}
          onChange={setAgentId}
          options={agents.map((agent) => ({ value: agent.id, label: agent.name }))}
        />
        <VoiceCaptureButton
          context="field"
          sessionKey={folder}
          disabled={sending}
          onTranscript={(said) => setComment((current) => appendDictation(current, said))}
        />
        <Button
          size="sm"
          tone="brand"
          disabled={sending || !comment.trim() || !diff}
          onClick={() => void send()}
        >
          <Send size={13} aria-hidden="true" /> {t('agents.diffDialog.sendToAgent')}
        </Button>
      </div>
    </div>
  );
};
