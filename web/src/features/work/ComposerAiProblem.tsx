import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import { nexus } from '../../nexus/api';
import styles from './ComposerStart.module.scss';

/** What failed, with the two things that can fix it at hand. */
export const ComposerAiProblem: React.FC<{
  projectId: string;
  error: string;
  busy: boolean;
  onOpenSettings?: () => void;
}> = ({ projectId, error, busy, onOpenSettings }) => {
  const { t } = useTranslation();
  const [probe, setProbe] = useState<{ state: 'idle' | 'running' | 'ok' | 'failed'; text: string }>(
    { state: 'idle', text: '' },
  );
  const test = async () => {
    setProbe({ state: 'running', text: '' });
    try {
      await nexus.probeIntelligence(projectId);
      setProbe({ state: 'ok', text: t('work.composer.probeSuccess') });
    } catch (reason) {
      setProbe({
        state: 'failed',
        text: reason instanceof Error ? reason.message : t('work.composer.probeFailed'),
      });
    }
  };
  return (
    <div className={styles.problem}>
      <InlineAlert tone="danger">{error}</InlineAlert>
      <div className={styles.buttons}>
        {onOpenSettings ? (
          <Button onClick={onOpenSettings}>{t('work.composer.openIntelligence')}</Button>
        ) : null}
        <Button disabled={probe.state === 'running' || busy} onClick={() => void test()}>
          {t(probe.state === 'running' ? 'work.composer.probing' : 'work.composer.testConnection')}
        </Button>
      </div>
      {probe.text ? <p role={probe.state === 'ok' ? 'status' : 'alert'}>{probe.text}</p> : null}
    </div>
  );
};
