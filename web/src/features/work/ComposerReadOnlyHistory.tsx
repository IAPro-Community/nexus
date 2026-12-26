import React, { useCallback, useEffect, useState } from 'react';
import { ClipboardCopy, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, InlineAlert, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';
import type { ComposerSession, ComposerSessionView } from '../../types';
import { formatComposerSessionTitle, latestComposerArtifact } from './composerModel';
import { ComposerPlan } from './ComposerPlan';
import { ComposerSessions } from './ComposerSessions';
import styles from './ComposerStart.module.scss';
import { FeatureTour } from './FeatureTour';

const messageOf = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

/**
 * Without a working AI nothing can be created or changed, but saved plans stay
 * readable. No edit, send or finish control lives here.
 */
export const ComposerReadOnlyHistory: React.FC<{
  projectId: string;
  /** Why the AI is not available, when the server said so. */
  reason?: string;
  onOpenSettings?: () => void;
  onRetry: () => void;
}> = ({ projectId, reason, onOpenSettings, onRetry }) => {
  const { t } = useTranslation();
  /** `null` until the list was read. */
  const [sessions, setSessions] = useState<ComposerSession[] | null>(null);
  const [selectedId, setSelectedId] = useState('');
  const [view, setView] = useState<ComposerSessionView | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const read = useCallback(async () => {
    setError('');
    try {
      const saved = asArray<ComposerSession>(await nexus.listComposerSessions(projectId));
      setSessions(saved);
      setSelectedId((id) => (saved.some((item) => item.id === id) ? id : (saved[0]?.id ?? '')));
    } catch (failure) {
      setError(messageOf(failure));
    }
  }, [projectId]);
  useEffect(() => {
    void read();
  }, [read]);

  useEffect(() => {
    setView(null);
    if (!selectedId) return undefined;
    let active = true;
    nexus
      .getComposerSession(selectedId)
      .then((saved) => active && setView(saved))
      .catch((failure: unknown) => active && setError(messageOf(failure)));
    return () => {
      active = false;
    };
  }, [selectedId]);

  const remove = async (id: string, revision: number) => {
    setBusy(true);
    setError('');
    try {
      await nexus.deleteComposerSession(id, revision);
      await read();
    } catch (failure) {
      setError(messageOf(failure));
    } finally {
      setBusy(false);
    }
  };

  const artifact = latestComposerArtifact(view);
  const copy = () =>
    navigator.clipboard
      .writeText(artifact?.content ?? '')
      .then(() => toast.success(t('work.composer.copied')))
      .catch(() => setError(t('work.composer.copyFailed')));

  return (
    <div className="nx-surface-scroll nx-composer-surface" data-feature-tour-scope>
      <div className={styles.start}>
        <h1 className="nx-sr-only">{t('work.composerEyebrow')}</h1>
        <section className={styles.intro} data-tour="composer-offline-provider">
          <h2>{t('work.composer.offlineTitle')}</h2>
          <p>{t('work.composer.offlineHint')}</p>
          {reason ? <p>{t('work.composer.offlineReason', { reason })}</p> : null}
          <div className={styles.buttons}>
            {onOpenSettings ? (
              <Button tone="brand" onClick={onOpenSettings}>
                {t('work.composer.openIntelligence')}
              </Button>
            ) : null}
            <Button onClick={onRetry}>
              <RefreshCw size={13} aria-hidden="true" /> {t('work.composer.checkAgain')}
            </Button>
          </div>
        </section>
        <div className={styles.saved} data-tour="composer-offline-history">
          {error ? (
            <div className={styles.problem}>
              <InlineAlert tone="danger">{error}</InlineAlert>
              <div className={styles.buttons}>
                <Button onClick={() => void read()}>{t('work.composer.tryAgain')}</Button>
              </div>
            </div>
          ) : null}
          {!sessions && !error ? <Spinner label={t('common.loading')} /> : null}
          {sessions?.length === 0 ? <p>{t('work.composer.noSavedPlans')}</p> : null}
          {sessions?.length ? (
            <ComposerSessions
              sessions={sessions}
              busy={busy}
              openId={selectedId}
              onOpen={setSelectedId}
              onDelete={(id, revision) => void remove(id, revision)}
            />
          ) : null}
          {view ? (
            <SettingsCard
              title={formatComposerSessionTitle(
                view.session.title,
                view.session.id,
                view.session.created_at,
              )}
              badge={
                artifact ? (
                  <Button size="sm" onClick={() => void copy()}>
                    <ClipboardCopy size={13} aria-hidden="true" /> {t('work.composer.copy')}
                  </Button>
                ) : undefined
              }
            >
              <div className={styles.document}>
                <ComposerPlan view={view} />
              </div>
            </SettingsCard>
          ) : null}
        </div>
        <FeatureTour projectId={projectId} surface="composer-offline" />
      </div>
    </div>
  );
};
