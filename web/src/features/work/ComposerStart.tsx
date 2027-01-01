import React, { useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Select, Textarea } from '../../design-system';
import type { ComposerSession } from '../../types';
import { AgentActivity, type NexusActivityPayload } from '../conversation';
import { ComposerAiProblem } from './ComposerAiProblem';
import { readComposerDraft, saveComposerDraft } from './composerDraft';
import { ComposerSessions } from './ComposerSessions';
import { FeatureHint } from './FeatureHint';
import { appendDictation } from '../voice/appendDictation';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';
import styles from './ComposerStart.module.scss';

export type ComposerStartCreateArgs = {
  mode: 'IDEA' | 'EXISTING_PROMPT';
  interviewMode: 'QUICK' | 'STANDARD' | 'DEEP';
  draft: string;
  sourcePrompt: string;
};

const DEPTHS = ['QUICK', 'STANDARD', 'DEEP'] as const;

/** One question first; the saved plans right below it. */
export const ComposerStart: React.FC<{
  projectId: string;
  onOpenIntelligenceSettings?: () => void;
  sessions: ComposerSession[];
  /** The saved plans could not be read, which is not the same as having none. */
  sessionsFailed: boolean;
  onRetrySessions: () => void;
  busy: boolean;
  error?: string;
  /** What the server is doing while the plan is created. */
  activity: NexusActivityPayload | null;
  onCancel: () => void;
  onCreate: (args: ComposerStartCreateArgs) => void;
  onResumeSession: (id: string) => void;
  onDeleteSession: (id: string, expectedRevision: number) => void;
}> = ({
  projectId,
  onOpenIntelligenceSettings,
  sessions,
  sessionsFailed,
  onRetrySessions,
  busy,
  error,
  activity,
  onCancel,
  onCreate,
  onResumeSession,
  onDeleteSession,
}) => {
  const { t } = useTranslation();
  const [saved] = useState(() => readComposerDraft(projectId));
  const [mode, setMode] = useState<ComposerStartCreateArgs['mode']>(
    saved.source ? 'EXISTING_PROMPT' : 'IDEA',
  );
  const [depth, setDepth] = useState<ComposerStartCreateArgs['interviewMode']>('STANDARD');
  const [draft, setDraft] = useState(saved.goal ?? '');
  const [source, setSource] = useState(saved.source ?? '');
  useEffect(
    () => saveComposerDraft(projectId, { goal: draft, source }),
    [projectId, draft, source],
  );
  const goalId = useId();
  const sourceId = useId();
  const depthId = useId();
  const existing = mode === 'EXISTING_PROMPT';
  const incomplete = !draft.trim() || (existing && !source.trim());

  return (
    <div className={styles.start}>
      <div className={styles.intro} data-tour="composer-purpose">
        <h2>{t('work.composer.welcomeTitle')}</h2>
        <p>{t('work.composer.welcomeDescription')}</p>
      </div>
      <form
        className={styles.form}
        onSubmit={(event) => {
          event.preventDefault();
          if (incomplete || busy) return;
          onCreate({
            mode,
            interviewMode: depth,
            draft: draft.trim(),
            sourcePrompt: source.trim(),
          });
        }}
      >
        <div
          className={styles.modes}
          role="group"
          aria-label={t('work.composer.startTitle')}
          data-tour="composer-mode"
        >
          {(['IDEA', 'EXISTING_PROMPT'] as const).map((value) => (
            <Button
              key={value}
              aria-pressed={mode === value}
              disabled={busy}
              onClick={() => setMode(value)}
            >
              {t(value === 'IDEA' ? 'work.composer.ideaMode' : 'work.composer.existingPromptMode')}
            </Button>
          ))}
        </div>
        <div className={styles.field} data-tour="composer-goal">
          <label htmlFor={goalId}>{t('work.composer.goalLabel')}</label>
          <Textarea
            id={goalId}
            value={draft}
            onChange={setDraft}
            rows={4}
            disabled={busy}
            placeholder={t(
              existing ? 'work.composer.existingGoalPlaceholder' : 'work.composer.ideaPlaceholder',
            )}
          />
          <VoiceCaptureButton
            context="field"
            showLabel
            disabled={busy}
            onTranscript={(said) => setDraft(appendDictation(draft, said))}
          />
        </div>
        {existing ? (
          <div className={styles.field}>
            <label htmlFor={sourceId}>{t('work.composer.sourceLabel')}</label>
            <Textarea
              id={sourceId}
              value={source}
              onChange={setSource}
              rows={6}
              disabled={busy}
              placeholder={t('work.composer.sourcePlaceholder')}
            />
          </div>
        ) : null}
        <div className={styles.buttons}>
          <div className={styles.depth} data-tour="composer-depth">
            <label htmlFor={depthId}>{t('work.composer.interviewDepth')}</label>
            <FeatureHint label="discovery.depthHintLabel" content="discovery.depthHintBody" />
            <Select
              id={depthId}
              value={depth}
              disabled={busy}
              onChange={(value) => setDepth(DEPTHS.find((item) => item === value) ?? 'STANDARD')}
              options={DEPTHS.map((value) => ({
                value,
                label: t(`work.composer.interview.${value}`),
              }))}
            />
          </div>
          <Button tone="brand" type="submit" disabled={incomplete || busy}>
            {t(
              busy
                ? 'work.composer.starting'
                : existing
                  ? 'work.composer.analyzePrompt'
                  : 'work.composer.converse',
            )}
          </Button>
        </div>
      </form>
      {activity ? (
        <div className={styles.problem}>
          <AgentActivity activity={activity} />
          <div className={styles.buttons}>
            <Button onClick={onCancel}>{t('conversation.stop')}</Button>
          </div>
        </div>
      ) : null}
      {error ? (
        <ComposerAiProblem
          projectId={projectId}
          error={error}
          busy={busy}
          onOpenSettings={onOpenIntelligenceSettings}
        />
      ) : null}
      {sessionsFailed ? (
        <div className={styles.problem}>
          <InlineAlert tone="warning">{t('work.composer.sessionsFailed')}</InlineAlert>
          <div className={styles.buttons}>
            <Button onClick={onRetrySessions}>{t('work.composer.tryAgain')}</Button>
          </div>
        </div>
      ) : null}
      {sessions.length > 0 ? (
        <div data-tour="composer-history">
          <ComposerSessions
            sessions={sessions}
            busy={busy}
            onOpen={onResumeSession}
            onDelete={onDeleteSession}
          />
        </div>
      ) : null}
    </div>
  );
};
