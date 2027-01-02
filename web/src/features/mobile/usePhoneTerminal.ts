import { watchTerminalFontMetrics } from '../../nexus/terminalFont';
import { useCallback, useEffect, useRef, useState } from 'react';
import { NexusRequestError, api, getWebSocketEndpoint } from '../../api';
import { isLiveRuntimeState } from '../../nexus/agentTerminalModel';
import { createTerminalBundle, type TerminalBundle } from '../../nexus/terminalFactory';
import { resetTerminalForReplay } from '../../nexus/terminalOutput';
import {
  PhoneTerminalConnection,
  phoneTerminalFateFromStatus,
  type PhoneDelivery,
  type PhoneTerminalPromotion,
  type PhoneTerminalFate,
  type PhoneTerminalStatus,
  type TerminalSize,
} from './phoneTerminalConnection';
import { setPhoneInputMode } from './phoneTerminalInput';
import {
  PhoneTerminalViewport,
  keyboardWatcher,
  typingGrid,
  readTerminalCopyText,
  readTerminalScrollbackLines,
} from './phoneTerminalViewport';
import type { TerminalModes } from './terminalKeys';

const PHONE_FONT_SIZE = 13;
const RESIZE_SETTLE_MS = 120;
/** A phone that slept this long may hold a socket the network already lost. */
const STALE_AFTER_MS = 10_000;

const NO_MODES: TerminalModes = { applicationCursorKeysMode: false, bracketedPasteMode: false };

async function fateOf(runtimeId: string): Promise<PhoneTerminalFate> {
  try {
    const { session } = await api.getRuntime(runtimeId);
    return isLiveRuntimeState(session.state) || session.state === 'DETACHED' ? 'retry' : 'ended';
  } catch (error) {
    if (error instanceof NexusRequestError) return phoneTerminalFateFromStatus(error.status);
    return 'retry';
  }
}

export function usePhoneTerminal(
  runtimeId: string,
  onRuntimeChanged: (runtimeId: string) => void,
  handlePromotion?: (promotion: PhoneTerminalPromotion) => void,
) {
  const frameRef = useRef<HTMLDivElement>(null);
  const stageRef = useRef<HTMLDivElement>(null);
  const hostRef = useRef<HTMLDivElement>(null);
  const bundleRef = useRef<TerminalBundle | null>(null);
  const viewportRef = useRef<PhoneTerminalViewport | null>(null);
  const connectionRef = useRef<PhoneTerminalConnection | null>(null);
  const [status, setStatus] = useState<PhoneTerminalStatus>('connecting');
  const [whole, setWhole] = useState(false);
  const [canZoom, setCanZoom] = useState(false);
  const [scrolledUp, setScrolledUp] = useState(false);
  const [promotion, setPromotion] = useState<PhoneTerminalPromotion | null>(null);
  const [errorCode, setErrorCode] = useState('');
  const onRuntimeChangedRef = useRef(onRuntimeChanged);
  onRuntimeChangedRef.current = onRuntimeChanged;
  const handlePromotionRef = useRef(handlePromotion);
  handlePromotionRef.current = handlePromotion;

  useEffect(() => {
    const frame = frameRef.current;
    const stage = stageRef.current;
    const host = hostRef.current;
    if (!frame || !stage || !host) return;
    setStatus('connecting');
    setScrolledUp(false);
    // The observer cannot raise the keyboard or send terminal data.
    const bundle = createTerminalBundle({
      container: host,
      fontSize: PHONE_FONT_SIZE,
      disableStdin: true,
    });
    const { term, fit } = bundle;
    setPhoneInputMode(term, false);
    let typing = false;
    const sendAlternateScroll = (lines: number): boolean => {
      if (!typing) return false;
      const steps = Math.min(5, Math.max(1, Math.abs(Math.trunc(lines))));
      const up = lines < 0;
      const tracking = term.modes?.mouseTrackingMode;
      if (tracking && tracking !== 'none') {
        const button = up ? 64 : 65;
        return connection.send(`\x1b[<${button};1;1M`.repeat(steps));
      }
      const prefix = term.modes?.applicationCursorKeysMode ? '\x1bO' : '\x1b[';
      const dir = up ? 'A' : 'B';
      return connection.send(`${prefix}${dir}`.repeat(steps));
    };
    const viewport = new PhoneTerminalViewport(
      term,
      frame,
      stage,
      host,
      (isWhole, zoomable) => {
        setWhole(isWhole);
        if (zoomable !== undefined) setCanZoom(zoomable);
      },
      () => {
        if (typing && !term.options.disableStdin && !term.hasSelection()) term.focus();
      },
      setScrolledUp,
      sendAlternateScroll,
    );
    bundleRef.current = bundle;
    viewportRef.current = viewport;
    let computerSize: TerminalSize | null = null;
    let ownSize: TerminalSize | null = null;
    const keyboardOpen = keyboardWatcher();
    let settle = 0;
    let hiddenAt = 0;

    const layout = () => {
      viewport.native = typing;
      const covered = keyboardOpen();
      if (typing) {
        viewport.layout();
        const next = fit.proposeDimensions();
        if (next?.cols && next.rows) {
          const grid = typingGrid(ownSize, next, covered);
          if (grid.cols !== ownSize?.cols || grid.rows !== ownSize.rows) {
            ownSize = grid;
            term.resize(grid.cols, grid.rows);
            connection.resize(grid);
          }
          requestAnimationFrame(() => viewport.fitGrid());
        }
      } else {
        ownSize = null;
        if (computerSize) term.resize(computerSize.cols, computerSize.rows);
        // xterm sizes its screen in the next frame.
        requestAnimationFrame(() => viewport.layout());
      }
    };

    const connection = new PhoneTerminalConnection({
      createSocket: () =>
        new WebSocket(
          getWebSocketEndpoint(
            `/api/v1/runtimes/${encodeURIComponent(runtimeId)}/terminal?mode=observe`,
          ),
        ),
      fate: () => fateOf(runtimeId),
      onStatus: (next) => {
        // Control may be granted after the user has switched apps.
        if (next === 'typing' && document.hidden) {
          connection.release();
          return;
        }
        const changed = typing !== (next === 'typing');
        typing = next === 'typing';
        if (!typing) {
          connection.takePromotion();
          setPromotion(null);
        }
        setStatus(next);
        if (changed) {
          layout();
          viewport.showEnd();
        }
      },
      onReset: () => {
        setErrorCode('');
        resetTerminalForReplay(term);
      },
      onOutput: (data) => term.write(data),
      onSize: (size) => {
        // While typing, the size in use is this phone's own.
        if (typing) return;
        const first = computerSize === null;
        computerSize = size;
        layout();
        if (first) requestAnimationFrame(() => viewport.showEnd());
      },
      onRuntimeChanged: (next) => onRuntimeChangedRef.current(next),
      onPromotion: (next) => {
        setPromotion(next);
        handlePromotionRef.current?.(next);
      },
      onError: setErrorCode,
    });
    connectionRef.current = connection;
    layout();
    connection.open();

    const observer = new ResizeObserver(() => {
      window.clearTimeout(settle);
      settle = window.setTimeout(layout, RESIZE_SETTLE_MS);
    });
    observer.observe(frame);
    // A font that arrives late changes the size of every letter.
    const unwatchFont = watchTerminalFontMetrics(layout);
    const leave = () => {
      hiddenAt = Date.now();
      connection.release();
    };
    const visibility = () => {
      if (document.hidden) leave();
      else if (hiddenAt && Date.now() - hiddenAt > STALE_AFTER_MS) connection.resume();
      else connection.resumeIfLost();
    };
    const online = () => connection.resumeIfLost();
    document.addEventListener('visibilitychange', visibility);
    window.addEventListener('pagehide', leave);
    window.addEventListener('online', online);

    return () => {
      document.removeEventListener('visibilitychange', visibility);
      window.removeEventListener('pagehide', leave);
      window.removeEventListener('online', online);
      window.clearTimeout(settle);
      observer.disconnect();
      unwatchFont();
      connection.dispose();
      viewport.dispose();
      bundle.dispose();
      connectionRef.current = null;
      viewportRef.current = null;
      bundleRef.current = null;
    };
  }, [runtimeId]);

  const send = useCallback((data: string) => {
    const sent = connectionRef.current?.send(data) ?? false;
    if (sent) viewportRef.current?.showEnd();
    return sent;
  }, []);

  const deliver = useCallback(async (data: string): Promise<PhoneDelivery> => {
    const outcome = (await connectionRef.current?.deliver(data)) ?? 'unsent';
    if (outcome === 'delivered') viewportRef.current?.showEnd();
    return outcome;
  }, []);

  return {
    deliver,
    bundleRef,
    frameRef,
    stageRef,
    hostRef,
    status,
    whole,
    canZoom,
    scrolledUp,
    promotion,
    errorCode,
    send,
    scrollToEnd: useCallback(() => viewportRef.current?.showEnd(), []),
    scrollPage: useCallback(
      (direction: -1 | 1) => viewportRef.current?.scrollPage(direction) ?? false,
      [],
    ),
    answerPromotion: useCallback((answer: 'y' | 'n') => {
      return connectionRef.current?.answerPromotion(answer) ?? false;
    }, []),
    cancelMissionAdmission: useCallback(() => {
      return connectionRef.current?.cancelMissionAdmission() ?? false;
    }, []),
    dismissPromotion: useCallback(() => {
      connectionRef.current?.takePromotion();
      setPromotion(null);
    }, []),
    modes: useCallback((): TerminalModes => bundleRef.current?.term.modes ?? NO_MODES, []),
    acquire: useCallback(() => {
      setErrorCode('');
      return connectionRef.current?.acquire() ?? false;
    }, []),
    copyText: useCallback(() => readTerminalCopyText(bundleRef.current?.term), []),
    scrollbackLines: useCallback(
      (maxLines = 500) => readTerminalScrollbackLines(bundleRef.current?.term, maxLines),
      [],
    ),
    release: useCallback(() => connectionRef.current?.release(), []),
    retry: useCallback(() => connectionRef.current?.resume(), []),
    takePromotion: useCallback(() => {
      const next = connectionRef.current?.takePromotion() ?? null;
      return next;
    }, []),
    toggleWhole: useCallback((next: boolean) => viewportRef.current?.toggleWhole(next), []),
  };
}
