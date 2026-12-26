import React from 'react';
import { useTranslation } from 'react-i18next';
import { SettingsCard } from '../../shared/SettingsCard';
import type { PromptArtifact } from '../../types';
import styles from './ComposerSide.module.scss';

/** The exact text an agent receives: a draft until the plan is finished, then a saved version. */
export const ComposerPromptPreview: React.FC<{
  preview?: string;
  artifact: PromptArtifact | null;
}> = ({ preview, artifact }) => {
  const { t } = useTranslation();
  const text = artifact?.content || preview;
  if (!text) return null;
  return (
    <SettingsCard title={t('work.composer.canonicalPrompt')}>
      <details className={styles.more}>
        <summary>
          {artifact
            ? t('work.composer.savedVersion', { version: artifact.version })
            : t('work.composer.draftPreview')}
        </summary>
        <pre className={styles.prompt} tabIndex={0} aria-label={t('work.composer.canonicalPrompt')}>
          {text}
        </pre>
      </details>
    </SettingsCard>
  );
};
