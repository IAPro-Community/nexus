import type { Terminal } from 'xterm';
import type { FitAddon } from 'xterm-addon-fit';
import { canFitTerminal, shouldSendAuthorizedTerminalResize } from './terminalFitModel';
import { resolveTerminalFontFamily, watchTerminalFontMetrics } from './terminalFont';

export interface TerminalDimensions {
  rows: number;
  cols: number;
}

export interface TerminalFitControllerOptions {
  term: Terminal;
  fit: FitAddon;
  container: HTMLElement;
  isDisposed: () => boolean;
  /** False until the transport finished its first attach. */
  isSessionReady: () => boolean;
  /** False while the workspace panel (or window) is hidden. */
  isSurfaceActive: () => boolean;
  /** Whether this client may currently resize the shared PTY (writer lease). */
  mayResize: () => boolean;
  /** Transport gate: resize frames only make sense on an open socket. */
  isTransportOpen: () => boolean;
  /** Delivers the resize to the shared PTY. */
  sendResize: (next: TerminalDimensions, force: boolean) => void;
  /** Optional extra gate (e.g. a minimized window must keep its last grid). */
  extraGate?: () => boolean;
}

/**
 * One fit/resize policy for every terminal host (review item 5). Both wrappers
 * previously duplicated the same rules with drifting details — which gate ran
 * first, who reset the last-sent grid, whether a hidden window kept its grid.
 * The controller owns: gate evaluation, fit() measurement, the xterm onResize
 * listener (the grid-changed path), the forced re-send (grid did NOT change —
 * attach/explicit redraw), font-metric watching and the 120/480ms redraw
 * pulses that unstick TUIs after history replay.
 */
export interface TerminalFitController {
  /** Measure and fit; force re-sends the grid only when it did NOT change. */
  fitAndResize: (force?: boolean) => void;
  /** Two staggered forced fits: TUIs need a second SIGWINCH-sized pulse. */
  scheduleRedrawPulse: () => void;
  /** Installs the xterm onResize listener and the font-metric watcher. */
  start: () => void;
  /** Forces the next send even when the grid matches (lease re-acquisition). */
  resetLastSentSize: () => void;
  getLastSentSize: () => TerminalDimensions;
  dispose: () => void;
}

export function createTerminalFitController(
  options: TerminalFitControllerOptions,
): TerminalFitController {
  let lastSentSize: TerminalDimensions = { rows: 0, cols: 0 };
  const timers: number[] = [];
  let resizeListener: { dispose: () => void } | undefined;
  let stopWatchingFonts: (() => void) | undefined;

  const { term, fit, container } = options;

  const deliverResize = (next: TerminalDimensions, force: boolean): boolean => {
    if (options.isDisposed() || !options.isSessionReady()) return false;
    if (!options.isSurfaceActive()) return false;
    if (!options.isTransportOpen()) return false;
    if (!shouldSendAuthorizedTerminalResize(options.mayResize(), next, lastSentSize, force)) {
      return false;
    }
    lastSentSize = next;
    options.sendResize(next, force);
    return true;
  };

  const fitAndResize = (force = false): void => {
    if (options.extraGate && !options.extraGate()) return;
    if (!options.isSurfaceActive()) return;
    if (
      !canFitTerminal({
        disposed: options.isDisposed(),
        sessionReady: options.isSessionReady(),
        terminalConnected: term.element?.isConnected === true,
        containerConnected: container.isConnected,
        width: container.clientWidth,
        height: container.clientHeight,
      })
    ) {
      return;
    }
    const previous: TerminalDimensions = { rows: term.rows, cols: term.cols };
    try {
      fit.fit();
    } catch {
      // Ignore fit measurement errors when dimensions are transiently undefined
      return;
    }
    const gridChanged = previous.rows !== term.rows || previous.cols !== term.cols;
    if (!gridChanged) {
      // fit() emits onResize for a real grid change; the xterm listener owns
      // that path. The explicit frame is only needed when the grid did NOT
      // change (attach replay, hidden-panel activation, font metrics).
      deliverResize({ rows: term.rows, cols: term.cols }, true);
    }
  };

  const scheduleRedrawPulse = (): void => {
    if (options.extraGate && !options.extraGate()) return;
    // After history replay, TUI agents need a second SIGWINCH-sized pulse or
    // the screen stays on a stale "thinking" frame from the ring buffer.
    timers.push(window.setTimeout(() => fitAndResize(true), 120));
    timers.push(window.setTimeout(() => fitAndResize(true), 480));
  };

  return {
    fitAndResize,
    scheduleRedrawPulse,
    start: () => {
      if (resizeListener) return;
      // Resize handling — FitAddon.fit triggers onResize for real size changes.
      resizeListener = term.onResize(({ rows, cols }) => {
        if (options.isDisposed()) return;
        deliverResize({ rows, cols }, false);
      });
      stopWatchingFonts = watchTerminalFontMetrics(() => {
        if (options.isDisposed()) return;
        const family = resolveTerminalFontFamily(container);
        if (term.options.fontFamily !== family) term.options.fontFamily = family;
        fitAndResize(true);
      });
    },
    resetLastSentSize: () => {
      lastSentSize = { rows: 0, cols: 0 };
    },
    getLastSentSize: () => lastSentSize,
    dispose: () => {
      timers.forEach((timer) => window.clearTimeout(timer));
      timers.length = 0;
      try {
        resizeListener?.dispose();
      } catch {
        // ignore
      }
      resizeListener = undefined;
      try {
        stopWatchingFonts?.();
      } catch {
        // ignore
      }
      stopWatchingFonts = undefined;
    },
  };
}
