import React from 'react';
import { Columns2, FileDiff, Globe, Plus, RefreshCw, RotateCcw, Rows2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton, Segmented } from '../../design-system';
import { FeatureTour } from '../../features/work/FeatureTour';
import { ArrangeLayoutMenu } from '../ArrangeLayoutMenu';
import type { WorkspaceSurface } from '../model';
import {
  isWindowedPresentationMode,
  type TerminalSplitOrientation,
  type WorkspacePresentationMode,
} from '../presentation';
import { useWorkspace } from '../WorkspaceProvider';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import type { WorkspaceCreateActions } from '../WorkspaceRenderer';
import { MinimizedTerminals } from './MinimizedTerminals';
import styles from './TerminalsToolbar.module.scss';

export const TerminalsToolbar: React.FC<{
  surfaces: WorkspaceSurface[];
  createActions?: WorkspaceCreateActions;
  /** Set while two terminals share the area; null in the other layouts. */
  splitOrientation: TerminalSplitOrientation | null;
}> = ({ surfaces, createActions, splitOrientation }) => {
  const { t } = useTranslation();
  const workspace = useWorkspace();
  const presentation = useWorkspacePresentation();
  const { mode } = presentation.state;
  const windowed = isWindowedPresentationMode(mode);
  const orientations = [
    { value: 'vertical', label: t('workspace.splitSideBySide'), Icon: Columns2 },
    { value: 'horizontal', label: t('workspace.splitStacked'), Icon: Rows2 },
  ] as const;

  return (
    <div className={styles.toolbar} data-feature-tour-scope="terminals">
      <div className={styles.layout} data-tour="terminals-layout">
        <Segmented
          ariaLabel={t('terminalsView.layout')}
          value={mode}
          onChange={(value) => presentation.setMode(value as WorkspacePresentationMode)}
          options={[
            { value: 'MOSAIC', label: t('workspace.mosaic') },
            { value: 'TABS', label: t('workspace.tabs') },
            {
              value: 'SPLIT',
              label: t('workspace.splitShort'),
              disabled: surfaces.length < 2,
              title: surfaces.length < 2 ? t('terminalsView.splitNeedsTwo') : undefined,
            },
            { value: 'DESKTOP', label: t('workspace.windows') },
          ]}
        />
        {splitOrientation ? (
          <div className={styles.group} role="group" aria-label={t('workspace.splitOrientation')}>
            {orientations.map(({ value, label, Icon }) => (
              <IconButton
                key={value}
                label={label}
                aria-pressed={splitOrientation === value}
                onClick={() => presentation.setSplitOrientation(value)}
              >
                <Icon size={15} />
              </IconButton>
            ))}
          </div>
        ) : null}
        {windowed && surfaces.length > 0 ? (
          <ArrangeLayoutMenu
            activePreset={presentation.state.lastArrangePreset}
            onSelect={(preset) => presentation.rearrangePreset(preset)}
            onReset={workspace.reset}
          />
        ) : null}
      </div>
      {windowed ? <MinimizedTerminals surfaces={surfaces} /> : null}
      <div className={styles.create}>
        {createActions?.projectId ? (
          <FeatureTour projectId={createActions.projectId} surface="terminals" compact />
        ) : null}
        {createActions?.onRestoreWorkspace &&
        ((createActions.restorableCount ?? 0) > 0 || createActions.restoringWorkspace) ? (
          <Button
            size="sm"
            data-tour="terminals-restore"
            disabled={createActions.restoringWorkspace}
            onClick={createActions.onRestoreWorkspace}
          >
            {createActions.restoringWorkspace ? (
              <RefreshCw size={14} className="nx-spin-slow" aria-hidden="true" />
            ) : (
              <RotateCcw size={14} aria-hidden="true" />
            )}{' '}
            {createActions.restoringWorkspace
              ? t('terminalsView.restoring')
              : t('terminalsView.restoreAll', { count: createActions.restorableCount ?? 0 })}
          </Button>
        ) : null}
        {createActions?.onReview ? (
          <Button size="sm" data-tour="terminals-review" onClick={createActions.onReview}>
            <FileDiff size={15} aria-hidden="true" /> {t('review.title')}
          </Button>
        ) : null}
        {createActions?.onNewBrowser ? (
          <Button size="sm" onClick={createActions.onNewBrowser}>
            <Globe size={15} aria-hidden="true" /> {t('workspace.newBrowser')}
          </Button>
        ) : null}
        {createActions?.onProjectShell ? (
          <Button size="sm" tone="brand" onClick={createActions.onProjectShell}>
            <Plus size={15} aria-hidden="true" /> {t('terminalsView.newTerminal')}
          </Button>
        ) : null}
      </div>
    </div>
  );
};
