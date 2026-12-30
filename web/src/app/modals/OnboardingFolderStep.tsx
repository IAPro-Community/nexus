import React from 'react';
import { useTranslation } from 'react-i18next';
import { CheckCircle2, FolderOpen } from 'lucide-react';
import { Button } from '../../design-system';
import styles from './OnboardingGuide.module.scss';

export const OnboardingFolderStep: React.FC<{
  project?: { name: string; path: string } | null;
  onChooseFolder?: () => void;
}> = ({ project, onChooseFolder }) => {
  const { t } = useTranslation();
  if (project) {
    return (
      <div className={styles.chosen}>
        <CheckCircle2 size={18} aria-hidden="true" />
        <div>
          <strong>{t('onboarding.folder.chosen', { name: project.name })}</strong>
          <code>{project.path}</code>
        </div>
      </div>
    );
  }
  return (
    <div className={styles.actions}>
      <Button tone="brand" disabled={!onChooseFolder} onClick={onChooseFolder}>
        <FolderOpen size={15} />
        {t('onboarding.folder.choose')}
      </Button>
    </div>
  );
};
