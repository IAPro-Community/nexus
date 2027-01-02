import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Maximize2, Minimize2, Minus, Paintbrush, TerminalSquare, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  ContextMenu,
  contextMenuFromEvent,
  EmptyState,
  type ContextMenuItem,
  type ContextMenuPoint,
} from '../../design-system';
import { findTileSplitters } from '../arrange';
import { surfaceViewId, type WorkspaceSurface } from '../model';
import { mosaicDropTargetViewId } from '../presentation';
import { liveChromeFor, usePtyLiveChromeOptional } from '../PtyLiveChromeContext';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { MosaicDragLayer } from './MosaicDragLayer';
import { TerminalCustomizer, customizeTarget, type CustomizeTarget } from './TerminalCustomizer';
import { TerminalPanelHeader } from './TerminalPanelHeader';
import { afterLayout, surfaceIdentity, terminalPanelInfo } from './terminalPanelModel';
import { TerminalWindow } from './TerminalWindow';
import { typedAgentMenuItems } from './typedAgentMenuItem';
import { TypedAgentBadge } from './TypedAgentBadge';
import { useExpandedTile } from './useExpandedTile';
import { useTerminalWindowGestures } from './useTerminalWindowGestures';

/** Terminals as tiles (Mosaic) or as windows that can overlap. */
export const TerminalWindows: React.FC<{
  surfaces: WorkspaceSurface[];
  renderSurface: (surface: WorkspaceSurface) => React.ReactNode;
  onClose: (surface: WorkspaceSurface) => void;
  active: boolean;
}> = ({ surfaces, renderSurface, onClose, active }) => {
  const { t } = useTranslation();
  const presentation = useWorkspacePresentation();
  const { state } = presentation;
  const liveByViewId = usePtyLiveChromeOptional()?.byViewId || {};
  const hostRef = useRef<HTMLDivElement>(null);
  const [customizing, setCustomizing] = useState<CustomizeTarget | null>(null);
  const [menu, setMenu] = useState<{
    surface: WorkspaceSurface;
    point: ContextMenuPoint;
  } | null>(null);
  const { drag, startMove, startResize, startSplitter } = useTerminalWindowGestures(hostRef);
  const mosaic = state.mode === 'MOSAIC';

  // Menus live in document.body: they must not outlive the hidden panel.
  useEffect(() => {
    if (active) return;
    setCustomizing(null);
    setMenu(null);
  }, [active]);

  const [layoutMotion, setLayoutMotion] = useState(false);
  const previousMode = useRef(state.mode);
  useEffect(() => {
    if (previousMode.current === state.mode) return;
    previousMode.current = state.mode;
    setLayoutMotion(true);
    const timer = window.setTimeout(() => setLayoutMotion(false), 340);
    return () => window.clearTimeout(timer);
  }, [state.mode]);

  const windows = surfaces
    .flatMap((surface) => {
      const win = state.windows[surfaceViewId(surface)];
      return win ? [{ surface, win, viewId: surfaceViewId(surface) }] : [];
    })
    .sort((a, b) => a.viewId.localeCompare(b.viewId));
  const visible = windows.filter(({ win }) => !win.minimized);
  const tiles = useExpandedTile(
    mosaic,
    visible.map((item) => item.viewId),
  );
  const dropViewId = mosaic && drag ? mosaicDropTargetViewId(state, drag.viewId, drag.pointer) : '';

  const splitters = useMemo(
    () =>
      mosaic && !tiles.expandedId
        ? findTileSplitters(
            Object.values(state.windows).filter((win) => !win.minimized && !win.maximized),
          )
        : [],
    [mosaic, tiles.expandedId, state.windows],
  );

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    const publish = () => {
      const rect = host.getBoundingClientRect();
      // While the terminals panel is hidden the rect is zero; publishing a
      // fallback canvas would clobber the desktop layout for no reason.
      if (rect.width <= 0 || rect.height <= 0) return;
      presentation.setCanvas({
        x: 8,
        y: 8,
        width: Math.max(320, Math.floor(rect.width - 16)),
        height: Math.max(240, Math.floor(rect.height - 16)),
      });
    };
    publish();
    const observer =
      typeof ResizeObserver !== 'undefined' ? new ResizeObserver(() => publish()) : null;
    observer?.observe(host);
    return () => observer?.disconnect();
  }, [presentation]);

  // Hiding the window drops the focus inside it, so hand it to the button
  // that brings the terminal back.
  const minimize = (viewId: string) => {
    presentation.minimize(viewId);
    afterLayout(() => document.getElementById(`nx-restore-${viewId}`)?.focus());
  };

  const actionsFor = (surface: WorkspaceSurface, point?: ContextMenuPoint): ContextMenuItem[] => {
    const viewId = surfaceViewId(surface);
    const maximized = state.windows[viewId]?.maximized === true;
    const items: ContextMenuItem[] = [
      ...typedAgentMenuItems(surface, t),
      {
        type: 'item',
        id: 'customize',
        label: t('workspace.windowCustomize'),
        icon: <Paintbrush size={15} aria-hidden="true" />,
        onSelect: () => setCustomizing(customizeTarget(viewId, point)),
      },
      {
        type: 'item',
        id: 'min',
        label: t('workspace.windowMinimize'),
        icon: <Minus size={15} aria-hidden="true" />,
        onSelect: () => minimize(viewId),
      },
    ];
    if (surface.type === 'project-shell') {
      items.push({
        type: 'item',
        id: 'startup-cmd',
        label: t('terminal.startupCommand.menuItem'),
        icon: <TerminalSquare size={15} aria-hidden="true" />,
        onSelect: () =>
          window.dispatchEvent(
            new CustomEvent('nexus:configure-shell-startup', {
              detail: { surfaceId: surface.id },
            }),
          ),
      });
    }
    if (!mosaic) {
      items.push({
        type: 'item',
        id: 'max',
        label: maximized ? t('workspace.windowRestore') : t('workspace.windowMaximize'),
        icon: maximized ? (
          <Minimize2 size={15} aria-hidden="true" />
        ) : (
          <Maximize2 size={15} aria-hidden="true" />
        ),
        onSelect: () => presentation.maximize(viewId),
      });
    }
    if (surface.closable !== false) {
      items.push(
        { type: 'separator', id: 'sep-close' },
        {
          type: 'item',
          id: 'close',
          label: t('workspace.windowClose'),
          danger: true,
          icon: <X size={15} aria-hidden="true" />,
          onSelect: () => onClose(surface),
        },
      );
    }
    return items;
  };

  const expandFor = (viewId: string, name: string, maximized: boolean) => {
    if (!mosaic) {
      return {
        expanded: maximized,
        label: t(maximized ? 'workspace.restoreAgent' : 'workspace.maximizeAgent', { agent: name }),
        onToggle: () => presentation.maximize(viewId),
      };
    }
    if (visible.length < 2) return undefined;
    const expanded = tiles.expandedId === viewId;
    return {
      expanded,
      label: t(expanded ? 'terminalsView.backToMosaic' : 'terminalsView.expand', { name }),
      onToggle: () => tiles.toggle(viewId),
    };
  };

  return (
    <div
      ref={hostRef}
      className="nx-desktop-workspace"
      data-tour="terminals-windows"
      data-presentation={mosaic ? 'mosaic' : 'desktop'}
      data-layout-motion={layoutMotion ? 'true' : undefined}
    >
      {windows.map(({ surface, win, viewId }) => {
        const info = terminalPanelInfo(surface, win, liveChromeFor(liveByViewId, viewId));
        const accent = win.accent || '';
        const expanded = tiles.expandedId === viewId;
        const fills = expanded || (win.maximized && !mosaic);
        const dragging = drag?.viewId === viewId;
        const style: React.CSSProperties = {
          ...(fills
            ? { inset: 8, width: 'auto', height: 'auto', zIndex: expanded ? 2 : win.zIndex }
            : {
                left: win.x,
                top: win.y,
                width: win.width,
                height: win.height,
                zIndex: mosaic ? 1 : dragging ? 10_000 : win.zIndex,
              }),
          ...(accent ? { ['--nx-window-accent' as string]: accent } : {}),
        };
        return (
          <TerminalWindow
            key={viewId}
            surface={surface}
            viewId={viewId}
            info={info}
            style={style}
            hidden={win.minimized}
            covered={Boolean(tiles.expandedId) && !expanded}
            maximized={fills}
            mosaic={mosaic}
            active={state.activePtyViewId === viewId}
            dragging={dragging}
            dropTarget={dropViewId === viewId}
            accented={Boolean(accent)}
            onFocusWindow={() => presentation.focus(viewId)}
            onResizeStart={
              mosaic || win.maximized ? undefined : (event) => startResize(viewId, event)
            }
            header={
              <TerminalPanelHeader
                viewId={viewId}
                info={info}
                icon={win.icon || ''}
                accented={Boolean(accent)}
                movable={!fills}
                items={actionsFor(surface)}
                badge={<TypedAgentBadge surface={surface} name={info.identity} />}
                expand={expandFor(viewId, info.identity, win.maximized)}
                onClose={surface.closable === false ? undefined : () => onClose(surface)}
                onPointerDown={(event) => {
                  if (!fills) startMove(viewId, event);
                }}
                onContextMenu={(event) => {
                  presentation.focus(viewId);
                  setMenu({ surface, point: contextMenuFromEvent(event) });
                }}
              />
            }
          >
            {renderSurface(surface)}
          </TerminalWindow>
        );
      })}
      {mosaic && drag ? (
        <MosaicDragLayer drag={drag} drop={dropViewId ? state.windows[dropViewId] : undefined} />
      ) : null}
      {splitters.map((splitter) => {
        const vertical = splitter.orientation === 'vertical';
        return (
          <div
            key={splitter.id}
            className="nx-desktop-mosaic-splitter"
            data-orientation={splitter.orientation}
            style={{
              left: vertical ? splitter.x - 3 : splitter.x,
              top: vertical ? splitter.y : splitter.y - 3,
              width: vertical ? 6 : splitter.length,
              height: vertical ? splitter.length : 6,
            }}
            onPointerDown={(event) => startSplitter(splitter, event)}
          />
        );
      })}
      {windows.length > 0 && visible.length === 0 ? (
        <div className="nx-mosaic-all-minimized" role="status">
          <EmptyState
            icon={<Minus size={22} aria-hidden="true" />}
            title={t('terminalsView.allMinimized')}
            hint={t('terminalsView.allMinimizedHint')}
          />
        </div>
      ) : null}
      <ContextMenu
        open={menu?.point ?? null}
        onClose={() => setMenu(null)}
        label={
          menu
            ? t('terminalsView.more', { name: surfaceIdentity(menu.surface) })
            : t('workspace.menu')
        }
        items={menu ? actionsFor(menu.surface, menu.point) : []}
      />
      <TerminalCustomizer target={customizing} onClose={() => setCustomizing(null)} />
    </div>
  );
};
