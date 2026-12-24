import { useCallback, useEffect, useRef, useState } from 'react';
import { NexusRequestError, api, getWebSocketEndpoint } from '../../api';
import { isLiveRuntimeState } from '../../nexus/agentTerminalModel';
import { createTerminalBundle, type TerminalBundle } from '../../nexus/terminalFactory';
import { resetTerminalForReplay } from '../../nexus/terminalOutput';
import {
  PhoneTerminalConnection,
  type PhoneTerminalFate,
  type PhoneTerminalStatus,
  type TerminalSize,
} from './phoneTerminalConnection';
import { PhoneTerminalViewport } from './phoneTerminalViewport';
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
    if (error instanceof NexusRequestError) {
      if (error.status === 404) return 'ended';
      if (error.status === 401 || error.status === 403) return 'revoked';
    }
    return 'retry';
  }
}

export function usePhoneTerminal(runtimeId: string, onRuntimeChanged: (runtimeId: string) => void) {
  const frameRef = useRef<HTMLDivElement>(null);
  const stageRef = useRef<HTMLDivElement>(null);
  const hostRef = useRef<HTMLDivElement>(null);
  const bundleRef = useRef<TerminalBundle | null>(null);
  const viewportRef = useRef<PhoneTerminalViewport | null>(null);
  const connectionRef = useRef<PhoneTerminalConnection | null>(null);
  const [status, setStatus] = useState<PhoneTerminalStatus>('connecting');
  const [whole, setWhole] = useState(false);
  const onRuntimeChangedRef = useRef(onRuntimeChanged);
  onRuntimeChangedRef.current = onRuntimeChanged;

  useEffect(() => {
    const frame = frameRef.current;
    const stage = stageRef.current;
    const host = hostRef.current;
    if (!frame || !stage || !host) return;
    setStatus('connecting');
    // The text box and the key row are the only way in: xterm's own hidden
    // field loses characters with the predictive keyboards of phones.
    const bundle = createTerminalBundle({
      container: host,
      fontSize: PHONE_FONT_SIZE,
      disableStdin: true,
    });
    const { term, fit } = bundle;
    if (term.textarea) {
      // A tap on the drawing would focus it and raise the keyboard for nothing.
      term.textarea.inputMode = 'none';
      term.textarea.readOnly = true;
      term.textarea.tabIndex = -1;
    }
    const viewport = new PhoneTerminalViewport(term, frame, stage, host, setWhole);
    bundleRef.current = bundle;
    viewportRef.current = viewport;
    let typing = false;
    let computerSize: TerminalSize | null = null;
    let settle = 0;
    let hiddenAt = 0;

    const layout = () => {
      viewport.native = typing;
      if (typing) {
        viewport.layout();
        const next = fit.proposeDimensions();
        if (next?.cols && next.rows) {
          term.resize(next.cols, next.rows);
          connection.resize({ rows: next.rows, cols: next.cols });
        }
      } else {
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
        const changed = typing !== (next === 'typing');
        typing = next === 'typing';
        setStatus(next);
        if (changed) {
          layout();
          viewport.showEnd();
        }
      },
      onReset: () => resetTerminalForReplay(term),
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
    });
    connectionRef.current = connection;
    layout();
    connection.open();

    const observer = new ResizeObserver(() => {
      window.clearTimeout(settle);
      settle = window.setTimeout(layout, RESIZE_SETTLE_MS);
    });
    observer.observe(frame);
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

  return {
    frameRef,
    stageRef,
    hostRef,
    status,
    whole,
    send,
    modes: useCallback((): TerminalModes => bundleRef.current?.term.modes ?? NO_MODES, []),
    acquire: useCallback(() => connectionRef.current?.acquire(), []),
    release: useCallback(() => connectionRef.current?.release(), []),
    retry: useCallback(() => connectionRef.current?.resume(), []),
    toggleWhole: useCallback((next: boolean) => viewportRef.current?.toggleWhole(next), []),
  };
}
