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
import { ReviewNotes } from './ReviewNotes';
import { useLastAgentInFolder } from './useLastAgentInFolder';

/** Leading file references, such as `@src/app.ts:12 `. */
const MARKS = /^(@\S+\s*)+/;
const hasText = (comment: string) => comment.replace(MARKS, '').trim() !== '';

/** A line chosen in the diff; `at` tells one choice from the next. */
export interface PickedLine {
  path: string;
  line: number;
  at: number;
}

/** Every reference to this file, with or without a line. */
const marksOf = (path: string) =>
  new RegExp(`@${path.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}(:\\d+)?(\\s+|$)`, 'g');

/** Sends a request about the changes to an agent. It alters nothing by itself. */
export const ReviewAsk: React.FC<{
  diff: GitDiffResult | null;
  agents: Agent[];
  selectedFile: string;
  /** Folder under review, used to suggest who made the change. */
  folder: string;
  pickedLine?: PickedLine;
  onSent?: (agent: Agent) => void;
}> = ({ diff, agents, selectedFile, folder, pickedLine, onSent }) => {
  const { t } = useTranslation();
  const [agentId, setAgentId] = useState('');
  const [comment, setComment] = useState('');
  const [notes, setNotes] = useState<string[]>([]);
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
    setComment((current) => {
      if (!hasText(current)) return mark;
      return current.includes(mark.trim()) ? current : `${mark}${current}`;
    });
  }, [selectedFile]);

  useEffect(() => {
    if (!pickedLine) return;
    const { path, line } = pickedLine;
    setComment((current) => `@${path}:${line} ${current.replace(marksOf(path), '')}`);
  }, [pickedLine]);

  if (!target) return <p className={styles.hint}>{t('review.noAgents')}</p>;

  // A note keeps the file it was written about.
  const named = () =>
    MARKS.test(comment) || !selectedFile ? comment.trim() : `@${selectedFile} ${comment.trim()}`;
  const total = notes.length + (hasText(comment) ? 1 : 0);

  const addNote = () => {
    setNotes((current) => [...current, named()]);
    setComment('');
  };

  const send = async () => {
    if (!diff) return;
    setSending(true);
    setError('');
    try {
      const all = hasText(comment) ? [...notes, named()] : notes;
      const prompt = notes.length
        ? buildDiffCommentPrompt(
            diff,
            all.map((note, index) => `${index + 1}. ${note}`).join('\n\n'),
          )
        : buildDiffCommentPrompt(diff, comment, selectedFile || undefined);
      await nexus.askAgent(target.id, prompt, true);
      toast.success(t('agents.diffDialog.sentToast', { name: target.name }));
      setComment('');
      setNotes([]);
      onSent?.(target);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setSending(false);
    }
  };

  return (
    <div className={styles.section}>
      <ReviewNotes
        notes={notes}
        disabled={sending}
        onRemove={(index) => setNotes((current) => current.filter((_, i) => i !== index))}
      />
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
        <Button size="sm" disabled={sending || !hasText(comment)} onClick={addNote}>
          {t('agents.diffDialog.addNote')}
        </Button>
        <Button
          size="sm"
          tone="brand"
          disabled={sending || total === 0 || !diff}
          onClick={() => void send()}
        >
          <Send size={13} aria-hidden="true" />{' '}
          {notes.length
            ? t('agents.diffDialog.sendNotes', { count: total })
            : t('agents.diffDialog.sendToAgent')}
        </Button>
      </div>
    </div>
  );
};
