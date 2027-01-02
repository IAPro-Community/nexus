import React, { useEffect, useMemo, useState } from 'react';
import {
  Gauge,
  History,
  Home,
  Layers,
  LayoutGrid,
  PanelsTopLeft,
  Settings,
  Sparkles,
  TerminalSquare,
  Workflow,
  X,
} from 'lucide-react';
import { ContextMenu, contextMenuFromEvent, type ContextMenuPoint } from '../design-system';
import {
  isSurfaceMatch,
  listStacks,
  listSurfaces,
  surfaceViewId,
  type WorkspaceStack,
  type WorkspaceSurface,
} from './model';
import { useCompactViewport } from '../shared/useCompactViewport';
import { useWorkspace } from './WorkspaceProvider';
import styles from './WorkspaceRenderer.module.scss';
import { useWorkspacePresentation } from './WorkspacePresentationProvider';
import { useTranslation } from 'react-i18next';
import { isWorkspaceWindowSurface } from '../app/surfaces';
import { TerminalsHost } from './terminals/TerminalsHost';

const PRODUCT_TAB_ICONS: Record<
  string,
  React.ComponentType<{ size?: number; strokeWidth?: number }>
> = {
  overview: Home,
  terminals: TerminalSquare,
  work: Sparkles,
  missions: Workflow,
  agents: PanelsTopLeft,
  settings: Settings,
  resources: Gauge,
  sessions: History,
  projects: LayoutGrid,
};

const isPinnedProductTab = (surface: WorkspaceSurface) =>
  surface.closable === false ||
  surface.type === 'overview' ||
  surface.type === 'terminals' ||
  surface.type === 'work';

export type RunningTerminal = { id: string; title: string; open: () => void };

export type WorkspaceCreateActions = {
  /** Terminals of this project that are running, open here or not. */
  running?: RunningTerminal[];
  projectId?: string;
  onNewAgent?: () => void;
  onNewAISession?: () => void;
  onNewBrowser?: () => void;
  onReview?: () => void;
  onProjectShell?: () => void;
  restorableCount?: number;
  restoringWorkspace?: boolean;
  onRestoreWorkspace?: () => void;
};

interface WorkspaceRendererProps {
  renderSurface: (surface: WorkspaceSurface) => React.ReactNode;
  onRequestClose?: (surface: WorkspaceSurface) => void;
  onActivateSurface?: (surface: WorkspaceSurface) => void;
  createActions?: WorkspaceCreateActions;
}

/**
 * Memoized on a shallow comparison: the renderer re-renders on every
 * presentation change (z-index, drag, focus), and an inline `renderSurface`
 * from the app shell would otherwise invalidate every mounted surface on each
 * of those updates. The callback identity only changes with its own
 * dependencies, so a shallow compare is enough here.
 */
const WorkspaceRendererImpl: React.FC<WorkspaceRendererProps> = ({
  renderSurface,
  onRequestClose,
  onActivateSurface,
  createActions,
}) => {
  const workspace = useWorkspace();
  const presentation = useWorkspacePresentation();
  const compact = useCompactViewport();
  const surfaces = useMemo(() => listSurfaces(workspace.model.root), [workspace.model.root]);
  const floatingSurfaces = useMemo(() => surfaces.filter(isWorkspaceWindowSurface), [surfaces]);
  const surfaceSignature = floatingSurfaces.map(surfaceViewId).join('|');
  const windowSignature = Object.keys(presentation.state.windows).sort().join('|');

  useEffect(() => {
    if (surfaceSignature !== windowSignature) presentation.sync(floatingSurfaces);
  }, [surfaceSignature, windowSignature, floatingSurfaces, presentation]);

  const stacks = listStacks(workspace.model.root);
  const activeStack = stacks.find((stack) => stack.activeId) ?? stacks[0];

  return (
    <div
      className={compact ? 'nx-workspace nx-workspace--compact' : 'nx-workspace'}
      data-tour="workspace"
    >
      {activeStack && (
        <WorkspaceStackView
          stack={activeStack}
          compact={compact}
          renderSurface={renderSurface}
          onRequestClose={onRequestClose}
          onActivateSurface={onActivateSurface}
          createActions={createActions}
        />
      )}
    </div>
  );
};

export const WorkspaceRenderer = React.memo(WorkspaceRendererImpl);

const WorkspaceStackView: React.FC<{
  stack: WorkspaceStack;
  compact: boolean;
  renderSurface: (surface: WorkspaceSurface) => React.ReactNode;
  onRequestClose?: (surface: WorkspaceSurface) => void;
  onActivateSurface?: (surface: WorkspaceSurface) => void;
  createActions?: WorkspaceCreateActions;
}> = ({ stack, compact, renderSurface, onRequestClose, onActivateSurface, createActions }) => {
  const { t } = useTranslation();
  const { activate, close, move } = useWorkspace();
  const [draggedSurface, setDraggedSurface] = useState<string | null>(null);
  const [tabMenu, setTabMenu] = useState<{
    surface: WorkspaceSurface;
    point: ContextMenuPoint;
  } | null>(null);
  const productTabs = useMemo(() => {
    const pinnedOrder = ['overview', 'terminals', 'work'];
    return [...stack.tabs.filter((tab) => !isWorkspaceWindowSurface(tab))].sort((a, b) => {
      const ai = pinnedOrder.indexOf(a.type);
      const bi = pinnedOrder.indexOf(b.type);
      if (ai === -1 && bi === -1) return 0;
      if (ai === -1) return 1;
      if (bi === -1) return -1;
      return ai - bi;
    });
  }, [stack.tabs]);
  const ptyTabs = useMemo(() => stack.tabs.filter(isWorkspaceWindowSurface), [stack.tabs]);
  const activeRaw = stack.tabs.find((tab) => isSurfaceMatch(tab, stack.activeId));
  // If a PTY was left as activeId (legacy layouts), treat the Terminais product tab as active.
  const activeProduct =
    activeRaw && !isWorkspaceWindowSurface(activeRaw)
      ? activeRaw
      : productTabs.find((tab) => tab.type === 'terminals') || productTabs[0];
  const activeId = activeProduct?.id || stack.activeId;
  // Surface isolation contract: inactive product surfaces unmount. Their React
  // portals unmount with them, so no orphan dialog/backdrop/focus-trap can leak.
  // TerminalsHost is the deliberate keep-alive exception (PTY/runtime continuity).
  const terminalsSurface = productTabs.find((tab) => tab.type === 'terminals');
  const terminalsActive = activeProduct?.type === 'terminals';
  useEffect(() => {
    setTabMenu(null);
    // If focus was inside the panel that just unmounted/hid, move it to the
    // newly active tab instead of stranding it on <body>.
    const active = document.activeElement;
    if (active && active !== document.body && !document.contains(active)) {
      document.getElementById(`nx-tab-${activeId}`)?.focus();
    } else if (active instanceof Element && active.closest?.('.nx-workspace-panel[hidden]')) {
      document.getElementById(`nx-tab-${activeId}`)?.focus();
    }
  }, [activeId]);
  const closeSurface = (surface: WorkspaceSurface) =>
    onRequestClose ? onRequestClose(surface) : close(surface.id);
  const legacyTitleKeys: Record<string, string> = {
    overview: 'nav.overview',
    work: 'nav.work',
    missions: 'nav.missions',
    terminals: 'nav.terminals',
    agents: 'nav.agents',
    maestro: 'nav.maestro',
    sessions: 'nav.sessions',
    settings: 'nav.settings',
    resources: 'nav.resources',
  };
  const displayTitle = (surface: WorkspaceSurface) => {
    const key = surface.titleKey || legacyTitleKeys[surface.type];
    return key ? t(key, surface.titleParams) : surface.title;
  };

  return (
    <section
      className={compact ? `nx-workspace-stack ${styles.phoneStack}` : 'nx-workspace-stack'}
      data-stack-id={stack.id}
      onDragOver={(event) => {
        if (event.dataTransfer.types.includes('application/x-nexus-surface'))
          event.preventDefault();
      }}
      onDrop={(event) => {
        const id = event.dataTransfer.getData('application/x-nexus-surface') || draggedSurface;
        if (id) move(id, stack.id);
        setDraggedSurface(null);
      }}
    >
      {compact ? null : (
        <header className="nx-workspace-stack__tabs">
          <div
            className="nx-workspace-tabs"
            role="tablist"
            aria-label={t('shell.openSurfaces')}
            onKeyDown={(event) => {
              // Manual activation: arrows move focus only, Enter/Space activates.
              if (
                event.key !== 'ArrowRight' &&
                event.key !== 'ArrowLeft' &&
                event.key !== 'Home' &&
                event.key !== 'End'
              )
                return;
              const tabs = Array.from(
                event.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]'),
              );
              const current = tabs.indexOf(document.activeElement as HTMLButtonElement);
              if (current === -1) return;
              event.preventDefault();
              const next =
                event.key === 'Home'
                  ? 0
                  : event.key === 'End'
                    ? tabs.length - 1
                    : (current + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length;
              tabs[next]?.focus();
            }}
          >
            {productTabs.map((surface) => {
              const TabIcon = PRODUCT_TAB_ICONS[surface.type] || Layers;
              const pinned = isPinnedProductTab(surface);
              return (
                <div
                  key={surface.id}
                  className="nx-workspace-tab__item"
                  data-active={activeId === surface.id ? 'true' : 'false'}
                >
                  <button
                    draggable={!pinned}
                    id={`nx-tab-${surface.id}`}
                    aria-controls={activeId === surface.id ? `nx-panel-${surface.id}` : undefined}
                    type="button"
                    role="tab"
                    aria-selected={activeId === surface.id}
                    data-active={activeId === surface.id ? 'true' : 'false'}
                    data-pinned={pinned ? 'true' : undefined}
                    data-kind={surface.type}
                    data-attention={surface.data?.hasAttention === 'true' ? 'true' : undefined}
                    data-unread={surface.data?.unreadAttention === 'true' ? 'true' : undefined}
                    className="nx-workspace-tab"
                    onDragStart={(event) => {
                      if (pinned) {
                        event.preventDefault();
                        return;
                      }
                      setDraggedSurface(surface.id);
                      event.dataTransfer.setData('application/x-nexus-surface', surface.id);
                      event.dataTransfer.effectAllowed = 'move';
                    }}
                    onClick={() =>
                      onActivateSurface ? onActivateSurface(surface) : activate(surface.id)
                    }
                    onContextMenu={(event) => {
                      if (surface.closable === false) return;
                      setTabMenu({ surface, point: contextMenuFromEvent(event) });
                    }}
                    onKeyDown={(event) => {
                      if (event.key === 'Delete' && surface.closable !== false) {
                        event.preventDefault();
                        closeSurface(surface);
                      }
                    }}
                  >
                    <span className="nx-workspace-tab__icon" aria-hidden="true">
                      <TabIcon size={16} strokeWidth={2.25} />
                    </span>
                    {(surface.data?.hasAttention === 'true' ||
                      surface.data?.unreadAttention === 'true') && (
                      <span
                        className="nx-workspace-tab__attention-dot"
                        data-kind={surface.data?.attentionKind || undefined}
                        data-unread={surface.data?.unreadAttention === 'true' ? 'true' : undefined}
                        role="img"
                        aria-label={t('workspace.needsAttention', 'needs attention')}
                      />
                    )}
                    <span className="nx-workspace-tab__label">{displayTitle(surface)}</span>
                  </button>
                  {surface.closable !== false && (
                    // Decorative close affordance: role=tablist may own only tabs,
                    // so the × stays out of the accessibility tree. Keyboard users
                    // close a tab with Delete or the tab context menu.
                    <span
                      className="nx-workspace-tab__close"
                      aria-hidden="true"
                      onClick={(event) => {
                        event.stopPropagation();
                        closeSurface(surface);
                      }}
                    >
                      <X size={11} />
                    </span>
                  )}
                </div>
              );
            })}
          </div>
        </header>
      )}
      <ContextMenu
        open={tabMenu?.point ?? null}
        onClose={() => setTabMenu(null)}
        label={t('workspace.menu')}
        items={
          tabMenu && tabMenu.surface.closable !== false
            ? [
                {
                  type: 'item',
                  id: 'close',
                  label: t('workspace.closeNamed', { name: displayTitle(tabMenu.surface) }),
                  danger: true,
                  icon: <X size={13} />,
                  onSelect: () => closeSurface(tabMenu.surface),
                },
              ]
            : []
        }
      />
      <div className="nx-workspace-stack__body">
        {/* On a phone a hidden terminal must not stay attached: it would keep
            the writer lease the computer needs. */}
        {terminalsSurface && (terminalsActive || !compact) && (
          <div
            role="tabpanel"
            id={`nx-panel-${terminalsSurface.id}`}
            aria-labelledby={`nx-tab-${terminalsSurface.id}`}
            hidden={!terminalsActive || undefined}
            inert={!terminalsActive || undefined}
            data-active={terminalsActive ? 'true' : 'false'}
            className="nx-workspace-panel nx-workspace-panel--terminals"
          >
            <TerminalsHost
              ptySurfaces={ptyTabs}
              renderSurface={renderSurface}
              onRequestClose={onRequestClose}
              createActions={createActions}
              active={terminalsActive}
            />
          </div>
        )}
        {activeProduct && activeProduct.type !== 'terminals' && (
          <div
            key={activeProduct.id}
            role="tabpanel"
            id={`nx-panel-${activeProduct.id}`}
            aria-labelledby={`nx-tab-${activeProduct.id}`}
            data-active="true"
            data-kind={activeProduct.type}
            className="nx-workspace-panel"
          >
            {renderSurface(activeProduct)}
          </div>
        )}
      </div>
    </section>
  );
};
