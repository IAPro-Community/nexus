import React, { useEffect, useRef, useState } from 'react';
import { Columns2, Paintbrush, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { ContextMenu, type ContextMenuItem, type ContextMenuPoint } from '../../design-system';
import { isPtySurface } from '../../app/surfaces';
import { surfaceViewId, type WorkspaceSurface } from '../model';
import { resolveTerminalSplitViews, type TerminalSplitOrientation } from '../presentation';
import splitStyles from '../TerminalSplit.module.scss';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { SplitDivider } from './SplitDivider';
import { TerminalCustomizer, customizeTarget, type CustomizeTarget } from './TerminalCustomizer';
import { surfaceIdentity } from './terminalPanelModel';
import styles from './TerminalsHost.module.scss';
import paletteStyles from './terminalPalette.module.scss';
import { TerminalTabStrip } from './TerminalTabStrip';
import { TerminalWindowMenu } from './TerminalWindowMenu';
import { typedAgentMenuItems } from './typedAgentMenuItem';
import { TypedAgentBadge } from './TypedAgentBadge';

/** One terminal at a time, or two sharing the area. */
export const TerminalTabs: React.FC<{
  surfaces: WorkspaceSurface[];
  renderSurface: (surface: WorkspaceSurface) => React.ReactNode;
  onRequestClose?: (surface: WorkspaceSurface) => void;
  active: boolean;
  /** Null shows one terminal at a time. */
  splitOrientation: TerminalSplitOrientation | null;
}> = ({ surfaces, renderSurface, onRequestClose, active, splitOrientation }) => {
  const { t } = useTranslation();
  const presentation = useWorkspacePresentation();
  const { state } = presentation;
  const areaRef = useRef<HTMLDivElement>(null);
  const [customizing, setCustomizing] = useState<CustomizeTarget | null>(null);
  const [menu, setMenu] = useState<{
    surface: WorkspaceSurface;
    point: ContextMenuPoint;
  } | null>(null);
  const split = splitOrientation !== null;
  const focused =
    surfaces.find((surface) => surfaceViewId(surface) === state.activePtyViewId) ?? surfaces[0];
  const views = resolveTerminalSplitViews(state, surfaces.map(surfaceViewId));

  // Menus live in document.body: they must not outlive the hidden panel.
  useEffect(() => {
    if (active) return;
    setCustomizing(null);
    setMenu(null);
  }, [active]);

  const select = (surface: WorkspaceSurface) => {
    const viewId = surfaceViewId(surface);
    if (split && viewId !== views.primary && viewId !== views.secondary) {
      presentation.setSplitPrimary(viewId);
    }
    presentation.setActivePty(viewId);
  };

  const nameOf = (surface: WorkspaceSurface) =>
    surfaceIdentity(surface, state.windows[surfaceViewId(surface)]?.customTitle);

  const actionsFor = (surface: WorkspaceSurface, point?: ContextMenuPoint): ContextMenuItem[] => {
    const viewId = surfaceViewId(surface);
    const items: ContextMenuItem[] = [
      ...typedAgentMenuItems(surface, t),
      {
        type: 'item',
        id: 'customize',
        label: t('workspace.windowCustomize'),
        icon: <Paintbrush size={15} aria-hidden="true" />,
        onSelect: () => setCustomizing(customizeTarget(viewId, point)),
      },
    ];
    if (split && viewId !== views.primary && viewId !== views.secondary) {
      items.push({
        type: 'item',
        id: 'split-secondary',
        label: t('workspace.showInSecondPane'),
        icon: <Columns2 size={15} aria-hidden="true" />,
        onSelect: () => presentation.setSplitSecondary(viewId),
      });
    }
    if (surface.closable !== false && onRequestClose) {
      items.push(
        { type: 'separator', id: 'sep-close' },
        {
          type: 'item',
          id: 'close',
          label: t('workspace.closeNamed', { name: nameOf(surface) }),
          danger: true,
          icon: <X size={15} aria-hidden="true" />,
          onSelect: () => onRequestClose(surface),
        },
      );
    }
    return items;
  };

  return (
    <div className="nx-terminals-inner-tabs">
      <div className={styles.tabRow}>
        <TerminalTabStrip
          surfaces={surfaces}
          focusedId={focused?.id ?? ''}
          onSelect={select}
          onMenu={(surface, point) => {
            if (!split) select(surface);
            setMenu({ surface, point });
          }}
          onClose={onRequestClose}
        />
        {focused ? <TypedAgentBadge surface={focused} name={nameOf(focused)} /> : null}
        {focused ? (
          <TerminalWindowMenu
            viewId={surfaceViewId(focused)}
            name={nameOf(focused)}
            items={actionsFor(focused)}
          />
        ) : null}
      </div>
      <div
        ref={areaRef}
        className={`nx-terminals-inner-panels ${split ? splitStyles.splitPanels : ''}`.trim()}
        data-orientation={splitOrientation ?? undefined}
        style={
          split
            ? {
                ['--nx-terminal-split-ratio' as string]: `${Math.round(state.splitRatio * 100)}%`,
              }
            : undefined
        }
      >
        {surfaces.map((surface) => {
          const viewId = surfaceViewId(surface);
          const pane = viewId === views.primary ? 'primary' : 'secondary';
          const visible = split
            ? viewId === views.primary || viewId === views.secondary
            : surface.id === focused?.id;
          return (
            <div
              key={surface.id}
              role="tabpanel"
              id={`nx-pty-panel-${surface.id}`}
              aria-labelledby={`nx-pty-tab-${surface.id}`}
              hidden={!visible || undefined}
              inert={!visible || undefined}
              className={[
                'nx-workspace-panel',
                split ? splitStyles.splitPane : '',
                isPtySurface(surface) ? paletteStyles.palette : '',
              ]
                .filter(Boolean)
                .join(' ')}
              data-pane={split && visible ? pane : undefined}
              data-active={visible ? 'true' : 'false'}
              data-focused={split && surface.id === focused?.id ? 'true' : undefined}
              onPointerDownCapture={() => {
                if (split && visible && state.activePtyViewId !== viewId) {
                  presentation.setActivePty(viewId);
                }
              }}
            >
              {renderSurface(surface)}
            </div>
          );
        })}
        {splitOrientation && views.secondary ? (
          <SplitDivider areaRef={areaRef} orientation={splitOrientation} />
        ) : null}
      </div>
      <ContextMenu
        open={menu?.point ?? null}
        onClose={() => setMenu(null)}
        label={menu ? t('terminalsView.more', { name: nameOf(menu.surface) }) : t('workspace.menu')}
        items={menu ? actionsFor(menu.surface, menu.point) : []}
      />
      <TerminalCustomizer target={customizing} onClose={() => setCustomizing(null)} />
    </div>
  );
};
