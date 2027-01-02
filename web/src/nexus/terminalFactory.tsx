import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { registerSessionFileLinks, type SessionRef } from './sessionFileLinks';
import { SearchAddon } from 'xterm-addon-search';
import { DEFAULT_TERMINAL_SCROLLBACK, getTerminalTheme } from './terminalSettings';
import { resolveTerminalFontFamily } from './terminalFont';
import {
  createTerminalKeyEventHandler,
  createWrappedUrlLinkProvider,
  defaultWriteClipboard,
} from '../components/terminalLinks';

export interface TerminalFactoryOptions {
  /** With it, changed files cited in the output open in the review. */
  session?: () => SessionRef;
  container: HTMLElement;
  /** Initial font size from the shared settings store. */
  fontSize: number;
  /**
   * View-only panes disable input entirely; interactive agent terminals keep
   * input enabled and gate it per lease frame instead.
   */
  disableStdin: boolean;
  /** Opens the scrollback search bar (Ctrl+F / toolbar). */
  onOpenSearch?: () => void;
  /** Shift+Enter: send a line feed through the host's own input path. */
  onNewline?: () => void;
}

export interface TerminalBundle {
  term: Terminal;
  fit: FitAddon;
  search: SearchAddon;
  /** Disposables that must run before term.dispose() on unmount. */
  dispose: () => void;
}

/**
 * Single construction path for every xterm instance (review item 5: the two
 * terminal wrappers duplicated setup and drifted — one gained search, the
 * other kept a different lineHeight and cursor style). Options that differ
 * between the hosts stay explicit; everything else comes from this module so
 * theme, fonts, scrollback, link provider and keyboard semantics can never
 * diverge again.
 */
export function createTerminalBundle(options: TerminalFactoryOptions): TerminalBundle {
  const { container, fontSize, disableStdin, onOpenSearch, onNewline, session } = options;

  const term = new Terminal({
    // Search marks its matches with decorations, which xterm gates behind this.
    allowProposedApi: true,
    disableStdin,
    // Block cursor + blink are the shared house style; TUIs read better with
    // a solid block than with a thin bar at small font sizes.
    cursorBlink: true,
    cursorStyle: 'block',
    lineHeight: 1.2,
    fontSize,
    fontFamily: resolveTerminalFontFamily(container),
    theme: getTerminalTheme(),
    scrollback: DEFAULT_TERMINAL_SCROLLBACK,
  });

  term.attachCustomKeyEventHandler(
    createTerminalKeyEventHandler(term, defaultWriteClipboard, onOpenSearch, undefined, onNewline),
  );
  const linkProviderDisposable = term.registerLinkProvider(createWrappedUrlLinkProvider(term));
  // Disposed with the terminal.
  if (session) registerSessionFileLinks(term, session);

  const fit = new FitAddon();
  term.loadAddon(fit);
  const search = new SearchAddon();
  term.loadAddon(search);
  term.open(container);

  return {
    term,
    fit,
    search,
    dispose: () => {
      try {
        linkProviderDisposable.dispose();
      } catch {
        // already disposed with the terminal
      }
      try {
        search.dispose();
      } catch {
        // ignore
      }
      try {
        fit.dispose();
      } catch {
        // ignore
      }
      // xterm adjusts its scroll area on a timer and on the next frame and
      // cancels neither: torn down before them, it reads a screen that is
      // gone. The element leaves the page now, the instance after that frame.
      term.element?.remove();
      window.setTimeout(() =>
        window.requestAnimationFrame(() => {
          try {
            term.dispose();
          } catch {
            // ignore
          }
        }),
      );
    },
  };
}
