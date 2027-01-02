import React, { useEffect, useState } from 'react';
import { Send } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, InlineAlert, Select } from '../../../design-system';
import { nexus } from '../../../nexus/api';
import type { Agent, GitDiffFile, GitDiffResult } from '../../../types';
import { asArray } from '../../../lib/safeArray';
import { buildDiffCommentPrompt } from '../diffCommentPrompt';
import { appendDictation } from '../../voice/appendDictation';
import { VoiceCaptureButton } from '../../voice/VoiceCaptureButton';
import styles from './ReviewPanel.module.scss';
import { splitMarks } from './reviewMarks';
import { ReviewNotes } from './ReviewNotes';
import { ReviewSecondOpinion } from './ReviewSecondOpinion';
import { useLastAgentInFolder } from './useLastAgentInFolder';

/** A line chosen in the diff; `at` tells one choice from the next. */
export interface PickedLine {
  path: string;
  line: number;
  at: number;
}

/** Sends a request about the changes to an agent. It alters nothing by itself. */
export const ReviewAsk: React.FC<{
  diff: GitDiffResult | null;
  agents: Agent[];
  selectedFile: string;
  /** Folder under review, used to suggest who made the change. */
  folder: string;
  pickedLine?: PickedLine;
  /** Notes waiting to be sent; kept by the caller, who knows the folder. */
  notes: string[];
  onNotes: (update: (current: string[]) => string[]) => void;
  onSent?: (agent: Agent) => void;
  /** Where a second opinion can be asked about these changes. */
  consult?: { projectId: string; worktree: string };
}> = ({ diff, agents, selectedFile, folder, pickedLine, notes, onNotes, onSent, consult }) => {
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

  const files = asArray<GitDiffFile>(diff?.files);
  const known = files.map((file) => file.path).join('\n');

  // Clicking a file refers the text to it, unless it already says which file it is about.
  useEffect(() => {
    if (!selectedFile) return;
    setComment((current) => {
      const { marks, text } = splitMarks(current, known.split('\n'));
      if (!text.trim()) return `@${selectedFile} `;
      return marks.length ? current : `@${selectedFile} ${current}`;
    });
  }, [selectedFile, known]);

  useEffect(() => {
    if (!pickedLine) return;
    const { path, line } = pickedLine;
    setComment((current) => {
      const { marks, text } = splitMarks(current, known.split('\n'));
      const others = marks.filter((item) => item.path !== path).map((item) => `${item.mark} `);
      return `@${path}:${line} ${others.join('')}${text}`;
    });
    // A refreshed list of files must not pick the same line again.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pickedLine]);

  if (!target) return <p className={styles.hint}>{t('review.noAgents')}</p>;

  const { marks, text } = splitMarks(comment, known.split('\n'));
  const written = text.trim() !== '';
  // A note keeps the file it was written about.
  const named = () =>
    marks.length || !selectedFile ? comment.trim() : `@${selectedFile} ${comment.trim()}`;
  const total = notes.length + (written ? 1 : 0);

  const addNote = () => {
    onNotes((current) => [...current, named()]);
    setComment('');
  };

  const send = async () => {
    if (!diff) return;
    setSending(true);
    setError('');
    try {
      const all = written ? [...notes, named()] : notes;
      const prompt = notes.length
        ? buildDiffCommentPrompt(
            diff,
            all.map((note, index) => `${index + 1}. ${note}`).join('\n\n'),
          )
        : buildDiffCommentPrompt(diff, comment, selectedFile || undefined);
      await nexus.askAgent(target.id, prompt, true);
      toast.success(t('agents.diffDialog.sentToast', { name: target.name }));
      setComment('');
      onNotes(() => []);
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
        onRemove={(index) => onNotes((current) => current.filter((_, i) => i !== index))}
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
        <Button size="sm" disabled={sending || !written} onClick={addNote}>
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
      {consult ? (
        <ReviewSecondOpinion
          {...consult}
          authorId={author}
          receiverId={target.id}
          agents={agents}
          question={comment.trim()}
        />
      ) : null}
    </div>
  );
};
