import React from 'react';
import { X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { contextMenuFromEvent, type ContextMenuPoint } from '../../design-system';
import { surfaceViewId, type WorkspaceSurface } from '../model';
import { liveChromeFor, usePtyLiveChromeOptional } from '../PtyLiveChromeContext';
import ptyTabStyles from '../PtyTabs.module.scss';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { terminalPanelInfo } from './terminalPanelModel';
import { TerminalState } from './TerminalState';

const KEYS = ['ArrowRight', 'ArrowLeft', 'Home', 'End'];

function moveBetweenTabs(event: React.KeyboardEvent<HTMLDivElement>): void {
  if (!KEYS.includes(event.key)) return;
  const tabs = Array.from(event.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]'));
  const current = tabs.indexOf(document.activeElement as HTMLButtonElement);
  if (current === -1) return;
  event.preventDefault();
  const step = event.key === 'ArrowRight' ? 1 : -1;
  const next =
    event.key === 'Home'
      ? 0
      : event.key === 'End'
        ? tabs.length - 1
        : (current + step + tabs.length) % tabs.length;
  tabs[next]?.focus();
  tabs[next]?.click();
}

export const TerminalTabStrip: React.FC<{
  surfaces: WorkspaceSurface[];
  focusedId: string;
  onSelect: (surface: WorkspaceSurface) => void;
  onMenu: (surface: WorkspaceSurface, point: ContextMenuPoint) => void;
  onClose?: (surface: WorkspaceSurface) => void;
}> = ({ surfaces, focusedId, onSelect, onMenu, onClose }) => {
  const { t } = useTranslation();
  const { state } = useWorkspacePresentation();
  const liveByViewId = usePtyLiveChromeOptional()?.byViewId || {};
  return (
    <div
      className={`nx-workspace-tabs nx-pty-tabs ${ptyTabStyles.ptyTabs}`}
      role="tablist"
      aria-label={t('workspace.ptyTabs')}
      onKeyDown={moveBetweenTabs}
    >
      {surfaces.map((surface) => {
        const viewId = surfaceViewId(surface);
        const win = state.windows[viewId];
        const info = terminalPanelInfo(surface, win, liveChromeFor(liveByViewId, viewId));
        const accent = win?.accent || '';
        const selected = focusedId === surface.id;
        const close = surface.closable !== false ? onClose : undefined;
        return (
          <div
            key={surface.id}
            className="nx-pty-tab"
            role="presentation"
            data-active={selected ? 'true' : 'false'}
            data-accented={accent ? 'true' : undefined}
            style={accent ? { ['--nx-window-accent' as string]: accent } : undefined}
          >
            <button
              type="button"
              role="tab"
              id={`nx-pty-tab-${surface.id}`}
              aria-controls={`nx-pty-panel-${surface.id}`}
              aria-selected={selected}
              tabIndex={selected ? 0 : -1}
              className={`nx-workspace-tab ${ptyTabStyles.ptyTabButton}`}
              data-active={selected ? 'true' : 'false'}
              data-attention={info.state === 'needs_user' ? 'true' : undefined}
              data-unread={info.unread ? 'true' : undefined}
              title={[info.heading, info.detail].filter(Boolean).join(' · ')}
              onClick={() => onSelect(surface)}
              onContextMenu={(event) => onMenu(surface, contextMenuFromEvent(event))}
              onKeyDown={(event) => {
                if (event.key !== 'Delete' || !close) return;
                event.preventDefault();
                close(surface);
              }}
            >
              {win?.icon ? (
                <span className="nx-pty-tab__glyph" aria-hidden="true">
                  {win.icon}
                </span>
              ) : null}
              <span className={`nx-workspace-tab__label ${ptyTabStyles.ptyTabLabel}`}>
                {info.heading}
              </span>
              <TerminalState state={info.state} unread={info.unread} />
            </button>
            {close ? (
              // Decorative, same contract as the main strip: a tablist owns only
              // tabs, so keyboards close with Delete or the actions menu.
              <span
                className="nx-workspace-tab__close"
                aria-hidden="true"
                onClick={(event) => {
                  event.stopPropagation();
                  close(surface);
                }}
              >
                <X size={13} />
              </span>
            ) : null}
          </div>
        );
      })}
    </div>
  );
};
