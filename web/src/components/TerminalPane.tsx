import React, { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Terminal } from 'xterm';
import type { FitAddon } from 'xterm-addon-fit';
import type { SearchAddon } from 'xterm-addon-search';
import { Button } from '../design-system';
import { createTerminalBundle } from '../nexus/terminalFactory';
import {
  Shield,
  ShieldAlert,
  XSquare,
  Pencil,
  Check,
  Play,
  RefreshCw,
  TerminalSquare,
  Unplug,
  Minus,
  Plus,
  ArrowDown,
  Search,
} from 'lucide-react';
import { ProtocolScrubber, decodeTerminalSocketEnvelope } from '../nexus/terminalProtocol';
import { refreshTerminalAfterActivation, streamTerminalOutput } from '../nexus/terminalOutput';
import { createTerminalFitController } from '../nexus/terminalFitController';
import { mayTakeFocus } from '../nexus/terminalFocus';
import { scheduleTerminalRetry, terminalRetryDelay } from '../nexus/terminalRetry';
import { observeTerminalPaneResize } from './terminalPaneResize';
import { applyTerminalPaneLease } from './terminalPaneLease';
import {
  TERMINAL_CONNECT_TIMEOUT_MS,
  clearTerminalMissionRecovery,
  promotionMatchesRecovery,
  readTerminalMissionRecovery,
  writeTerminalMissionRecovery,
} from '../nexus/agentTerminalModel';
import {
  adjustTerminalFontSize,
  getStoredTerminalFontSize,
  resetTerminalFontSize,
  shouldAutoScrollToBottom,
  storeTerminalFontSize,
  subscribeTerminalFontSize,
} from '../nexus/terminalSettings';
import { consumePtyOutputForChrome, extractOscTitle } from '../workspace/ptyLiveChrome';
import { usePtyLiveChromeOptional } from '../workspace/PtyLiveChromeContext';
import { getWebSocketEndpoint } from '../api';
import {
  shouldAutoScrollToBottomOnInput,
  shouldForwardTerminalInput,
  stripEmbeddedTerminalMetadata,
  terminalTraceShape,
} from '../nexus/terminalInput';
import { VoiceCaptureButton } from '../features/voice/VoiceCaptureButton';
import { sendVoiceTranscriptToTerminal } from '../features/voice/terminalVoice';
import { TerminalActionDialog } from '../nexus/TerminalActionDialog';
import styles from './TerminalPane.module.scss';

interface TerminalPaneProps {
  runtimeId: string;
  title?: string;
  provider: string;
  profile: string;
  /** Desktop mosaic titlebar already shows identity — skip the inner header. */
  hideHeader?: boolean;
  /** Workspace view id so Janelas/Mosaico can mirror OSC settitle. */
  liveTitleKey?: string;
  /** True when the backend confirms this runtime process is no longer alive. */
  hostDefinitelyDead?: boolean;
  /** True while automatic workspace restore is actively replacing this runtime. */
  restoring?: boolean;
  /** Optional pinned startup command executed on shell restore. */
  startupCommand?: string;
  onConfigureStartupCommand?: () => void;
  onUpdateTitle?: (id: string, newTitle: string) => void | Promise<void>;
  onClose?: () => void;
  onRestart?: () => void | Promise<void>;
}

export const TerminalPane: React.FC<TerminalPaneProps> = ({
  runtimeId,
  title,
  provider,
  profile,
  hideHeader = false,
  liveTitleKey,
  hostDefinitelyDead = false,
  restoring = false,
  startupCommand,
  onConfigureStartupCommand,
  onUpdateTitle,
  onClose,
  onRestart,
}) => {
  const recoveryScope = `runtime:${runtimeId}`;
  const [initialRecovery] = useState(() => readTerminalMissionRecovery(recoveryScope));
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const fitAddonRef = useRef<FitAddon | null>(null);
  const searchAddonRef = useRef<SearchAddon | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const liveChrome = usePtyLiveChromeOptional();
  const liveTitleKeyRef = useRef(liveTitleKey);
  liveTitleKeyRef.current = liveTitleKey;
  const liveChromeRef = useRef(liveChrome);
  const { t } = useTranslation();
  const tRef = useRef(t);
  tRef.current = t;
  const ptyChromeRef = useRef({ title: '', questionnaire: false });

  const [role, setRole] = useState<'CONTROL' | 'VIEW_ONLY'>('VIEW_ONLY');
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [promotionStatus, setPromotionStatus] = useState<string>(() =>
    initialRecovery?.noticeKey ? t(initialRecovery.noticeKey) : '',
  );
  const [promotionPrompt, setPromotionPrompt] = useState('');
  const [missionAdmissionInProgress, setMissionAdmissionInProgress] = useState(false);
  const [recoverablePrompt, setRecoverablePrompt] = useState(() => initialRecovery?.prompt || '');
  const admissionPromptRef = useRef('');
  const admissionPromptIdRef = useRef('');
  const recoverablePromptRef = useRef(initialRecovery?.prompt || '');
  const recoverablePromptIdRef = useRef(initialRecovery?.id || '');
  const recoveryNoticeKeyRef = useRef(initialRecovery?.noticeKey || '');
  const [isEditingTitle, setIsEditingTitle] = useState(false);
  const [customTitle, setCustomTitle] = useState(title || '');
  const [ptyTitle, setPtyTitle] = useState('');
  const [disconnected, setDisconnected] = useState(false);
  const [connecting, setConnecting] = useState(true);
  const [diagnosticCode, setDiagnosticCode] = useState('');
  const [restarting, setRestarting] = useState(false);
  const [connectNonce, setConnectNonce] = useState(0);
  // Survive the reattach, which rebuilds the terminal.
  const reconnectRef = useRef({ attempt: 0, wasLive: false });
  const [fontSize, setFontSize] = useState<number>(() => getStoredTerminalFontSize());
  // The size a new or rebuilt terminal starts with follows the latest choice.
  const fontSizeRef = useRef(fontSize);
  fontSizeRef.current = fontSize;
  const [isScrolledUp, setIsScrolledUp] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [searchCaseSensitive, setSearchCaseSensitive] = useState(false);

  useEffect(() => {
    return subscribeTerminalFontSize((newSize) => {
      setFontSize(newSize);
    });
  }, []);

  useEffect(() => {
    const term = termRef.current;
    if (!term) return;
    term.options.fontSize = fontSize;
    const element = containerRef.current;
    const panel = element?.closest<HTMLElement>('.nx-workspace-panel');
    if (!element?.isConnected || element.clientWidth === 0 || element.clientHeight === 0) return;
    if (panel && panel.dataset.active !== 'true') return;
    try {
      fitAddonRef.current?.fit();
    } catch {
      // Ignore fit measurement errors during transition
    }
  }, [fontSize]);

  useEffect(() => {
    setCustomTitle(title || '');
  }, [title]);

  useEffect(() => {
    const key = liveTitleKey;
    const chrome = liveChromeRef.current;
    return () => {
      if (key) chrome?.clearLive(key);
    };
  }, [liveTitleKey]);

  const handleSaveTitle = async () => {
    const next = customTitle.trim();
    if (!next) return;
    try {
      await onUpdateTitle?.(runtimeId, next);
      setCustomTitle(next);
      setIsEditingTitle(false);
      setErrorMsg('');
    } catch (error) {
      setErrorMsg(error instanceof Error ? error.message : String(error));
    }
  };

  useEffect(() => {
    const terminalContainer = containerRef.current;
    if (!terminalContainer) return;
    if (hostDefinitelyDead && connectNonce === 0) {
      if (restoring) {
        setConnecting(true);
        setDisconnected(false);
        setDiagnosticCode('');
        setErrorMsg('');
      } else {
        setConnecting(false);
        setDisconnected(true);
        setDiagnosticCode('TERMINAL_HOST_NOT_RUNNING');
        setErrorMsg(tRef.current('terminal.hostNotRunning'));
      }
      return;
    }
    if (recoveryNoticeKeyRef.current) {
      setPromotionStatus(tRef.current(recoveryNoticeKeyRef.current));
    }
    setConnecting(true);
    setDisconnected(false);
    setDiagnosticCode('');
    setErrorMsg('');
    setMissionAdmissionInProgress(false);
    setPromotionPrompt('');
    let cancelRetry = () => {};

    // Shared construction path (review item 5): theme, fonts, scrollback,
    // link provider, search addon and keyboard semantics come from
    // terminalFactory so the two hosts cannot drift again.
    let sendNewline = () => {};
    const bundle = createTerminalBundle({
      onNewline: () => sendNewline(),
      container: terminalContainer,
      fontSize: fontSizeRef.current,
      disableStdin: true,
      onOpenSearch: () => setSearchOpen(true),
    });
    const term = bundle.term;
    const fitAddon = bundle.fit;
    searchAddonRef.current = bundle.search;

    let disposed = false;
    let terminalTraceEnabled = false;
    let sessionReady = false;
    // UI resize never changes another client's shared PTY without a writer lease.
    let ownsWriterLease = false;
    // Buffers split control-RPC lines across output messages (see ProtocolScrubber).
    const protocolScrubber = new ProtocolScrubber();
    const panel = terminalContainer.closest<HTMLElement>('.nx-workspace-panel');

    // Shared fit/resize policy (review item 5): gates, lease authorization,
    // font watching and redraw pulses come from the controller. The socket
    // is created later in this effect; the callbacks read it through the
    // mutable binding, which is safe because they only run after attach.
    let activeSocket: WebSocket | null = null;
    const fitController = createTerminalFitController({
      term,
      fit: fitAddon,
      container: terminalContainer,
      isDisposed: () => disposed,
      isSessionReady: () => sessionReady,
      isSurfaceActive: () => !panel || panel.dataset.active === 'true',
      mayResize: () => ownsWriterLease,
      isTransportOpen: () => activeSocket?.readyState === WebSocket.OPEN,
      sendResize: (next) => activeSocket?.send(JSON.stringify({ type: 'resize', ...next })),
    });

    const safeFit = (force = false) => fitController.fitAndResize(force);

    const scrollListener = term.onScroll(() => {
      if (disposed) return;
      const buf = term.buffer.active;
      const atBottom = shouldAutoScrollToBottom(buf.viewportY, buf.baseY);
      setIsScrolledUp(!atBottom);
    });

    // Parse PTY output immediately, including when a workspace panel is
    // hidden. xterm keeps a bounded scrollback and the last valid grid size;
    // never accumulate an unbounded copy of incremental ANSI bytes in JS.
    const isPanelActive = () => !panel || panel.dataset.active === 'true';
    const writeTerminalOutput = (data: string) =>
      streamTerminalOutput(term, data, isPanelActive, () => disposed);
    const refreshVisibleTerminal = () =>
      refreshTerminalAfterActivation(term, isPanelActive, () => disposed);

    const scheduleRedrawPulse = () => fitController.scheduleRedrawPulse();

    fitController.start();
    const initialFit = window.requestAnimationFrame(() => safeFit(true));

    termRef.current = term;
    fitAddonRef.current = fitAddon;

    const publishChrome = (nextTitle?: string, questionnaire?: boolean) => {
      if (disposed) return;
      if (nextTitle) {
        ptyChromeRef.current.title = nextTitle;
        setPtyTitle(nextTitle);
      }
      if (questionnaire !== undefined) ptyChromeRef.current.questionnaire = questionnaire;
      const key = liveTitleKeyRef.current;
      if (key) {
        liveChromeRef.current?.setLive(key, {
          ...(nextTitle ? { title: nextTitle } : {}),
          ...(questionnaire !== undefined ? { questionnaire } : {}),
        });
      }
    };

    const ingestOutput = (data: string) => {
      if (disposed) return;
      const next = consumePtyOutputForChrome(data, ptyChromeRef.current);
      if (
        next.title !== ptyChromeRef.current.title ||
        next.questionnaire !== ptyChromeRef.current.questionnaire
      ) {
        publishChrome(next.title, next.questionnaire);
      } else {
        ptyChromeRef.current = next;
      }
    };

    const titleListener = term.onTitleChange((nextTitle) => {
      if (disposed) return;
      const trimmed = String(nextTitle || '').trim();
      if (trimmed) publishChrome(trimmed);
    });

    // Connect WebSocket
    const wsUrl = getWebSocketEndpoint(`/api/v1/runtimes/${runtimeId}/terminal`);
    const ws = new WebSocket(wsUrl);
    activeSocket = ws;
    wsRef.current = ws;
    const connectTimeout = window.setTimeout(() => {
      if (disposed || ws.readyState !== WebSocket.CONNECTING) return;
      setErrorMsg(
        tRef.current('terminal.connectTimeout', {
          defaultValue: 'Tempo limite excedido ao conectar o terminal.',
        }),
      );
      setDiagnosticCode('TERMINAL_CONNECT_TIMEOUT');
      setConnecting(false);
      setDisconnected(true);
      console.warn(
        '[nexus:terminal]',
        JSON.stringify({
          event: 'terminal.connect.timeout',
          phase: 'TRANSPORT',
          code: 'TERMINAL_CONNECT_TIMEOUT',
          runtimeId,
          attempt: connectNonce + 1,
          timeoutMs: TERMINAL_CONNECT_TIMEOUT_MS,
        }),
      );
      ws.close();
    }, TERMINAL_CONNECT_TIMEOUT_MS);

    ws.onopen = () => {
      window.clearTimeout(connectTimeout);
      term.options.disableStdin = false;
      setConnecting(false);
      setDiagnosticCode('');
      if (!recoverablePromptRef.current) setPromotionStatus('');
      if (disposed) return;
      sessionReady = true;
      setErrorMsg('');
      setDisconnected(false);
      safeFit(true);
      if (ws.readyState === WebSocket.OPEN) {
        // Opening is not a request to take the keyboard from another device.
        ws.send(JSON.stringify({ type: 'lease_acquire', if_free: true }));
      }
      scheduleRedrawPulse();
      if (!panel || panel.dataset.active === 'true') {
        try {
          term.focus();
        } catch {
          // ignore
        }
      }
    };

    const persistRecoverablePrompt = (id: string, prompt: string, noticeKey: string) => {
      const nextPrompt = String(prompt || '').trim();
      if (!nextPrompt) return;
      const nextId = String(id || '').trim();
      writeTerminalMissionRecovery(recoveryScope, {
        id: nextId,
        prompt: nextPrompt,
        noticeKey,
      });
      recoverablePromptRef.current = nextPrompt;
      recoverablePromptIdRef.current = nextId;
      recoveryNoticeKeyRef.current = noticeKey;
      setRecoverablePrompt(nextPrompt);
      setPromotionStatus(tRef.current(noticeKey));
    };

    const clearRecoverablePrompt = (expectedId?: string) => {
      if (
        expectedId &&
        recoverablePromptIdRef.current &&
        recoverablePromptIdRef.current !== expectedId
      ) {
        return;
      }
      clearTerminalMissionRecovery(recoveryScope, expectedId);
      recoverablePromptRef.current = '';
      recoverablePromptIdRef.current = '';
      recoveryNoticeKeyRef.current = '';
      setRecoverablePrompt('');
      setPromotionStatus('');
    };

    ws.onmessage = (event) => {
      if (disposed) return;
      const envelope = decodeTerminalSocketEnvelope(event.data);
      if (envelope.kind === 'raw') {
        ingestOutput(envelope.data);
        writeTerminalOutput(envelope.data);
        return;
      }
      if (envelope.kind !== 'frame') return;
      const msg = envelope.payload;
      if (msg.type === 'trace_config') {
        terminalTraceEnabled = msg.data === 'enabled';
      } else if (msg.type === 'replay_complete') {
        term.write('', () => {
          if (disposed || wsRef.current !== ws) return;
          safeFit(true);
          refreshVisibleTerminal();
        });
      } else if (msg.type === 'output' && msg.data) {
        const cleaned = protocolScrubber.scrub(String(msg.data));
        if (cleaned) {
          ingestOutput(cleaned);
          writeTerminalOutput(cleaned);
        }
      } else if (msg.type === 'lease') {
        // Only a granted role proves the attach, not the open socket.
        reconnectRef.current = { attempt: 0, wasLive: true };
        const nextRole = msg.role === 'CONTROL' ? 'CONTROL' : 'VIEW_ONLY';
        const wasWriterLease = ownsWriterLease;
        ownsWriterLease = nextRole === 'CONTROL';
        applyTerminalPaneLease(term, nextRole);
        setRole(nextRole);
        if (ownsWriterLease) {
          setMissionAdmissionInProgress(false);
          // A repeated CONTROL lease can arrive while a promotion notice is
          // active. Clear stale lease feedback only when control is newly
          // granted; otherwise it would hide ASK/STARTING status messages.
          if (!wasWriterLease) {
            setErrorMsg('');
            setDiagnosticCode('');
            setPromotionStatus('');
          }
          setConnecting(false);
          setDisconnected(false);
          // The new controller must publish its current dimensions even if xterm did not change size.
          fitController.resetLastSentSize();
          safeFit(true);
        } else if (msg.code === 'MISSION_ADMISSION_IN_PROGRESS') {
          setMissionAdmissionInProgress(true);
          setPromotionPrompt('');
          setPromotionStatus(tRef.current('terminal.promotion.admissionInputPaused'));
        } else if (msg.code === 'MISSION_ADMISSION_RELEASED') {
          setMissionAdmissionInProgress(false);
          setPromotionStatus('');
        } else {
          setPromotionPrompt('');
        }
        if (nextRole === 'CONTROL' && (!panel || panel.dataset.active === 'true')) {
          window.requestAnimationFrame(() => {
            if (mayTakeFocus(containerRef.current)) term.focus();
          });
        }
      } else if (msg.type === 'promotion') {
        const promotionRole = String(msg.role || '').toUpperCase();
        const message = String(msg.data || '');
        const promotionCode = String(msg.code || '');
        const promotionID = String(msg.id || '');
        if (promotionRole === 'ASK') {
          setPromotionPrompt(message);
          setPromotionStatus('');
        } else if (promotionRole === 'STARTING') {
          setMissionAdmissionInProgress(true);
          const prompt = String(msg.prompt || '');
          if (prompt) {
            admissionPromptRef.current = prompt;
            admissionPromptIdRef.current = promotionID;
          }
          setPromotionStatus(
            promotionCode === 'MISSION_ADMISSION_CANCEL_REQUESTED'
              ? tRef.current('terminal.promotion.cancelRequested')
              : promotionCode === 'MISSION_ADMISSION_INPUT_PAUSED'
                ? tRef.current('terminal.promotion.admissionInputPaused')
                : message || tRef.current('terminal.promotion.missionPending'),
          );
        } else if (promotionRole === 'BLOCKED') {
          setMissionAdmissionInProgress(false);
          const prompt = String(msg.prompt || admissionPromptRef.current || '');
          if (prompt) {
            const noticeKey =
              promotionCode === 'MISSION_ADMISSION_UNKNOWN'
                ? 'terminal.promotion.admissionUnknown'
                : promotionCode === 'MISSION_ADMISSION_BLOCKED'
                  ? 'terminal.promotion.admissionBlocked'
                  : 'terminal.promotion.recoveryTitle';
            persistRecoverablePrompt(
              promotionID || admissionPromptIdRef.current,
              prompt,
              noticeKey,
            );
          }
          setPromotionStatus(
            promotionCode === 'MISSION_PROMPT_TOO_LARGE'
              ? tRef.current('terminal.promotion.promptTooLarge')
              : promotionCode === 'MISSION_ADMISSION_UNKNOWN'
                ? tRef.current('terminal.promotion.admissionUnknown')
                : promotionCode === 'MISSION_ADMISSION_BLOCKED'
                  ? tRef.current('terminal.promotion.admissionBlocked')
                  : message || tRef.current('terminal.promotion.recoveryTitle'),
          );
          admissionPromptRef.current = '';
          admissionPromptIdRef.current = '';
        } else if (promotionRole === 'CANCELLED') {
          setMissionAdmissionInProgress(false);
          setPromotionPrompt('');
          if (promotionCode === 'MISSION_ADMISSION_CANCELLED') {
            const prompt = String(msg.prompt || admissionPromptRef.current || '');
            if (prompt) {
              persistRecoverablePrompt(
                promotionID || admissionPromptIdRef.current,
                prompt,
                'terminal.promotion.admissionCancelled',
              );
            }
            setPromotionStatus(message || tRef.current('terminal.promotion.admissionCancelled'));
          } else {
            setPromotionStatus('');
          }
          admissionPromptRef.current = '';
          admissionPromptIdRef.current = '';
        } else if (['PROMOTED', 'FALLBACK'].includes(promotionRole)) {
          setMissionAdmissionInProgress(false);
          const matchesRecovery = promotionMatchesRecovery(
            promotionID,
            recoverablePromptIdRef.current,
            admissionPromptIdRef.current,
            admissionPromptRef.current || String(msg.prompt || ''),
            recoverablePromptRef.current,
          );
          if (matchesRecovery) {
            clearRecoverablePrompt(recoverablePromptIdRef.current || promotionID || undefined);
          }
          admissionPromptRef.current = '';
          admissionPromptIdRef.current = '';
          setPromotionStatus(
            promotionRole === 'FALLBACK'
              ? tRef.current('terminal.promotion.missionFallback')
              : tRef.current('terminal.promotion.started'),
          );
        } else if (promotionRole === 'DELEGATED') {
          setPromotionStatus(tRef.current('terminal.promotion.turnDelegated'));
        }
      } else if (msg.type === 'title' && msg.data) {
        const next = String(msg.data).trim();
        publishChrome(extractOscTitle(next) || next);
      } else if (msg.type === 'attention') {
        // Push is owned by NexusWorkspaceApp poll (focused project only).
        if (msg.dynamic_title) publishChrome(String(msg.dynamic_title));
        const kind = String(msg.attention_kind || msg.prompt_kind || '');
        if (kind === 'needs_user' || kind === 'choice' || kind === 'yn' || kind === 'free_text') {
          publishChrome(undefined, true);
        }
      } else if (msg.type === 'error') {
        setPromotionStatus('');
        term.options.disableStdin = true;
        setConnecting(false);
        const code = String(msg.code || '');
        setErrorMsg(
          code === 'HOST_LEASE_TRANSFER_FAILED' || code === 'HOST_LEASE_WRITE_FAILED'
            ? tRef.current('terminal.controlUnavailable')
            : String(msg.data || 'Terminal error'),
        );
        setDiagnosticCode(code || 'TERMINAL_SERVER_ERROR');
        if (code === 'HOST_LEASE_TRANSFER_FAILED' || code === 'HOST_LEASE_WRITE_FAILED') {
          ownsWriterLease = false;
          setRole('VIEW_ONLY');
          setMissionAdmissionInProgress(false);
          setPromotionPrompt('');
          return;
        }
        setDisconnected(true);
      }
    };

    ws.onclose = () => {
      window.clearTimeout(connectTimeout);
      if (disposed) return;
      setMissionAdmissionInProgress(false);
      setPromotionPrompt('');
      if (admissionPromptRef.current) {
        const prompt = admissionPromptRef.current;
        persistRecoverablePrompt(
          admissionPromptIdRef.current,
          prompt,
          'terminal.promotion.admissionInterrupted',
        );
        admissionPromptRef.current = '';
        admissionPromptIdRef.current = '';
      }
      term.options.disableStdin = true;
      setConnecting(false);
      setDiagnosticCode((current) => current || 'TERMINAL_CONNECTION_CLOSED');
      // Release any buffered split-line tail: this stream ended.
      const rest = protocolScrubber.flush();
      if (rest) {
        ingestOutput(rest);
        writeTerminalOutput(rest);
      }
      // Only the backend's confirmation says the process stopped.
      setErrorMsg(
        (current) =>
          current ||
          tRef.current(hostDefinitelyDead ? 'terminal.hostNotRunning' : 'terminal.connectionLost'),
      );
      setDisconnected(true);
      if (hostDefinitelyDead) return;
      const { attempt, wasLive } = reconnectRef.current;
      const delay = terminalRetryDelay(attempt, wasLive);
      if (delay === null) return;
      reconnectRef.current.attempt = attempt + 1;
      cancelRetry = scheduleTerminalRetry(() => setConnectNonce((n) => n + 1), delay);
    };

    ws.onerror = () => {
      if (disposed) return;
      setMissionAdmissionInProgress(false);
      setPromotionPrompt('');
      setConnecting(false);
      setDiagnosticCode((current) => current || 'TERMINAL_TRANSPORT_ERROR');
      term.options.disableStdin = true;
      setErrorMsg((current) => current || tRef.current('terminal.connectionLost'));
      setDisconnected(true);
    };

    // Forward terminal input to WebSocket with focus/CPR sequence filtering
    const handleData = (data: string) => {
      if (disposed) return;
      if (shouldAutoScrollToBottomOnInput(data)) {
        term.scrollToBottom();
        setIsScrolledUp(false);
      }
      if (ws.readyState === WebSocket.OPEN && terminalTraceEnabled) {
        const trace = terminalTraceShape(data);
        ws.send(
          JSON.stringify({
            type: 'trace',
            stage: 'xterm.ondata',
            size: trace.size,
            data: trace.shape,
          }),
        );
      }
      if (!shouldForwardTerminalInput(data, true)) return;
      const clean = stripEmbeddedTerminalMetadata(data, true);
      if (!clean) return;
      if (ws.readyState === WebSocket.OPEN) {
        if (terminalTraceEnabled) {
          const trace = terminalTraceShape(clean);
          ws.send(
            JSON.stringify({
              type: 'trace',
              stage: 'xterm.filtered',
              size: trace.size,
              data: trace.shape,
            }),
          );
        }
        ws.send(JSON.stringify({ type: 'input', data: clean }));
      }
    };
    const dataListener = term.onData(handleData);
    sendNewline = () => {
      if (!term.options.disableStdin) handleData('\n');
    };

    // Resize handling now lives in the shared fit controller (started below).

    const handleWindowResize = () => {
      safeFit();
    };
    let flushFrame: number | undefined;
    const panelObserver = panel
      ? new MutationObserver(() => {
          if (panel.dataset.active !== 'true' || flushFrame !== undefined) return;
          flushFrame = window.requestAnimationFrame(() => {
            flushFrame = undefined;
            safeFit(true);
            refreshVisibleTerminal();
            term.scrollToBottom();
          });
        })
      : null;
    if (panel)
      panelObserver?.observe(panel, { attributes: true, attributeFilter: ['data-active'] });
    const stopObservingContainer = observeTerminalPaneResize(terminalContainer, () => safeFit());
    window.addEventListener('resize', handleWindowResize);

    return () => {
      disposed = true;
      cancelRetry();
      window.clearTimeout(connectTimeout);
      fitController.dispose();
      try {
        scrollListener.dispose();
      } catch {
        // ignore
      }
      try {
        titleListener.dispose();
      } catch {
        // ignore
      }
      try {
        dataListener.dispose();
      } catch {
        // ignore
      }
      window.removeEventListener('resize', handleWindowResize);
      stopObservingContainer();
      window.cancelAnimationFrame(initialFit);
      if (flushFrame !== undefined) window.cancelAnimationFrame(flushFrame);
      panelObserver?.disconnect();
      try {
        ws.onopen = null;
        ws.onmessage = null;
        ws.onerror = null;
        ws.onclose = null;
        ws.close();
      } catch {
        // ignore
      }
      // link provider, search and fit addons + the terminal itself: one
      // teardown owned by the shared factory.
      searchAddonRef.current = null;
      bundle.dispose();
    };
  }, [runtimeId, recoveryScope, connectNonce, hostDefinitelyDead, restoring]);

  const answerPromotion = (answer: 'y' | 'n') => {
    const socket = wsRef.current;
    if (!socket || socket.readyState !== WebSocket.OPEN || role !== 'CONTROL') {
      setErrorMsg(t('terminal.controlUnavailable'));
      setPromotionPrompt('');
      return;
    }
    socket.send(JSON.stringify({ type: 'promotion_answer', data: answer }));
    setPromotionPrompt('');
    setPromotionStatus('');
  };

  const restorePromotionPrompt = () => {
    const prompt = recoverablePromptRef.current;
    const terminal = termRef.current;
    const socket = wsRef.current;
    if (
      !prompt ||
      !terminal ||
      !socket ||
      socket.readyState !== WebSocket.OPEN ||
      role !== 'CONTROL' ||
      missionAdmissionInProgress
    )
      return;
    terminal.paste(prompt);
    clearTerminalMissionRecovery(recoveryScope, recoverablePromptIdRef.current);
    recoveryNoticeKeyRef.current = '';
    recoverablePromptRef.current = '';
    recoverablePromptIdRef.current = '';
    setRecoverablePrompt('');
    setPromotionStatus(t('terminal.promotion.recoveryInserted'));
  };

  const dismissPromotionPrompt = () => {
    clearTerminalMissionRecovery(recoveryScope, recoverablePromptIdRef.current);
    recoveryNoticeKeyRef.current = '';
    recoverablePromptRef.current = '';
    recoverablePromptIdRef.current = '';
    admissionPromptRef.current = '';
    admissionPromptIdRef.current = '';
    setRecoverablePrompt('');
    setPromotionPrompt('');
    setPromotionStatus('');
  };

  // Retry always reattaches the existing PTY; transport failure is not proof the process died.
  const handleRestart = () => {
    if (restarting || connecting) return;
    setDiagnosticCode('');
    setDisconnected(false);
    setErrorMsg('');
    setConnecting(true);
    reconnectRef.current.attempt = 0;
    setConnectNonce((n) => n + 1);
  };

  // A new process is a separate, explicit action so retry cannot duplicate runtimes.
  const handleStartNew = async () => {
    if (!onRestart || restarting || connecting) return;
    setRestarting(true);
    try {
      await onRestart();
    } catch (error) {
      setConnecting(false);
      setDisconnected(true);
      setDiagnosticCode('TERMINAL_RESTART_FAILED');
      setErrorMsg(error instanceof Error ? error.message : String(error));
    } finally {
      setRestarting(false);
    }
  };

  const handleZoomIn = () => {
    const next = adjustTerminalFontSize(1);
    storeTerminalFontSize(next);
  };

  const handleZoomOut = () => {
    const next = adjustTerminalFontSize(-1);
    storeTerminalFontSize(next);
  };

  const handleResetZoom = () => {
    const next = resetTerminalFontSize();
    storeTerminalFontSize(next);
  };

  const handleScrollToBottom = () => {
    termRef.current?.scrollToBottom();
    termRef.current?.focus();
    setIsScrolledUp(false);
  };

  // --- Terminal search (review items 5/8): find anything in the scrollback.
  const runSearch = (direction: 'next' | 'previous', query: string, caseSensitive: boolean) => {
    const addon = searchAddonRef.current;
    if (!addon || !query) return;
    try {
      if (direction === 'next') {
        addon.findNext(query, {
          caseSensitive,
          decorations: {
            matchBackground: '#5f4b1f',
            activeMatchBackground: '#8a6d1f',
            matchOverviewRuler: '#b58900',
            activeMatchColorOverviewRuler: '#d4a017',
          },
        });
      } else {
        addon.findPrevious(query, {
          caseSensitive,
          decorations: {
            matchBackground: '#5f4b1f',
            activeMatchBackground: '#8a6d1f',
            matchOverviewRuler: '#b58900',
            activeMatchColorOverviewRuler: '#d4a017',
          },
        });
      }
    } catch {
      // Search on a torn-down buffer is harmless; ignore.
    }
  };

  const closeSearch = () => {
    try {
      searchAddonRef.current?.clearDecorations();
    } catch {
      // ignore
    }
    setSearchOpen(false);
    termRef.current?.focus();
  };

  const handleSearchKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      runSearch(event.shiftKey ? 'previous' : 'next', searchQuery, searchCaseSensitive);
    } else if (event.key === 'Escape') {
      event.preventDefault();
      closeSearch();
    }
  };

  useEffect(() => {
    if (searchOpen) runSearch('next', searchQuery, searchCaseSensitive);
  }, [searchQuery, searchCaseSensitive, searchOpen]);

  const requestControl = () => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: 'lease_acquire' }));
    }
  };

  const releaseControl = () => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: 'lease_release' }));
    }
  };

  const handleVoiceTranscript = (text: string) => {
    sendVoiceTranscriptToTerminal(wsRef.current, role, text);
    termRef.current?.focus();
  };

  return (
    <div
      className={styles.terminalPaneRoot}
      data-chrome={hideHeader ? 'window' : 'full'}
      data-terminal-role={role}
      onPointerDown={(e) => {
        const target = e.target as HTMLElement | null;
        if (
          !target?.closest('button, input, select, textarea, [role="button"], [role="menuitem"]')
        ) {
          termRef.current?.focus();
        }
      }}
    >
      {/* Terminal Toolbar */}
      {!hideHeader && (
        <div
          className={`${styles.terminalHeader} bg-[var(--nx-terminal-surface)] border-b border-[var(--nx-terminal-border)] text-xs font-mono select-none`}
          data-terminal-header
        >
          <div className={styles.terminalIdentity} data-terminal-identity>
            <div className={styles.terminalSessionIdentity} data-terminal-session-identity>
              <span className="w-2.5 h-2.5 rounded-full bg-[var(--nx-success)] animate-pulse"></span>
              {isEditingTitle ? (
                <div className={`${styles.terminalTitleEdit} flex items-center space-x-1`}>
                  <input
                    type="text"
                    value={customTitle}
                    onChange={(e) => setCustomTitle(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') void handleSaveTitle();
                      if (e.key === 'Escape') {
                        setCustomTitle(title || '');
                        setIsEditingTitle(false);
                      }
                    }}
                    className="bg-[var(--nx-terminal-bg)] border border-[var(--nx-terminal-cursor)] rounded px-1.5 py-0.5 text-xs text-[var(--nx-terminal-text)] focus:outline-none"
                    autoFocus
                  />
                  <button
                    type="button"
                    onClick={() => void handleSaveTitle()}
                    className="p-0.5 text-[var(--nx-success)] hover:opacity-80"
                  >
                    <Check className="w-3.5 h-3.5" />
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  className={`${styles.terminalTitleButton} flex items-center space-x-1.5 cursor-pointer group`}
                  onClick={() => setIsEditingTitle(true)}
                  title={t('terminal.renameSessionTitle')}
                  aria-label={t('terminal.renameSessionTitle')}
                >
                  <span
                    className={`${styles.terminalTitleText} text-[var(--nx-terminal-text)] font-bold font-sans`}
                  >
                    {customTitle || `${provider.toUpperCase()} (${profile})`}
                  </span>
                  <Pencil className="w-3 h-3 text-[var(--nx-terminal-muted)] opacity-0 group-hover:opacity-100 transition" />
                </button>
              )}
              {ptyTitle && (
                <span
                  className={`${styles.terminalPtyTitle} px-2 py-0.5 rounded-full border border-[var(--nx-warning)] bg-[var(--nx-warning-soft)] text-[var(--nx-warning)] text-[10px]`}
                  title={ptyTitle}
                  data-terminal-pty-title
                >
                  {ptyTitle}
                </span>
              )}
            </div>

            <div className={styles.terminalRuntimeMetadata} data-terminal-runtime-metadata>
              <span className="text-[var(--nx-terminal-muted)]">|</span>
              <span className="text-[var(--nx-terminal-text-soft)] uppercase text-[11px]">
                {provider}
              </span>
              <span className="text-[var(--nx-terminal-muted)] text-[11px]">({profile})</span>
              <span className="text-[var(--nx-terminal-muted)]">|</span>
              <span
                className={`${styles.terminalRuntimeId} text-[var(--nx-terminal-muted)] text-[10px]`}
                title={`ID: ${runtimeId}`}
                data-terminal-runtime-id
              >
                ID: {runtimeId}
              </span>
            </div>
          </div>

          <div className={styles.terminalActions} data-terminal-actions>
            {errorMsg ? (
              <span
                className={`${styles.terminalErrorText} text-[var(--nx-danger)] font-sans text-xs`}
              >
                {errorMsg}
              </span>
            ) : null}

            <VoiceCaptureButton
              sessionKey={runtimeId}
              context="terminal"
              disabled={role !== 'CONTROL' || disconnected || connecting}
              onTranscript={handleVoiceTranscript}
            />

            {/* Scrollback search (Ctrl+F / toolbar) */}
            <button
              type="button"
              className={styles.zoomBtn}
              onClick={() => setSearchOpen(true)}
              title={t('terminal.search')}
              aria-label={t('terminal.search')}
            >
              <Search size={11} />
            </button>

            {onConfigureStartupCommand && (
              <button
                type="button"
                className={styles.zoomBtn}
                onClick={onConfigureStartupCommand}
                title={
                  startupCommand
                    ? t('terminal.startupCommand.configuredTooltip', { command: startupCommand })
                    : t('terminal.startupCommand.buttonTitle')
                }
                aria-label={t('terminal.startupCommand.buttonTitle')}
                aria-pressed={Boolean(startupCommand)}
              >
                <TerminalSquare size={11} />
              </button>
            )}

            {/* Terminal Font Size Zoom Controls */}
            <div className={styles.zoomGroup} role="group" aria-label="Terminal font size">
              <button
                type="button"
                className={styles.zoomBtn}
                onClick={handleZoomOut}
                title={t('terminal.zoomOut')}
                aria-label={t('terminal.zoomOut')}
              >
                <Minus size={11} />
              </button>
              <button
                type="button"
                className={styles.zoomLabel}
                onClick={handleResetZoom}
                title={t('terminal.resetZoom')}
                aria-label={t('terminal.resetZoom')}
              >
                {fontSize}px
              </button>
              <button
                type="button"
                className={styles.zoomBtn}
                onClick={handleZoomIn}
                title={t('terminal.zoomIn')}
                aria-label={t('terminal.zoomIn')}
              >
                <Plus size={11} />
              </button>
            </div>

            {/* Lease Status Badge */}
            {role === 'CONTROL' ? (
              <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-semibold bg-[var(--nx-success-soft)] text-[var(--nx-success)] border border-[var(--nx-success)]">
                <Shield className="w-3 h-3 mr-1" />
                CONTROL
              </span>
            ) : (
              <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-semibold bg-[var(--nx-warning-soft)] text-[var(--nx-warning)] border border-[var(--nx-warning)]">
                <ShieldAlert className="w-3 h-3 mr-1" />
                VIEW ONLY
              </span>
            )}

            {/* Lease Actions */}
            {role === 'VIEW_ONLY' ? (
              <button
                type="button"
                onClick={requestControl}
                disabled={connecting || disconnected}
                className="px-2 py-0.5 rounded bg-[var(--nx-accent)] hover:bg-[var(--nx-accent-hover)] text-[var(--nx-accent-contrast)] font-sans text-xs transition"
              >
                {t('terminal.takeControl')}
              </button>
            ) : (
              <button
                type="button"
                onClick={releaseControl}
                className="px-2 py-0.5 rounded bg-[var(--nx-surface-2)] hover:bg-[var(--nx-surface-3)] text-[var(--nx-text-soft)] font-sans text-xs transition"
              >
                Release
              </button>
            )}

            {onClose && (
              <button
                type="button"
                onClick={onClose}
                className="p-1 rounded text-[var(--nx-muted)] hover:text-[var(--nx-text)] hover:bg-[var(--nx-surface-2)] transition"
                title={t('terminal.closePane')}
                aria-label={t('terminal.closePane')}
              >
                <XSquare className="w-4 h-4" />
              </button>
            )}
          </div>
        </div>
      )}

      {hideHeader && (
        <div className={styles.voiceFloating}>
          <VoiceCaptureButton
            sessionKey={runtimeId}
            context="terminal"
            disabled={role !== 'CONTROL' || disconnected || connecting}
            onTranscript={handleVoiceTranscript}
          />
        </div>
      )}

      {errorMsg || promotionStatus || recoverablePrompt ? (
        <div
          className={styles.promotionStatus}
          role="status"
          aria-live="polite"
          data-tone={errorMsg ? 'danger' : 'warning'}
          data-terminal-promotion-status
        >
          <div className={styles.promotionStatusHeader}>
            <p>{errorMsg || promotionStatus || t('terminal.promotion.recoveryTitle')}</p>
            {promotionStatus && (
              <button
                type="button"
                className={styles.terminalPromotionDismiss}
                aria-label={t('terminal.promotion.dismissStatus')}
                title={t('terminal.promotion.dismissStatus')}
                onClick={() => setPromotionStatus('')}
              >
                <XSquare size={13} aria-hidden="true" />
              </button>
            )}
          </div>
          {recoverablePrompt && (
            <details className={styles.promotionRecoveryDetails}>
              <summary>{t('terminal.promotion.recoveryPrompt')}</summary>
              <pre>{recoverablePrompt}</pre>
            </details>
          )}
          {recoverablePrompt && (
            <div className={styles.promotionRecoveryActions}>
              <Button
                tone="brand"
                onClick={restorePromotionPrompt}
                disabled={
                  role !== 'CONTROL' || connecting || disconnected || missionAdmissionInProgress
                }
              >
                {t('terminal.promotion.restore')}
              </Button>
              <Button onClick={dismissPromotionPrompt}>
                {t('terminal.promotion.dismissRecovery')}
              </Button>
            </div>
          )}
        </div>
      ) : null}

      <TerminalActionDialog
        promotion={promotionPrompt || undefined}
        onCancel={() => answerPromotion('n')}
        onPromotionAnswer={answerPromotion}
      />

      {/* xterm container */}
      <div
        className={styles.terminalContainer}
        ref={containerRef}
        onPointerDown={() => termRef.current?.focus()}
      />

      {/* Window/mosaic chrome hides the header: never hide the writer lease action. */}
      {hideHeader && role === 'VIEW_ONLY' && !connecting && !disconnected && (
        <div className={styles.terminalControlOverlay} role="status">
          <span>VIEW ONLY</span>
          <button type="button" onClick={requestControl}>
            {t('terminal.takeControl')}
          </button>
        </div>
      )}

      {/* Smart scroll-to-bottom floating button */}
      {isScrolledUp && (
        <button
          type="button"
          className={styles.scrollToBottomBtn}
          onClick={handleScrollToBottom}
          title={t('terminal.scrollToBottom')}
          aria-label={t('terminal.scrollToBottom')}
        >
          <ArrowDown size={12} />
          <span>{t('terminal.scrollToBottom')}</span>
        </button>
      )}

      {/* Scrollback search bar (review items 5/8) */}
      {searchOpen && (
        <div className={styles.searchBar} role="search">
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            onKeyDown={handleSearchKeyDown}
            placeholder={t('terminal.searchPlaceholder')}
            aria-label={t('terminal.search')}
            className={styles.searchInput}
            autoFocus
          />
          <button
            type="button"
            className={styles.zoomBtn}
            onClick={() => runSearch('previous', searchQuery, searchCaseSensitive)}
            title={t('terminal.searchPrevious')}
            aria-label={t('terminal.searchPrevious')}
          >
            <ArrowDown size={11} style={{ transform: 'rotate(180deg)' }} />
          </button>
          <button
            type="button"
            className={styles.zoomBtn}
            onClick={() => runSearch('next', searchQuery, searchCaseSensitive)}
            title={t('terminal.searchNext')}
            aria-label={t('terminal.searchNext')}
          >
            <ArrowDown size={11} />
          </button>
          <button
            type="button"
            className={`${styles.zoomBtn} ${searchCaseSensitive ? styles.searchCaseActive : ''}`}
            onClick={() => setSearchCaseSensitive((v) => !v)}
            title={t('terminal.searchCaseSensitive')}
            aria-label={t('terminal.searchCaseSensitive')}
            aria-pressed={searchCaseSensitive}
          >
            Aa
          </button>
          <button
            type="button"
            className={styles.zoomBtn}
            onClick={closeSearch}
            title={t('common.close', 'Fechar')}
            aria-label={t('common.close', 'Fechar')}
          >
            <XSquare size={11} />
          </button>
        </div>
      )}

      {connecting && !disconnected && (
        <div
          className={styles.disconnectedOverlay}
          data-window-chrome={hideHeader ? 'true' : 'false'}
          role="status"
          aria-live="polite"
        >
          <div className={styles.disconnectedHeader}>
            <RefreshCw size={18} className="nx-spin-slow" />
            <strong className={styles.disconnectedTitle}>
              {restoring
                ? t('terminalsView.restoring')
                : t('terminal.connectingTransport', { defaultValue: 'Conectando terminal…' })}
            </strong>
          </div>
          <p className={styles.disconnectedDesc}>
            {t('terminal.connectingNotice', {
              defaultValue:
                'Aguardando a conexão segura com o processo. Você pode continuar navegando no workspace.',
            })}
          </p>
        </div>
      )}

      {disconnected && (
        <div
          className={styles.disconnectedOverlay}
          data-window-chrome={hideHeader ? 'true' : 'false'}
        >
          <div className={styles.disconnectedHeader}>
            <Unplug size={18} />
            <strong className={styles.disconnectedTitle}>{t('terminal.disconnected')}</strong>
          </div>
          <p className={styles.disconnectedDesc}>
            {hostDefinitelyDead && onRestart
              ? t('terminal.deadHostDesc')
              : t('terminal.disconnectedDesc')}
          </p>
          {errorMsg && <p className={styles.errorMessage}>{errorMsg}</p>}
          {diagnosticCode && (
            <details className={styles.errorMessage}>
              <summary>
                {t('terminal.diagnosticDetails', { defaultValue: 'Detalhes técnicos' })}
              </summary>
              <code>{diagnosticCode}</code>
              <p>
                {t('terminal.runtimeId', { defaultValue: 'Runtime' })}: {runtimeId}
              </p>
            </details>
          )}
          {hostDefinitelyDead && onRestart ? (
            <>
              <button
                type="button"
                className="nx-button"
                data-tone="brand"
                disabled={restarting || connecting}
                onClick={() => void handleStartNew()}
              >
                {restarting ? <RefreshCw size={13} className="nx-spin-slow" /> : <Play size={13} />}
                <span>{t('terminal.restartHere')}</span>
              </button>
              <button
                type="button"
                className="nx-button"
                disabled={restarting || connecting}
                onClick={handleRestart}
              >
                <RefreshCw size={13} />
                <span>{t('terminal.retry', { defaultValue: 'Tentar novamente' })}</span>
              </button>
            </>
          ) : (
            <>
              <button
                type="button"
                className="nx-button"
                data-tone="brand"
                disabled={restarting || connecting}
                onClick={handleRestart}
              >
                <RefreshCw size={13} />
                <span>{t('terminal.retry', { defaultValue: 'Tentar novamente' })}</span>
              </button>
              {onRestart && (
                <button
                  type="button"
                  className="nx-button"
                  disabled={restarting || connecting}
                  onClick={() => void handleStartNew()}
                >
                  {restarting ? (
                    <RefreshCw size={13} className="nx-spin-slow" />
                  ) : (
                    <Play size={13} />
                  )}
                  <span>{t('terminal.startNewTerminal')}</span>
                </button>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
};
