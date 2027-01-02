import React, { useEffect, useRef, useState } from 'react';
import { Send, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { NexusRequestError } from '../../api';
import { Button, InlineAlert, Select } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { Agent, GitDiffResult } from '../../types';
import { appendDictation } from '../voice/appendDictation';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';
import { buildDiffCommentPrompt } from './diffCommentPrompt';
import {
  clearDiffAskDraftIfMatches,
  diffAskDraftKey,
  loadDiffAskDrafts,
  newRequestId,
  saveDiffAskDraft,
  type DiffAskDraft,
} from './diffAskDrafts';
import styles from './PhoneDiffReview.module.scss';

// The server already saw this ID and cannot say the text arrived.
const UNCONFIRMED = ['DELIVERY_UNKNOWN', 'REQUEST_ID_REUSED'];

/** Asks an agent to change something in the file being read. */
export const PhoneDiffAsk: React.FC<{
  diff: GitDiffResult;
  /** Project and folder the drafts belong to. */
  scope: string;
  /** False, after showing the newer one, when the diff being read is outdated. */
  stillCurrent: () => Promise<boolean>;
  file?: string;
  agents: Agent[];
  agentId?: string;
  onSent: (agent: Agent) => void;
}> = ({ diff, scope, stillCurrent, file, agents, agentId, onSent }) => {
  const { t } = useTranslation();
  const [target, setTarget] = useState<string>();
  const [drafts, setDrafts] = useState(loadDiffAskDrafts);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const mounted = useRef(false);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);
  const agent = agents.find((entry) => entry.id === (target ?? agentId));
  const draftKey = diffAskDraftKey(scope, agent?.id ?? '', file);
  const comment = drafts[draftKey]?.comment ?? '';
  if (agents.length === 0) return null;

  const keep = (key: string, draft: DiffAskDraft | undefined) => {
    saveDiffAskDraft(key, draft);
    setDrafts((current) => {
      const next = { ...current };
      if (draft) next[key] = draft;
      else delete next[key];
      return next;
    });
  };

  const send = async () => {
    const draft = drafts[draftKey];
    if (!agent || !draft?.comment.trim() || sending) return;
    setSending(true);
    setError('');
    try {
      if (!(await stillCurrent())) {
        if (mounted.current) setError(t('mobile.review.diffChanged'));
        return;
      }
      if (!mounted.current) return;
      await nexus.askAgent(
        agent.id,
        buildDiffCommentPrompt(diff, draft.comment, file),
        true,
        undefined,
        undefined,
        draft.requestId,
      );
      clearDiffAskDraftIfMatches(draftKey, draft.requestId);
      if (!mounted.current) return;
      setDrafts((current) => {
        if (current[draftKey]?.requestId !== draft.requestId) return current;
        const next = { ...current };
        delete next[draftKey];
        return next;
      });
      toast.success(t('agents.diffDialog.sentToast', { name: agent.name }));
      onSent(agent);
    } catch (reason) {
      if (!mounted.current) return;
      if (reason instanceof NexusRequestError && UNCONFIRMED.includes(reason.code ?? ''))
        setError(t('mobile.review.unconfirmed'));
      else if (reason instanceof NexusRequestError && reason.status >= 400 && reason.status < 500)
        setError(t('mobile.review.rejected'));
      else setError(t('mobile.review.noAnswer'));
    } finally {
      if (mounted.current) setSending(false);
    }
  };

  // A changed text is a new request.
  const write = (value: string) => {
    keep(
      draftKey,
      value ? { comment: value, requestId: newRequestId(), savedAt: Date.now() } : undefined,
    );
    setError('');
  };

  const saved = Boolean(drafts[draftKey]);

  return (
    <details className={styles.ask}>
      <summary>{t(file ? 'mobile.review.askFile' : 'mobile.review.ask')}</summary>
      <Select
        value={agent?.id ?? ''}
        disabled={sending}
        onChange={(value) => {
          setTarget(value);
          setError('');
        }}
        placeholder={t('mobile.review.chooseAgent')}
        aria-label={t('agents.diffDialog.agentLabel')}
        options={agents.map((entry) => ({ value: entry.id, label: entry.name }))}
      />
      <textarea
        rows={3}
        value={comment}
        aria-label={t('agents.diffDialog.commentLabel')}
        placeholder={t('mobile.review.askPlaceholder')}
        disabled={!agent || sending}
        onChange={(event) => write(event.target.value)}
      />
      <VoiceCaptureButton
        context="field"
        showLabel
        sessionKey={draftKey}
        disabled={!agent || sending}
        onTranscript={(said) => write(appendDictation(comment, said))}
      />
      {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
      <Button
        tone="brand"
        disabled={!agent || !comment.trim() || sending}
        onClick={() => void send()}
      >
        <Send size={16} aria-hidden="true" /> {t('agents.diffDialog.sendToAgent')}
      </Button>
      {saved ? (
        <>
          <p className={styles.note} role="status">
            {t('mobile.review.draftNote')}
          </p>
          <Button
            disabled={sending}
            onClick={() => {
              keep(draftKey, undefined);
              setError('');
            }}
          >
            <Trash2 size={16} aria-hidden="true" /> {t('mobile.review.eraseDraft')}
          </Button>
        </>
      ) : null}
    </details>
  );
};
