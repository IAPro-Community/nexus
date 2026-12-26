import React from 'react';
import { useTranslation } from 'react-i18next';
import { surfaceViewId, type WorkspaceSurface } from '../model';
import { liveChromeFor, usePtyLiveChromeOptional } from '../PtyLiveChromeContext';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { afterLayout, terminalPanelInfo } from './terminalPanelModel';
import { TerminalState } from './TerminalState';
import styles from './TerminalsToolbar.module.scss';

/** Terminals out of sight, each with a button that brings it back. */
export const MinimizedTerminals: React.FC<{ surfaces: WorkspaceSurface[] }> = ({ surfaces }) => {
  const { t } = useTranslation();
  const presentation = useWorkspacePresentation();
  const liveByViewId = usePtyLiveChromeOptional()?.byViewId || {};
  const minimized = surfaces.filter(
    (surface) => presentation.state.windows[surfaceViewId(surface)]?.minimized,
  );
  if (minimized.length === 0) return null;

  // The button disappears with the restore, so the focus follows the terminal.
  const restore = (viewId: string) => {
    presentation.restore(viewId);
    afterLayout(() => document.getElementById(`nx-window-${viewId}`)?.focus());
  };

  return (
    <div className={styles.minimized} role="group" aria-label={t('workspace.minimizedShelf')}>
      <span aria-hidden="true">{t('workspace.minimizedShelf')}</span>
      {minimized.map((surface) => {
        const viewId = surfaceViewId(surface);
        const win = presentation.state.windows[viewId];
        const info = terminalPanelInfo(surface, win, liveChromeFor(liveByViewId, viewId));
        return (
          <button
            key={viewId}
            type="button"
            id={`nx-restore-${viewId}`}
            title={t('workspace.restoreNamed', { name: info.heading })}
            onClick={() => restore(viewId)}
          >
            {win?.icon ? <span aria-hidden="true">{win.icon}</span> : null}
            <span className={styles.minimizedName}>{info.heading}</span>
            <TerminalState state={info.state} unread={info.unread} />
          </button>
        );
      })}
    </div>
  );
};
