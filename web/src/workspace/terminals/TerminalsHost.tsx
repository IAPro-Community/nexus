import React, { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { useCompactViewport } from '../../shared/useCompactViewport';
import { surfaceViewId, type WorkspaceSurface } from '../model';
import { isWindowedPresentationMode } from '../presentation';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { useWorkspace } from '../WorkspaceProvider';
import type { WorkspaceCreateActions } from '../WorkspaceRenderer';
import { TerminalsEmpty } from './TerminalsEmpty';
import styles from './TerminalsHost.module.scss';
import { TerminalsToolbar } from './TerminalsToolbar';
import { TerminalTabs } from './TerminalTabs';
import { TerminalWindows } from './TerminalWindows';

/** Owns all terminals so they stay mounted while other screens are open. */
export const TerminalsHost: React.FC<{
  ptySurfaces: WorkspaceSurface[];
  renderSurface: (surface: WorkspaceSurface) => React.ReactNode;
  onRequestClose?: (surface: WorkspaceSurface) => void;
  createActions?: WorkspaceCreateActions;
  active: boolean;
}> = ({ ptySurfaces, renderSurface, onRequestClose, createActions, active }) => {
  const { t } = useTranslation();
  const workspace = useWorkspace();
  const { state, setActivePty } = useWorkspacePresentation();
  const compact = useCompactViewport();
  const splitOrientation =
    state.mode === 'SPLIT' && ptySurfaces.length > 1
      ? compact
        ? 'horizontal'
        : state.splitOrientation
      : null;

  useEffect(() => {
    const viewIds = ptySurfaces.map(surfaceViewId);
    if (viewIds.length === 0) {
      if (state.activePtyViewId) setActivePty('');
    } else if (!viewIds.includes(state.activePtyViewId)) {
      setActivePty(viewIds[0] || '');
    }
  }, [ptySurfaces, state.activePtyViewId, setActivePty]);

  return (
    <div className={`nx-terminals-host ${styles.host}`} data-active={active ? 'true' : 'false'}>
      <h1 className="nx-sr-only">{t('nav.terminals')}</h1>
      <TerminalsToolbar
        surfaces={ptySurfaces}
        createActions={createActions}
        splitOrientation={splitOrientation}
      />
      <div className={styles.body}>
        {ptySurfaces.length === 0 ? (
          <TerminalsEmpty createActions={createActions} />
        ) : isWindowedPresentationMode(state.mode) ? (
          <TerminalWindows
            surfaces={ptySurfaces}
            renderSurface={renderSurface}
            onClose={onRequestClose ?? ((surface) => workspace.close(surface.id))}
            active={active}
          />
        ) : (
          <TerminalTabs
            surfaces={ptySurfaces}
            renderSurface={renderSurface}
            onRequestClose={onRequestClose}
            active={active}
            splitOrientation={splitOrientation}
          />
        )}
      </div>
    </div>
  );
};
