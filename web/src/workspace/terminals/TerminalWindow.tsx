import React from 'react';
import { isPtySurface } from '../../app/surfaces';
import type { WorkspaceSurface } from '../model';
import type { TerminalPanelInfo } from './terminalPanelModel';
import paletteStyles from './terminalPalette.module.scss';

const CONTROLS =
  'button, input, select, textarea, [role="button"], [role="menuitem"], .nx-desktop-window__resize';

const focusTerminal = (windowElement: HTMLElement) =>
  windowElement.querySelector<HTMLTextAreaElement>('.xterm-helper-textarea')?.focus();

/**
 * Frame of one terminal. A minimized terminal is hidden, never unmounted: its
 * xterm, connection and scrollback must survive.
 */
export const TerminalWindow: React.FC<{
  surface: WorkspaceSurface;
  viewId: string;
  info: TerminalPanelInfo;
  style: React.CSSProperties;
  hidden: boolean;
  /** Another terminal is expanded over this one. */
  covered: boolean;
  maximized: boolean;
  mosaic: boolean;
  active: boolean;
  dragging: boolean;
  dropTarget: boolean;
  accented: boolean;
  header: React.ReactNode;
  children: React.ReactNode;
  onFocusWindow: () => void;
  onResizeStart?: (event: React.PointerEvent) => void;
}> = ({
  surface,
  viewId,
  info,
  style,
  hidden,
  covered,
  maximized,
  mosaic,
  active,
  dragging,
  dropTarget,
  accented,
  header,
  children,
  onFocusWindow,
  onResizeStart,
}) => (
  <section
    id={`nx-window-${viewId}`}
    tabIndex={-1}
    className={`nx-desktop-window ${isPtySurface(surface) ? paletteStyles.palette : ''}`.trim()}
    aria-label={info.identity}
    data-view-id={viewId}
    data-kind={surface.type}
    hidden={hidden || undefined}
    inert={hidden || covered || undefined}
    data-maximized={maximized ? 'true' : 'false'}
    data-mosaic={mosaic ? 'true' : undefined}
    data-active={active ? 'true' : undefined}
    data-dragging={dragging ? 'true' : undefined}
    data-drop-target={dropTarget ? 'true' : undefined}
    data-accented={accented ? 'true' : undefined}
    data-attention={info.state === 'needs_user' ? 'true' : undefined}
    style={style}
    onPointerDownCapture={(event) => {
      onFocusWindow();
      const frame = event.currentTarget;
      if (!(event.target instanceof Element) || event.target.closest(CONTROLS)) return;
      window.requestAnimationFrame(() => focusTerminal(frame));
    }}
    onFocus={(event) => {
      if (event.target === event.currentTarget) focusTerminal(event.currentTarget);
    }}
  >
    {header}
    <div className="nx-desktop-window__body">{children}</div>
    {onResizeStart ? (
      <div className="nx-desktop-window__resize" aria-hidden="true" onPointerDown={onResizeStart} />
    ) : null}
  </section>
);
