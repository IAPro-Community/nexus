import React, { useState } from 'react';
import { Plus, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, InlineAlert, Segmented, Spinner } from '../../design-system';
import { FeatureTour } from '../work/FeatureTour';
import { MissionsList } from './MissionsList';
import { SkillsList } from './SkillsList';
import { useMaestroCatalog } from './useMaestroCatalog';
import styles from './MaestroSurface.module.scss';

export const MaestroSurface: React.FC<{
  projectId: string;
  /** A mission starts as a Flow approved in the Composer; absent when that is turned off. */
  onCreateMission?: () => void;
  /** Install or update, drawn by whoever owns the system versions. */
  versionNotice?: React.ReactNode;
}> = ({ projectId, onCreateMission, versionNotice }) => {
  const { t } = useTranslation();
  const [view, setView] = useState('missions');
  const { status, skills, failed, ready, loading, refresh } = useMaestroCatalog();
  // `capabilities.version` is the integration contract, never a release number.
  // Whether the Maestro answers is told by the missions themselves, not by a badge.
  const version = status?.capabilities?.installed_version;

  return (
    <div className="nx-surface-scroll">
      <div className={styles.page} data-feature-tour-scope="maestro" data-testid="maestro-surface">
        <h1 className="nx-sr-only">{t('nav.maestro')}</h1>
        <div className={styles.toolbar} data-tour="maestro-toolbar">
          <Segmented
            ariaLabel={t('maestroSurface.view')}
            value={view}
            onChange={setView}
            options={[
              { value: 'missions', label: t('maestroSurface.missions') },
              { value: 'skills', label: t('maestroSurface.skills') },
            ]}
          />
          {version ? <Badge>{`Maestro v${version}`}</Badge> : null}
          <span className={styles.spacer} />
          {view === 'missions' && onCreateMission ? (
            <Button tone="brand" onClick={onCreateMission}>
              <Plus size={15} aria-hidden="true" /> {t('maestroSurface.create')}
            </Button>
          ) : null}
          {view === 'skills' ? (
            <Button disabled={loading} onClick={() => void refresh()}>
              <RefreshCw size={15} aria-hidden="true" /> {t('common.refresh')}
            </Button>
          ) : null}
        </div>

        {versionNotice}

        {view === 'missions' ? (
          <MissionsList key={projectId} projectId={projectId} onCreate={onCreateMission} />
        ) : !ready ? (
          <Spinner label={t('common.loading')} />
        ) : failed ? (
          <InlineAlert tone="danger" title={t('maestroSurface.skillsFailed')}>
            {t('maestroSurface.skillsFailedHint')}
          </InlineAlert>
        ) : (
          <SkillsList skills={skills} />
        )}
        <FeatureTour projectId={projectId} surface="maestro" />
      </div>
    </div>
  );
};
