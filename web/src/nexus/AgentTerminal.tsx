import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  ArrowDown,
  BookOpen,
  Minus,
  Pause,
  Play,
  Plus,
  RefreshCw,
  ShieldAlert,
  Sparkles,
  Trash2,
  Unplug,
  X,
  Search,
} from 'lucide-react';
import { Terminal } from 'xterm';
import { createTerminalBundle } from './terminalFactory';
import { TerminalSearchBar } from '../components/TerminalSearchBar';
import type { SearchAddon } from 'xterm-addon-search';
import { createTerminalFitController } from './terminalFitController';
import { mayTakeFocus } from './terminalFocus';
import { TERMINAL_SLOW_RETRY_MS, scheduleTerminalRetry, terminalRetryDelay } from './terminalRetry';
import { FitAddon } from 'xterm-addon-fit';
import { nexus } from './api';
import { getDesktopAuthToken, getDesktopWebSocketBaseUrl } from '../api';
import {
  TERMINAL_CONNECT_TIMEOUT_MS,
  TERMINAL_INITIAL_PROMPT_ACK_TIMEOUT_MS,
  agentTerminalWebSocketURL,
  closeTerminalClientSide,
  clearTerminalMissionRecovery,
  hasHandledAgentPromotion,
  isFatalTerminalAttachError,
  isInitialPromptAcceptedOutcome,
  markHandledAgentPromotion,
  normalizeInitialPrompt,
  readInitialPromptReceipt,
  readTerminalMissionRecovery,
  normalizeTerminalRole,
  promotionMatchesRecovery,
  shouldClearInitialPromptRecoveryOnAck,
  shouldRenewInitialPromptAckTimeout,
  terminalInputEnabled,
  nextBoundRuntimeId,
  parseRuntimeChangedId,
  runtimeIdFromRecoverResult,
  shouldAttemptAgentTerminalAttach,
  shouldShowTerminalRecoverOverlay,
  terminalAttachFailure,
  writeInitialPromptReceipt,
  writeTerminalMissionRecovery,
  type TerminalRole,
} from './agentTerminalModel';
import { FreeKeyboard, isTypingKey } from './freeKeyboard';
import { executionModeFromOptions, type AgentExecutionMode } from './agentExecutionMode';
import {
  adjustTerminalFontSize,
  getStoredTerminalFontSize,
  resetTerminalFontSize,
  shouldAutoScrollToBottom,
  storeTerminalFontSize,
  subscribeTerminalFontSize,
} from './terminalSettings';
import { isRequiredResourceError, recoverOrStartAgent } from './agentRecover';
import { ResourcePicker } from './ResourcePicker';
import { TerminalActionDialog } from './TerminalActionDialog';
import { ProtocolScrubber, decodeTerminalSocketEnvelope } from './terminalProtocol';
import {
  refreshTerminalAfterActivation,
  resetTerminalForReplay,
  streamTerminalOutput,
} from './terminalOutput';
import {
  shouldAutoScrollToBottomOnInput,
  shouldForwardTerminalInput,
  stripEmbeddedTerminalMetadata,
  terminalTraceShape,
} from './terminalInput';
import { Button, ConfirmDialog, IconButton, Textarea, Tooltip } from '../design-system';
import { TaskPreparationDialog } from '../components/TaskPreparationDialog';
import type { RuntimeSession } from '../types';
import { consumePtyOutputForChrome, extractOscTitle } from '../workspace/ptyLiveChrome';
import { usePtyLiveChromeOptional } from '../workspace/PtyLiveChromeContext';
import { useWorkspaceViewHidden } from '../workspace/WorkspacePresentationProvider';
import { canRunTerminalFrame } from './terminalFitModel';
import { observeTerminalPaneResize } from '../components/terminalPaneResize';
import { AgentTerminalSkillsDrawer } from './AgentTerminalSkillsDrawer';
import type { AgentTerminalSkill } from './agentTerminalTypes';
import { VoiceCaptureButton } from '../features/voice/VoiceCaptureButton';
import { sendVoiceTranscriptToTerminal } from '../features/voice/terminalVoice';
import { ExecutionRoleSelector } from './ExecutionRoleSelector';
import { FeatureTour } from '../features/work';
import styles from './AgentTerminal.module.scss';

interface AgentTerminalHostElement extends HTMLDivElement {
  __triggerReconnect?: () => void;
  __takeControl?: () => void;
}

export type { AgentTerminalSkill } from './agentTerminalTypes';

export const AgentTerminal: React.FC<{
  agentId: string;
  projectId?: string;
  runtimeAvailable: boolean;
  runtimeId?: string;
  /** Authoritative generation from the workspace surface (wins over poll). */
  preferredRuntimeId?: string;
  initialPrompt?: string;
  initialPromptId?: string;
  onInitialPromptStored?: () => void;
  provider?: string;
  profile?: string;
  mode?: AgentExecutionMode;
  agentName?: string;
  /** When "window", identity lives on the Desktop titlebar; actions stay in a compact toolbar. */
  chrome?: 'full' | 'window';
  /** Workspace view id so Janelas/Mosaico can mirror OSC settitle. */
  liveTitleKey?: string;
  onRecover?: () => Promise<RuntimeSession | void> | RuntimeSession | void;
  onRestartWithMode?: (
    mode: 'Safe' | 'YOLO',
  ) => Promise<RuntimeSession | void> | RuntimeSession | void;
  onClose?: (stopRuntime: boolean) => void | Promise<void>;
  onDelete?: () => void | Promise<void>;
  onBoundRuntimeChange?: (runtimeId: string) => void;
}> = ({
  agentId,
  projectId,
  runtimeAvailable,
  runtimeId,
  preferredRuntimeId,
  initialPrompt,
  initialPromptId,
  onInitialPromptStored,
  provider,
  profile,
  mode = 'Safe',
  agentName,
  chrome = 'full',
  liveTitleKey,
  onRecover,
  onRestartWithMode,
  onClose,
  onDelete,
  onBoundRuntimeChange,
}) => {
  const { t } = useTranslation();
  const recoveryScope = `agent:${agentId}`;
  const [initialRecovery] = useState(() => readTerminalMissionRecovery(recoveryScope));
  const tRef = useRef(t);
  tRef.current = t;
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const initialPromptRef = useRef(initialPrompt);
  initialPromptRef.current = initialPrompt;
  const initialPromptIdRef = useRef(initialPromptId);
  initialPromptIdRef.current = initialPromptId;
  const sentInitialPromptIdsRef = useRef(new Set<string>());
  const onInitialPromptStoredRef = useRef(onInitialPromptStored);
  onInitialPromptStoredRef.current = onInitialPromptStored;
  const maybeSendInitialPromptRef = useRef<() => void>(() => undefined);
  const runtimeAvailableRef = useRef(runtimeAvailable);
  const explicitRuntimeStartRef = useRef(false);
  const [connection, setConnection] = useState<
    'CONNECTING' | 'CONNECTED' | 'DISCONNECTED' | 'ERROR'
  >('CONNECTING');
  const [message, setMessage] = useState('');
  const [diagnosticCode, setDiagnosticCode] = useState('');
  const [role, setRole] = useState<TerminalRole>('VIEW_ONLY');
  // Nobody types here: this terminal takes the keyboard when the person does.
  const [keyboardFree, setKeyboardFree] = useState(false);
  const keyboardRef = useRef<FreeKeyboard | null>(null);
  const [ptyTitle, setPtyTitle] = useState('');
  const [recovering, setRecovering] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [boundRuntimeId, setBoundRuntimeId] = useState(runtimeId || '');
  const [connectNonce, setConnectNonce] = useState(0);
  const [askOpen, setAskOpen] = useState(false);
  const [preparationOpen, setPreparationOpen] = useState(false);
  const [skillsSearch, setSkillsSearch] = useState('');
  const [selectedSkillCategory, setSelectedSkillCategory] = useState('all');
  const [copiedSkillId, setCopiedSkillId] = useState<string | null>(null);
  const [askPrompt, setAskPrompt] = useState('');
  const [availableSkills, setAvailableSkills] = useState<AgentTerminalSkill[]>([]);
  const [selectedSkills, setSelectedSkills] = useState<string[]>([]);
  const [asking, setAsking] = useState(false);
  const [askFeedback, setAskFeedback] = useState('');
  const [modeAction, setModeAction] = useState<'Applying' | 'Restarting' | 'Ready' | 'Error' | ''>(
    '',
  );
  const [selectedMode, setSelectedMode] = useState<'Safe' | 'YOLO'>(
    mode === 'YOLO' ? 'YOLO' : 'Safe',
  );
  const [loadingMode, setLoadingMode] = useState(true);
  const [pendingMode, setPendingMode] = useState<'Safe' | 'YOLO' | null>(null);
  const [closeConfirmOpen, setCloseConfirmOpen] = useState(false);
  const [promotionPrompt, setPromotionPrompt] = useState('');
  const [missionAdmissionInProgress, setMissionAdmissionInProgress] = useState(false);
  const [promotionNotice, setPromotionNotice] = useState(() =>
    initialRecovery?.noticeKey ? t(initialRecovery.noticeKey) : '',
  );
  const [blockedPromotionPrompt, setBlockedPromotionPrompt] = useState(
    () => initialRecovery?.prompt || '',
  );
  const [promotionPromptRestored, setPromotionPromptRestored] = useState(false);
  const promotionPromptRestoredRef = useRef(promotionPromptRestored);
  promotionPromptRestoredRef.current = promotionPromptRestored;
  const admissionPromptRef = useRef('');
  const admissionPromptIdRef = useRef('');
  const recoverablePromptIdRef = useRef(initialRecovery?.id || '');
  const recoveryNoticeKeyRef = useRef(initialRecovery?.noticeKey || '');
  const cancelledAdmissionPromptIDsRef = useRef(new Set<string>());
  const knownRejectedInitialPromptIDsRef = useRef(new Set<string>());
  const handledPromotionOutcomeIDsRef = useRef(new Set<string>());
  const recoveryPasteRef = useRef('');
  const blockedPromotionPromptRef = useRef(blockedPromotionPrompt);
  blockedPromotionPromptRef.current = blockedPromotionPrompt;
  const promotionNoticeRef = useRef(promotionNotice);
  promotionNoticeRef.current = promotionNotice;
  const [deleteConfirmOpen, setDeleteConfirmOpen] = useState(false);
  const [closing, setClosing] = useState(false);
  const [needsResourceSelection, setNeedsResourceSelection] = useState(false);
  const [connectingForMs, setConnectingForMs] = useState(0);
  // Retrying every few seconds without end: the person needs a way to act.
  const [slowRetry, setSlowRetry] = useState(false);
  const liveChrome = usePtyLiveChromeOptional();
  const liveTitleKeyRef = useRef(liveTitleKey);
  liveTitleKeyRef.current = liveTitleKey;
  const liveChromeRef = useRef(liveChrome);
  liveChromeRef.current = liveChrome;
  const onBoundRuntimeChangeRef = useRef(onBoundRuntimeChange);
  onBoundRuntimeChangeRef.current = onBoundRuntimeChange;
  const ptyChromeRef = useRef({ title: '', questionnaire: false });
  // Minimized desktop/mosaic windows stay mounted (PTY and WebSocket alive) but
  // must not run layout work: fits, redraw pulses and the connecting timer pause
  // while hidden and a single clean fit runs once the window is restored.
  const surfaceHidden = useWorkspaceViewHidden(liveTitleKey);
  const surfaceHiddenRef = useRef(surfaceHidden);
  surfaceHiddenRef.current = surfaceHidden;
  const [searchOpen, setSearchOpen] = useState(false);
  const searchAddonRef = useRef<SearchAddon | null>(null);
  const [fontSize, setFontSize] = useState<number>(() => getStoredTerminalFontSize());
  // The size a new or rebuilt terminal starts with follows the latest choice.
  const fontSizeRef = useRef(fontSize);
  fontSizeRef.current = fontSize;
  const [isScrolledUp, setIsScrolledUp] = useState(false);
  const [followsOutput, setFollowsOutput] = useState(true);
  const followsOutputRef = useRef(true);
  const fitAddonRef = useRef<FitAddon | null>(null);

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
    // Keep the last valid PTY grid while a panel is hidden or collapsed.
    if (!element?.isConnected || element.clientWidth === 0 || element.clientHeight === 0) return;
    if (panel && panel.dataset.active !== 'true') return;
    try {
      fitAddonRef.current?.fit();
    } catch {
      // Ignore fit measurement errors during transition
    }
  }, [fontSize]);

  useEffect(() => {
    setBoundRuntimeId((current) => nextBoundRuntimeId(current, runtimeId, preferredRuntimeId));
  }, [runtimeId, preferredRuntimeId]);

  useEffect(() => {
    const wasAvailable = runtimeAvailableRef.current;
    runtimeAvailableRef.current = runtimeAvailable;
    if (runtimeAvailable || wasAvailable !== runtimeAvailable) {
      explicitRuntimeStartRef.current = false;
    }
    if (!wasAvailable && runtimeAvailable && !runtimeId?.trim() && !preferredRuntimeId?.trim()) {
      (containerRef.current as AgentTerminalHostElement | null)?.__triggerReconnect?.();
    }
  }, [runtimeAvailable, runtimeId, preferredRuntimeId]);

  useEffect(() => {
    let active = true;
    setLoadingMode(true);
    void nexus
      .getAgentConfig(agentId)
      .then(({ config }) => {
        if (active) setSelectedMode(executionModeFromOptions(config.options));
      })
      .catch(() => {
        if (active) setSelectedMode(mode === 'YOLO' ? 'YOLO' : 'Safe');
      })
      .finally(() => {
        if (active) setLoadingMode(false);
      });
    return () => {
      active = false;
    };
  }, [agentId, mode]);

  useEffect(() => {
    const key = liveTitleKey;
    const chrome = liveChromeRef.current;
    return () => {
      if (key) chrome?.clearLive(key);
    };
  }, [liveTitleKey]);

  useEffect(() => {
    if (connection !== 'CONNECTING' || recovering || surfaceHidden) {
      setConnectingForMs(0);
      return;
    }
    const started = Date.now();
    const timer = window.setInterval(() => setConnectingForMs(Date.now() - started), 200);
    return () => window.clearInterval(timer);
  }, [connection, recovering, surfaceHidden]);

  const rebindTerminal = (nextRuntimeId?: string) => {
    const trimmed = (nextRuntimeId || '').trim();
    if (trimmed) {
      explicitRuntimeStartRef.current = true;
      runtimeAvailableRef.current = true;
      setBoundRuntimeId(trimmed);
      onBoundRuntimeChangeRef.current?.(trimmed);
    }
    setNeedsResourceSelection(false);
    setMessage('');
    setDiagnosticCode('');
    setConnection('CONNECTING');
    // Always bump nonce — parent may already have synced the same runtime_id,
    // so boundRuntimeId alone would not remount the WebSocket effect.
    setConnectNonce((n) => n + 1);
  };

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    if (recoveryNoticeKeyRef.current) {
      setPromotionNotice(tRef.current(recoveryNoticeKeyRef.current));
    }

    setMissionAdmissionInProgress(false);
    setPromotionPrompt('');
    let disposed = false;
    let terminalTraceEnabled = false;
    let reconnectAttempt = 0;
    let cancelReconnect: (() => void) | undefined;
    let connectTimeout: number | undefined;
    let initialPromptAckTimer: number | undefined;
    let openedOnce = false;
    // An open socket is not an attach: only the end of the replay proves one.
    let attachedOnce = false;
    // A reattach replays historical ANSI commands, and applying them over the
    // existing screen is not idempotent. The screen is cleared only when the
    // replay arrives, so a failed attempt leaves the last output readable.
    let replayPending = false;
    const clearForReplay = () => {
      if (!replayPending) return;
      replayPending = false;
      // RIS goes through the same ordered write queue as the replay.
      resetTerminalForReplay(term);
    };
    let stopReconnect = false;
    const roleRef: { current: TerminalRole } = { current: 'VIEW_ONLY' };
    const keyboard = new FreeKeyboard(() => {
      const socket = wsRef.current;
      if (socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type: 'lease_acquire', if_free: true }));
      }
    });
    keyboardRef.current = keyboard;
    setKeyboardFree(false);
    const typing = (event: KeyboardEvent) => {
      if (isTypingKey(event)) keyboard.intend();
    };
    const writing = () => keyboard.intend();
    container.addEventListener('keydown', typing, true);
    container.addEventListener('paste', writing, true);
    container.addEventListener('compositionstart', writing, true);
    // Buffers split control-RPC lines across output messages (see ProtocolScrubber).
    let protocolScrubber = new ProtocolScrubber();
    let lastError = '';
    let lastFailureCode = '';
    let termInstance: Terminal | null = null;
    let openFrame: number | undefined;

    (container as AgentTerminalHostElement).__triggerReconnect = () => {
      stopReconnect = false;
      reconnectAttempt = 0;
      lastError = '';
      cancelReconnect?.();
      cancelReconnect = undefined;
      connect();
    };

    (container as AgentTerminalHostElement).__takeControl = () => {
      const ws = wsRef.current;
      if (ws?.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'lease_acquire' }));
      }
      termInstance?.focus();
    };

    // Shared construction path (review item 5): the two terminal hosts now
    // build identical terminals — theme, fonts, scrollback, link provider,
    // search addon (this host previously lacked it) and keyboard semantics
    // all come from terminalFactory. Input stays enabled here; the lease
    // frames gate it per role.
    let sendNewline = () => {};
    const bundle = createTerminalBundle({
      onNewline: () => sendNewline(),
      container,
      fontSize: fontSizeRef.current,
      disableStdin: false,
      onOpenSearch: () => setSearchOpen(true),
      session: () => ({ runtimeId: boundRuntimeId, projectId }),
    });
    searchAddonRef.current = bundle.search;
    const term = bundle.term;
    termInstance = term;
    termRef.current = term;

    const scrollListener = term.onScroll(() => {
      if (disposed) return;
      const buf = term.buffer.active;
      const atBottom = shouldAutoScrollToBottom(buf.viewportY, buf.baseY);
      setIsScrolledUp(!atBottom);
    });

    const fit = bundle.fit;
    fitAddonRef.current = fit;

    const publishChrome = (nextTitle?: string, questionnaire?: boolean) => {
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
      const trimmed = String(nextTitle || '').trim();
      if (trimmed) publishChrome(trimmed);
    });

    const panel = container.closest<HTMLElement>('.nx-workspace-panel');

    // Shared fit/resize policy (review item 5): the same controller the
    // read-only pane uses — gates, lease authorization via roleRef, font
    // watching and the TUI redraw pulses. The socket lives in wsRef and is
    // re-created on reconnect; the callbacks read the current one.
    const fitController = createTerminalFitController({
      term,
      fit,
      container,
      isDisposed: () => disposed,
      isSessionReady: () => openedOnce,
      isSurfaceActive: () => !panel || panel.dataset.active === 'true',
      mayResize: () => roleRef.current === 'CONTROL' || keyboard.isFree,
      isTransportOpen: () => wsRef.current?.readyState === WebSocket.OPEN,
      sendResize: (next) => wsRef.current?.send(JSON.stringify({ type: 'resize', ...next })),
      // A minimized window keeps its last valid grid: measuring a hidden
      // node costs a forced layout and never produces a usable size.
      extraGate: () => !surfaceHiddenRef.current,
    });

    const fitAndResize = (force = false) => fitController.fitAndResize(force);

    // Keep parsing PTY bytes even when a workspace panel is hidden. Its
    // last valid xterm geometry remains stable until activation; holding the
    // stream in pendingOutput previously grew without bound and replayed old
    // incremental ANSI commands against an unrelated screen state.
    const isPanelActive = () => !panel || panel.dataset.active === 'true';
    const writeTerminalOutput = (data: string) =>
      streamTerminalOutput(
        term,
        data,
        isPanelActive,
        () => disposed,
        () => followsOutputRef.current,
      );
    const refreshVisibleTerminal = () =>
      refreshTerminalAfterActivation(term, isPanelActive, () => disposed);

    const scheduleRedrawPulse = () => fitController.scheduleRedrawPulse();

    fitController.start();

    const clearInitialPromptAckTimer = () => {
      if (initialPromptAckTimer === undefined) return;
      window.clearTimeout(initialPromptAckTimer);
      initialPromptAckTimer = undefined;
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
      recoverablePromptIdRef.current = nextId;
      recoveryNoticeKeyRef.current = noticeKey;
      setBlockedPromotionPrompt(nextPrompt);
      setPromotionNotice(tRef.current(noticeKey));
      setPromotionPromptRestored(false);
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
      recoverablePromptIdRef.current = '';
      recoveryNoticeKeyRef.current = '';
      setPromotionNotice('');
      setBlockedPromotionPrompt('');
      setPromotionPromptRestored(false);
      promotionPromptRestoredRef.current = false;
    };

    const scheduleInitialPromptAckTimeout = (socket: WebSocket, promptId: string) => {
      clearInitialPromptAckTimer();
      initialPromptAckTimer = window.setTimeout(() => {
        initialPromptAckTimer = undefined;
        if (wsRef.current === socket && readInitialPromptReceipt(agentId, promptId) === 'pending') {
          preserveUnconfirmedInitialPrompt(promptId);
        }
      }, TERMINAL_INITIAL_PROMPT_ACK_TIMEOUT_MS);
    };

    const preserveUnconfirmedInitialPrompt = (promptId: string) => {
      const prompt = String(initialPromptRef.current || '').trim();
      if (!prompt) return;
      sentInitialPromptIdsRef.current.add(promptId);
      persistRecoverablePrompt(promptId, prompt, 'terminal.initialPromptDeliveryUnknown');
      setMessage(tRef.current('terminal.initialPromptDeliveryUnknown'));
    };

    const maybeSendInitialPrompt = () => {
      const ws = wsRef.current;
      const prompt = normalizeInitialPrompt(initialPromptRef.current);
      const promptId = (initialPromptIdRef.current || '').trim();
      if (
        prompt &&
        promptId &&
        !sentInitialPromptIdsRef.current.has(promptId) &&
        (roleRef.current === 'CONTROL' || keyboard.isFree) &&
        ws?.readyState === WebSocket.OPEN
      ) {
        const receipt = readInitialPromptReceipt(agentId, promptId);
        if (receipt === 'acknowledged' || receipt === 'discarded') {
          sentInitialPromptIdsRef.current.add(promptId);
          onInitialPromptStoredRef.current?.();
          return;
        }
        if (receipt === 'pending') {
          preserveUnconfirmedInitialPrompt(promptId);
          return;
        }
        if (roleRef.current !== 'CONTROL') {
          // The person asked for this when starting the agent.
          keyboard.intend();
          return;
        }
        writeInitialPromptReceipt(agentId, promptId, 'pending');
        try {
          ws.send(JSON.stringify({ type: 'input', id: promptId, data: prompt }));
        } catch {
          preserveUnconfirmedInitialPrompt(promptId);
          return;
        }
        sentInitialPromptIdsRef.current.add(promptId);
        scheduleInitialPromptAckTimeout(ws, promptId);
      }
    };
    maybeSendInitialPromptRef.current = maybeSendInitialPrompt;

    const preserveInterruptedAdmissionPrompt = () => {
      const prompt = admissionPromptRef.current;
      if (!prompt) return;
      persistRecoverablePrompt(
        admissionPromptIdRef.current,
        prompt,
        'terminal.promotion.admissionInterrupted',
      );
      admissionPromptRef.current = '';
      admissionPromptIdRef.current = '';
    };

    const failPermanently = (detail?: string, attachCode?: string) => {
      stopReconnect = true;
      const diagnosticCode = attachCode || lastFailureCode || 'TERMINAL_ATTACH_FAILED';
      setDiagnosticCode(diagnosticCode);
      console.warn(
        '[nexus:terminal]',
        JSON.stringify({
          event: 'terminal.attach.failed',
          phase: 'TRANSPORT',
          code: diagnosticCode,
          agentId,
          runtimeId: boundRuntimeId,
          reconnectAttempts: reconnectAttempt,
        }),
      );
      cancelReconnect?.();
      cancelReconnect = undefined;
      setRecovering(false);
      setConnection('ERROR');
      const failure = terminalAttachFailure(detail, attachCode);
      if (failure.kind === 'generic') {
        setMessage(tRef.current('terminal.attachFailedGeneric'));
      } else if (failure.kind === 'runtime_incompatible') {
        setMessage(tRef.current('terminal.runtimeAttachIncompatible'));
      } else if (failure.kind === 'fatal_with_detail') {
        setMessage(`${failure.detail} ${tRef.current('terminal.attachFailedRecoverHint')}`);
      } else {
        setMessage(failure.detail);
      }
    };

    const scheduleReconnect = (detail?: string) => {
      if (disposed || stopReconnect || cancelReconnect) return;
      if (detail && isFatalTerminalAttachError(detail)) {
        failPermanently(detail);
        return;
      }
      const delay = terminalRetryDelay(reconnectAttempt, attachedOnce);
      if (delay === null) {
        failPermanently(detail);
        return;
      }
      reconnectAttempt += 1;
      setConnection('CONNECTING');
      setSlowRetry(delay === TERMINAL_SLOW_RETRY_MS);
      setMessage(
        delay === TERMINAL_SLOW_RETRY_MS
          ? tRef.current('terminal.connectionLost')
          : tRef.current('terminal.reconnecting', { delay }),
      );
      cancelReconnect = scheduleTerminalRetry(() => {
        cancelReconnect = undefined;
        connect();
      }, delay);
    };

    const connect = async () => {
      if (disposed || stopReconnect) return;
      if (
        !shouldAttemptAgentTerminalAttach(
          runtimeAvailableRef.current,
          explicitRuntimeStartRef.current,
        )
      ) {
        failPermanently(tRef.current('terminal.recoverNoticeStopped'), 'RUNTIME_NOT_ACTIVE');
        return;
      }
      setConnection('CONNECTING');
      if (!openedOnce) setMessage('');
      lastError = '';
      lastFailureCode = '';
      term.options.disableStdin = true;
      // A connection has its own protocol fragments. Never concatenate a
      // partial previous-session envelope with a replayed history frame.
      protocolScrubber = new ProtocolScrubber();

      const previous = wsRef.current;
      if (previous) {
        previous.onclose = null;
        previous.onerror = null;
        previous.onmessage = null;
        if (
          previous.readyState === WebSocket.OPEN ||
          previous.readyState === WebSocket.CONNECTING
        ) {
          previous.close();
        }
        if (wsRef.current === previous) wsRef.current = null;
      }

      let wsProto = window.location.protocol;
      let wsHost = window.location.host;
      const desktopBase = getDesktopWebSocketBaseUrl();
      if (desktopBase) {
        try {
          const parsed = new URL(desktopBase);
          wsProto = parsed.protocol;
          wsHost = parsed.host;
        } catch {
          // ignore
        }
      }
      const token = getDesktopAuthToken();

      const ws = new WebSocket(
        agentTerminalWebSocketURL(wsProto, wsHost, agentId, boundRuntimeId, token),
      );
      wsRef.current = ws;
      connectTimeout = window.setTimeout(() => {
        if (disposed || stopReconnect || ws.readyState !== WebSocket.CONNECTING) return;
        lastFailureCode = 'TERMINAL_CONNECT_TIMEOUT';
        lastError = tRef.current('terminal.connectTimeout', {
          defaultValue: 'Tempo limite excedido ao conectar o terminal.',
        });
        setDiagnosticCode(lastFailureCode);
        console.warn(
          '[nexus:terminal]',
          JSON.stringify({
            event: 'terminal.connect.timeout',
            phase: 'TRANSPORT',
            code: lastFailureCode,
            agentId,
            runtimeId: boundRuntimeId,
            reconnectAttempt,
            timeoutMs: TERMINAL_CONNECT_TIMEOUT_MS,
          }),
        );
        ws.close();
      }, TERMINAL_CONNECT_TIMEOUT_MS);
      roleRef.current = 'VIEW_ONLY';
      setRole('VIEW_ONLY');
      keyboard.disconnected();
      setKeyboardFree(false);

      ws.onopen = () => {
        if (connectTimeout !== undefined) window.clearTimeout(connectTimeout);
        connectTimeout = undefined;
        term.options.disableStdin = true;
        lastFailureCode = '';
        setDiagnosticCode('');
        const isReconnect = openedOnce;
        replayPending = openedOnce;
        openedOnce = true;
        setRecovering(false);
        setConnection('CONNECTED');
        setModeAction((current) => (current === 'Restarting' ? 'Ready' : current));
        setMessage((current) =>
          current === tRef.current('terminal.restartingRuntime')
            ? tRef.current('common.ready', { defaultValue: 'Ready' })
            : '',
        );
        openFrame = window.requestAnimationFrame(() => {
          openFrame = undefined;
          if (!canRunTerminalFrame({ disposed, socketOpen: ws.readyState === WebSocket.OPEN })) {
            return;
          }
          fitAndResize(true);
          refreshVisibleTerminal();
          if (disposed) return;
          // The first connection follows a click; a reconnection does not.
          if (
            (!panel || panel.dataset.active === 'true') &&
            (!isReconnect || mayTakeFocus(container))
          ) {
            term.focus();
          }
          scheduleRedrawPulse();
        });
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
        const payload = envelope.payload;
        if (payload.type === 'trace_config') {
          terminalTraceEnabled = payload.data === 'enabled';
        } else if (payload.type === 'input_ack') {
          const promptId = String(payload.id || '').trim();
          if (promptId && promptId === (initialPromptIdRef.current || '').trim()) {
            const followsConfirmedCancellation =
              cancelledAdmissionPromptIDsRef.current.delete(promptId);
            clearInitialPromptAckTimer();
            writeInitialPromptReceipt(agentId, promptId, 'acknowledged');
            sentInitialPromptIdsRef.current.add(promptId);
            onInitialPromptStoredRef.current?.();
            if (
              shouldClearInitialPromptRecoveryOnAck(
                promptId,
                recoverablePromptIdRef.current,
                followsConfirmedCancellation,
              )
            ) {
              clearTerminalMissionRecovery(recoveryScope, promptId);
              recoverablePromptIdRef.current = '';
              recoveryNoticeKeyRef.current = '';
              setPromotionNotice('');
              setBlockedPromotionPrompt('');
              setPromotionPromptRestored(false);
            }
          }
        } else if (payload.type === 'input_rejected') {
          const promptId = String(payload.id || '').trim();
          if (promptId && promptId === (initialPromptIdRef.current || '').trim()) {
            clearInitialPromptAckTimer();
            if (
              knownRejectedInitialPromptIDsRef.current.delete(promptId) ||
              readTerminalMissionRecovery(recoveryScope)?.id === promptId
            ) {
              writeInitialPromptReceipt(agentId, promptId, 'discarded');
              onInitialPromptStoredRef.current?.();
            } else {
              preserveUnconfirmedInitialPrompt(promptId);
            }
          }
        } else if (payload.type === 'replay_complete') {
          clearForReplay();
          attachedOnce = true;
          reconnectAttempt = 0;
          setSlowRetry(false);
          // The server finished its ring replay. A zero-byte write waits for
          // earlier queued xterm writes, so repaint follows ANSI parsing.
          term.write('', () => {
            if (disposed || wsRef.current !== ws) return;
            fitAndResize(true);
            refreshVisibleTerminal();
          });
        } else if (payload.type === 'output' && payload.data) {
          clearForReplay();
          const cleaned = protocolScrubber.scrub(String(payload.data));
          if (cleaned) {
            ingestOutput(cleaned);
            writeTerminalOutput(cleaned);
          }
        } else if (payload.type === 'lease') {
          const next = normalizeTerminalRole(payload.role);
          if (next !== 'CONTROL') setPromotionPrompt('');
          if (next === 'CONTROL') {
            setMissionAdmissionInProgress(false);
          } else if (payload.code === 'MISSION_ADMISSION_IN_PROGRESS') {
            setMissionAdmissionInProgress(true);
          } else if (payload.code === 'MISSION_ADMISSION_RELEASED') {
            setMissionAdmissionInProgress(false);
          }
          const gainedControl = next === 'CONTROL' && roleRef.current !== 'CONTROL';
          roleRef.current = next;
          let typed = '';
          if (next === 'CONTROL') typed = keyboard.granted();
          else if (payload.code === 'LEASE_FREE') keyboard.free();
          else keyboard.taken();
          setKeyboardFree(keyboard.isFree);
          if (gainedControl || keyboard.isFree) {
            // A newly acquired writer must publish its own current PTY grid.
            // Read-only peers never resize another client's terminal.
            fitController.resetLastSentSize();
            fitAndResize(true);
          }
          term.options.disableStdin = !(terminalInputEnabled(next) || keyboard.isFree);
          setRole(next);
          if (typed) ws.send(JSON.stringify({ type: 'input', data: typed }));
          setMessage(
            next === 'CONTROL' || keyboard.isFree
              ? ''
              : payload.code === 'MISSION_ADMISSION_IN_PROGRESS'
                ? tRef.current('terminal.promotion.admissionInputPaused')
                : payload.code === 'MISSION_ADMISSION_RELEASED'
                  ? ''
                  : tRef.current('terminal.readOnlyNotice'),
          );
          if (
            (next === 'CONTROL' || keyboard.isFree) &&
            (!panel || panel.dataset.active === 'true')
          ) {
            window.requestAnimationFrame(() => {
              if (mayTakeFocus(container)) term.focus();
            });
          }
          maybeSendInitialPrompt();
        } else if (payload.type === 'runtime_changed') {
          const nextId = parseRuntimeChangedId(payload.data);
          setMessage(tRef.current('terminal.rebinding'));
          // Prevent reconnect on the old generation; remount against the new id.
          stopReconnect = true;
          cancelReconnect?.();
          cancelReconnect = undefined;
          try {
            closeTerminalClientSide(ws, 'runtime generation changed');
          } catch {
            // ignore
          }
          if (nextId) {
            setBoundRuntimeId(nextId);
            onBoundRuntimeChangeRef.current?.(nextId);
            setNeedsResourceSelection(false);
            setConnection('CONNECTING');
            setConnectNonce((n) => n + 1);
          } else {
            stopReconnect = false;
            scheduleReconnect(tRef.current('terminal.rebinding'));
          }
        } else if (payload.type === 'title' && payload.data) {
          const next = String(payload.data).trim();
          publishChrome(extractOscTitle(next) || next);
        } else if (payload.type === 'attention') {
          if (payload.dynamic_title) publishChrome(String(payload.dynamic_title));
          const kind = String(payload.attention_kind || payload.prompt_kind || '');
          if (kind === 'needs_user' || kind === 'choice' || kind === 'yn' || kind === 'free_text') {
            publishChrome(undefined, true);
          }
        } else if (payload.type === 'promotion') {
          const promotionRole = String(payload.role || '').toUpperCase();
          const promotionID = String(payload.id || '');
          const admissionID = String(payload.admission_id || '');
          const outcomeKey = admissionID || promotionID;
          if (
            isInitialPromptAcceptedOutcome(
              promotionRole,
              promotionID,
              initialPromptIdRef.current || '',
            )
          ) {
            const initialPromptId = (initialPromptIdRef.current || '').trim();
            clearInitialPromptAckTimer();
            writeInitialPromptReceipt(agentId, initialPromptId, 'acknowledged');
            sentInitialPromptIdsRef.current.add(initialPromptId);
            cancelledAdmissionPromptIDsRef.current.delete(initialPromptId);
            onInitialPromptStoredRef.current?.();
            if (recoverablePromptIdRef.current === initialPromptId) {
              clearTerminalMissionRecovery(recoveryScope, initialPromptId);
              recoverablePromptIdRef.current = '';
              recoveryNoticeKeyRef.current = '';
              setPromotionNotice('');
              setBlockedPromotionPrompt('');
              setPromotionPromptRestored(false);
            }
          }
          const isTerminalPromotion =
            promotionRole === 'CANCELLED' ||
            promotionRole === 'PROMOTED' ||
            promotionRole === 'FALLBACK' ||
            promotionRole === 'BLOCKED';
          const isUnknownAdmission =
            promotionRole === 'BLOCKED' && payload.code === 'MISSION_ADMISSION_UNKNOWN';
          const isSettledOutcome = isTerminalPromotion && !isUnknownAdmission;
          if (
            isSettledOutcome &&
            outcomeKey &&
            hasHandledAgentPromotion(agentId, outcomeKey, handledPromotionOutcomeIDsRef.current)
          ) {
            if (
              (promotionRole === 'PROMOTED' || promotionRole === 'FALLBACK') &&
              promotionID === recoverablePromptIdRef.current
            ) {
              clearTerminalMissionRecovery(recoveryScope, promotionID);
              recoverablePromptIdRef.current = '';
              recoveryNoticeKeyRef.current = '';
              setPromotionNotice('');
              setBlockedPromotionPrompt('');
              setPromotionPromptRestored(false);
            }
            return;
          }
          const returnedPrompt = String(payload.prompt || '');
          if (promotionRole === 'ASK') {
            setPromotionPrompt(String(payload.data || ''));
          } else if (promotionRole === 'STARTING') {
            setMissionAdmissionInProgress(true);
            const initialPromptId = (initialPromptIdRef.current || '').trim();
            if (
              shouldRenewInitialPromptAckTimeout(promotionRole, promotionID, initialPromptId) &&
              readInitialPromptReceipt(agentId, initialPromptId) === 'pending'
            ) {
              scheduleInitialPromptAckTimeout(ws, initialPromptId);
            }
            if (returnedPrompt) {
              admissionPromptRef.current = returnedPrompt;
              admissionPromptIdRef.current = promotionID;
            }
            if (payload.code === 'MISSION_ADMISSION_INPUT_PAUSED') {
              setMessage(tRef.current('terminal.promotion.admissionInputPaused'));
            } else if (payload.code === 'MISSION_ADMISSION_CANCEL_REQUESTED') {
              setMessage(tRef.current('terminal.promotion.cancelRequested'));
            } else {
              setMessage(String(payload.data || tRef.current('terminal.promotion.missionPending')));
            }
          } else if (promotionRole === 'CANCELLED') {
            setMissionAdmissionInProgress(false);
            setPromotionPrompt('');
            if (promotionID === (initialPromptIdRef.current || '').trim()) {
              clearInitialPromptAckTimer();
            }
            const preservedPrompt = returnedPrompt || admissionPromptRef.current;
            if (preservedPrompt) {
              if (promotionID === (initialPromptIdRef.current || '').trim()) {
                cancelledAdmissionPromptIDsRef.current.add(promotionID);
              }
              persistRecoverablePrompt(
                promotionID || admissionPromptIdRef.current,
                preservedPrompt,
                'terminal.promotion.admissionCancelled',
              );
            }
            setMessage(
              payload.code === 'MISSION_ADMISSION_CANCELLED'
                ? tRef.current('terminal.promotion.admissionCancelled')
                : '',
            );
            admissionPromptRef.current = '';
            admissionPromptIdRef.current = '';
          } else if (promotionRole === 'PROMOTED') {
            setMissionAdmissionInProgress(false);
            const matchesRecoverable = promotionMatchesRecovery(
              promotionID,
              recoverablePromptIdRef.current,
              admissionPromptIdRef.current,
              admissionPromptRef.current || returnedPrompt,
              blockedPromotionPromptRef.current,
            );
            if (matchesRecoverable) {
              clearRecoverablePrompt(recoverablePromptIdRef.current || promotionID || undefined);
            }
            admissionPromptRef.current = '';
            admissionPromptIdRef.current = '';
            setMessage(tRef.current('terminal.promotion.started'));
          } else if (promotionRole === 'FALLBACK' || promotionRole === 'BLOCKED') {
            setMissionAdmissionInProgress(false);
            if (
              promotionRole === 'BLOCKED' &&
              promotionID === (initialPromptIdRef.current || '').trim() &&
              payload.code !== 'MISSION_ADMISSION_UNKNOWN'
            ) {
              clearInitialPromptAckTimer();
              knownRejectedInitialPromptIDsRef.current.add(promotionID);
            }
            setMessage(
              promotionRole === 'FALLBACK'
                ? tRef.current('terminal.promotion.missionFallback')
                : payload.code === 'MISSION_PROMPT_TOO_LARGE'
                  ? tRef.current('terminal.promotion.promptTooLarge')
                  : payload.code === 'MISSION_ADMISSION_UNKNOWN'
                    ? tRef.current('terminal.promotion.admissionUnknown')
                    : payload.code === 'MISSION_ADMISSION_BLOCKED'
                      ? tRef.current('terminal.promotion.admissionBlocked')
                      : String(payload.data || tRef.current('terminal.promotion.recoveryTitle')),
            );
            const preservedPrompt = returnedPrompt || admissionPromptRef.current;
            if (promotionRole === 'BLOCKED' && preservedPrompt) {
              const noticeKey =
                payload.code === 'MISSION_ADMISSION_UNKNOWN'
                  ? 'terminal.promotion.admissionUnknown'
                  : payload.code === 'MISSION_ADMISSION_BLOCKED'
                    ? 'terminal.promotion.admissionBlocked'
                    : 'terminal.promotion.recoveryTitle';
              persistRecoverablePrompt(
                promotionID || admissionPromptIdRef.current,
                preservedPrompt,
                noticeKey,
              );
            } else if (promotionRole === 'BLOCKED') {
              if (
                promotionID === (initialPromptIdRef.current || '').trim() &&
                payload.code !== 'MISSION_ADMISSION_UNKNOWN'
              ) {
                writeInitialPromptReceipt(agentId, promotionID, 'discarded');
                onInitialPromptStoredRef.current?.();
              }
              if (!blockedPromotionPromptRef.current) {
                setPromotionNotice(
                  payload.code === 'MISSION_PROMPT_TOO_LARGE'
                    ? tRef.current('terminal.promotion.promptTooLarge')
                    : payload.code === 'MISSION_ADMISSION_UNKNOWN'
                      ? tRef.current('terminal.promotion.admissionUnknown')
                      : payload.code === 'MISSION_ADMISSION_BLOCKED'
                        ? tRef.current('terminal.promotion.admissionBlocked')
                        : String(payload.data || tRef.current('terminal.promotion.recoveryTitle')),
                );
              }
            } else if (
              promotionMatchesRecovery(
                promotionID,
                recoverablePromptIdRef.current,
                admissionPromptIdRef.current,
                admissionPromptRef.current || returnedPrompt,
                blockedPromotionPromptRef.current,
              )
            ) {
              clearRecoverablePrompt(recoverablePromptIdRef.current || promotionID || undefined);
            }
            admissionPromptRef.current = '';
            admissionPromptIdRef.current = '';
          }
          if (isSettledOutcome && outcomeKey) {
            markHandledAgentPromotion(agentId, outcomeKey, handledPromotionOutcomeIDsRef.current);
          }
          if (promotionRole === 'DELEGATED') {
            setMessage(tRef.current('terminal.promotion.turnDelegated'));
          }
        } else if (payload.type === 'error') {
          const code = typeof payload.code === 'string' ? payload.code : '';
          const detail =
            code === 'HOST_LEASE_TRANSFER_FAILED' || code === 'HOST_LEASE_WRITE_FAILED'
              ? tRef.current('terminal.controlUnavailable')
              : code === 'MISSION_ADMISSION_NOT_OWNER'
                ? tRef.current('terminal.promotion.cancelNotOwner')
                : code === 'MISSION_ADMISSION_NOT_ACTIVE'
                  ? tRef.current('terminal.promotion.cancelNotActive')
                  : String(payload.data ?? 'Terminal error');
          if (code) lastFailureCode = code;
          lastError = detail;
          if (code === 'RUNTIME_ATTACH_INCOMPATIBLE') {
            failPermanently(detail, code);
            closeTerminalClientSide(ws, 'runtime attach incompatible');
          } else {
            setMessage(detail);
          }
          if (code !== 'RUNTIME_ATTACH_INCOMPATIBLE' && isFatalTerminalAttachError(detail)) {
            // A dead transport is not proof that the runtime should be
            // relaunched. Recovery is only performed by the explicit
            // Recover/Start action in the overlay.
            failPermanently(detail);
            closeTerminalClientSide(ws, 'fatal attach error');
          }
        }
      };

      ws.onerror = () => {
        if (!disposed && !stopReconnect) {
          if (!lastFailureCode) lastFailureCode = 'TERMINAL_TRANSPORT_ERROR';
          setDiagnosticCode(lastFailureCode);
          setMessage(tRef.current('terminal.transportError'));
        }
      };

      ws.onclose = () => {
        clearInitialPromptAckTimer();
        setPromotionPrompt('');
        setMissionAdmissionInProgress(false);
        setRole('VIEW_ONLY');
        const initialPromptId = (initialPromptIdRef.current || '').trim();
        if (
          initialPromptId &&
          sentInitialPromptIdsRef.current.has(initialPromptId) &&
          readInitialPromptReceipt(agentId, initialPromptId) === 'pending'
        ) {
          preserveUnconfirmedInitialPrompt(initialPromptId);
        }
        preserveInterruptedAdmissionPrompt();
        if (connectTimeout !== undefined) window.clearTimeout(connectTimeout);
        connectTimeout = undefined;
        term.options.disableStdin = true;
        if (wsRef.current === ws) wsRef.current = null;
        if (disposed || stopReconnect) return;
        // Release any buffered split-line tail: the stream ended here and a
        // reconnect starts a fresh scrubber for replayed history.
        const rest = protocolScrubber.flush();
        if (rest) {
          ingestOutput(rest);
          writeTerminalOutput(rest);
        }
        scheduleReconnect(lastError);
      };
    };

    const handleData = (data: string) => {
      let isRecoveryPaste = false;
      if (recoveryPasteRef.current) {
        if (recoveryPasteRef.current.startsWith(data)) {
          recoveryPasteRef.current = recoveryPasteRef.current.slice(data.length);
          isRecoveryPaste = true;
        } else {
          recoveryPasteRef.current = '';
        }
      }
      if (isRecoveryPaste) {
        recoveryPasteRef.current = '';
      } else if (promotionPromptRestoredRef.current && blockedPromotionPromptRef.current) {
        const initialPromptId = (initialPromptIdRef.current || '').trim();
        clearTerminalMissionRecovery(recoveryScope, recoverablePromptIdRef.current);
        if (initialPromptId && recoverablePromptIdRef.current === initialPromptId) {
          writeInitialPromptReceipt(agentId, initialPromptId, 'discarded');
          onInitialPromptStoredRef.current?.();
        }
        clearRecoverablePrompt(recoverablePromptIdRef.current || undefined);
      } else if (
        promotionNoticeRef.current === tRef.current('terminal.promotion.promptTooLarge') &&
        (data.includes('\x15') || data.includes('\x03'))
      ) {
        setPromotionNotice('');
      }
      if (shouldAutoScrollToBottomOnInput(data, followsOutputRef.current)) {
        term.scrollToBottom();
        setIsScrolledUp(false);
      }
      const ws = wsRef.current;
      if (!ws || ws.readyState !== WebSocket.OPEN) return;
      if (!terminalInputEnabled(roleRef.current)) {
        if (shouldForwardTerminalInput(data, true)) {
          keyboard.hold(stripEmbeddedTerminalMetadata(data, true));
        }
        return;
      }
      if (terminalTraceEnabled) {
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
    };
    const dataDisposable = term.onData(handleData);
    sendNewline = () => handleData('\n');

    let flushFrame: number | undefined;
    const panelObserver = panel
      ? new MutationObserver(() => {
          if (panel.dataset.active !== 'true' || flushFrame !== undefined) return;
          flushFrame = window.requestAnimationFrame(() => {
            flushFrame = undefined;
            fitAndResize(true);
            refreshVisibleTerminal();
            if (followsOutputRef.current) term.scrollToBottom();
          });
        })
      : null;
    if (panel)
      panelObserver?.observe(panel, { attributes: true, attributeFilter: ['data-active'] });
    const stopObservingContainer = observeTerminalPaneResize(container, () => {
      if (!surfaceHiddenRef.current) fitAndResize();
    });
    const visibility = () => {
      if (document.hidden) return;
      window.requestAnimationFrame(() => fitAndResize());
    };
    document.addEventListener('visibilitychange', visibility);

    connect();

    return () => {
      preserveInterruptedAdmissionPrompt();
      container.removeEventListener('keydown', typing, true);
      container.removeEventListener('paste', writing, true);
      container.removeEventListener('compositionstart', writing, true);
      disposed = true;
      stopReconnect = true;
      cancelReconnect?.();
      if (connectTimeout !== undefined) window.clearTimeout(connectTimeout);
      clearInitialPromptAckTimer();
      if (openFrame !== undefined) window.cancelAnimationFrame(openFrame);
      if (flushFrame !== undefined) window.cancelAnimationFrame(flushFrame);
      fitController.dispose();
      stopObservingContainer();
      panelObserver?.disconnect();
      document.removeEventListener('visibilitychange', visibility);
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
        dataDisposable.dispose();
      } catch {
        // ignore
      }
      try {
        if (wsRef.current) {
          wsRef.current.onopen = null;
          wsRef.current.onmessage = null;
          wsRef.current.onerror = null;
          wsRef.current.onclose = null;
          wsRef.current.close();
          wsRef.current = null;
        }
      } catch {
        // ignore
      }
      termRef.current = null;
      // link provider, fit addon and the terminal: one teardown owned by the
      // shared factory.
      bundle.dispose();
    };
  }, [agentId, recoveryScope, boundRuntimeId, connectNonce]);

  useEffect(() => {
    maybeSendInitialPromptRef.current();
  }, [initialPrompt, initialPromptId]);

  // A minimized window pauses layout work; the first moment it becomes visible
  // again, one clean fit brings the PTY grid back to the real geometry.
  useEffect(() => {
    if (surfaceHidden) return;
    const container = containerRef.current;
    const term = termRef.current;
    if (!container || !term) return;
    let inner = 0;
    const outer = window.requestAnimationFrame(() => {
      inner = window.requestAnimationFrame(() => {
        if (container.clientWidth === 0 || container.clientHeight === 0) return;
        try {
          fitAddonRef.current?.fit();
        } catch {
          return;
        }
        if (followsOutputRef.current) term.scrollToBottom();
      });
    });
    return () => {
      window.cancelAnimationFrame(outer);
      if (inner) window.cancelAnimationFrame(inner);
    };
  }, [surfaceHidden]);

  const handleManualStartOrRecover = async () => {
    setRecovering(true);
    setNeedsResourceSelection(false);
    setMessage(t('terminal.startingRuntime'));
    try {
      let nextRuntimeId = '';
      if (onRecover) {
        const result = await onRecover();
        nextRuntimeId = runtimeIdFromRecoverResult(result);
      } else {
        const result = await recoverOrStartAgent(agentId);
        nextRuntimeId = runtimeIdFromRecoverResult(result);
      }
      rebindTerminal(nextRuntimeId);
    } catch (e) {
      if (isRequiredResourceError(e)) {
        setNeedsResourceSelection(true);
        setMessage(t('terminal.selectProvider'));
        setConnection('ERROR');
      } else {
        setMessage(e instanceof Error ? e.message : String(e));
        setConnection('ERROR');
      }
    } finally {
      setRecovering(false);
    }
  };

  const handleResourceSelected = async () => {
    setRecovering(true);
    setMessage(t('terminal.startingWithResource'));
    try {
      const result = await nexus.startAgent(agentId);
      rebindTerminal(runtimeIdFromRecoverResult(result));
    } catch (e) {
      setMessage(e instanceof Error ? e.message : String(e));
      setConnection('ERROR');
    } finally {
      setRecovering(false);
    }
  };

  const handleDeleteAgent = () => {
    if (!onDelete || deleting) return;
    setDeleteConfirmOpen(true);
  };

  const executeDeleteAgent = async () => {
    setDeleteConfirmOpen(false);
    if (!onDelete || deleting) return;
    setDeleting(true);
    setMessage(t('terminal.removingAgent'));
    try {
      await onDelete();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : String(e));
      setConnection('ERROR');
    } finally {
      setDeleting(false);
    }
  };

  const loadSkills = async () => {
    try {
      const status = await nexus.getMaestroStatus();
      if (status?.capabilities?.skills) {
        setAvailableSkills(status.capabilities.skills);
      }
    } catch {
      setAvailableSkills([]);
    }
  };

  const handleToggleSkill = (id: string) => {
    setSelectedSkills((prev) =>
      prev.includes(id) ? prev.filter((s) => s !== id) : prev.length < 3 ? [...prev, id] : prev,
    );
  };

  /** Sends through the free keyboard: asked for now, delivered when granted. */
  const typeWhenGranted = (data: string) => {
    keyboardRef.current?.intend();
    keyboardRef.current?.hold(data);
  };

  const handleVoiceTranscript = (text: string) => {
    const socket = wsRef.current;
    if (keyboardRef.current?.isFree && socket) {
      sendVoiceTranscriptToTerminal(
        {
          readyState: socket.readyState,
          url: socket.url,
          send: (frame: string) => typeWhenGranted(String(JSON.parse(frame).data)),
        },
        'CONTROL',
        text,
      );
    } else {
      sendVoiceTranscriptToTerminal(socket, role, text);
    }
    termRef.current?.focus();
  };

  const handleInsertSkillToTerminal = (skill: AgentTerminalSkill) => {
    const trigger = skill.triggers?.[0] ? `${skill.triggers[0]} ` : `/${skill.id} `;
    const ws = wsRef.current;
    if (ws && ws.readyState === WebSocket.OPEN) {
      if (keyboardRef.current?.isFree) typeWhenGranted(trigger);
      else ws.send(JSON.stringify({ type: 'input', data: trigger }));
      setAskOpen(false);
      termRef.current?.focus();
    }
  };

  const handleCopySkill = (skill: AgentTerminalSkill) => {
    const text = skill.triggers?.[0] || `/${skill.id}`;
    try {
      const pending = navigator.clipboard.writeText(text);
      pending.catch(() => setAskFeedback(t('terminal.copyFailed')));
    } catch {
      setAskFeedback(t('terminal.copyFailed'));
    }
    setCopiedSkillId(skill.id);
    setTimeout(() => setCopiedSkillId(null), 1500);
  };

  const skillCategories = useMemo(() => {
    const cats = new Set<string>();
    availableSkills.forEach((s) => {
      if (s.category) cats.add(s.category);
    });
    return ['all', ...Array.from(cats)];
  }, [availableSkills]);

  const handleSendPrompt = async () => {
    if (!askPrompt.trim() || asking) return;
    setAsking(true);
    setAskFeedback('');
    try {
      await nexus.askAgent(
        agentId,
        askPrompt.trim(),
        true,
        selectedSkills.length > 0 ? selectedSkills : undefined,
      );
      setAskPrompt('');
      setSelectedSkills([]);
      setAskOpen(false);
      setAskFeedback(t('terminal.promptSent'));
    } catch (err) {
      setAskFeedback(err instanceof Error ? err.message : String(err));
    } finally {
      setAsking(false);
    }
  };

  const requestModeChange = (nextMode: 'Safe' | 'YOLO') => {
    if (
      !onRestartWithMode ||
      nextMode === selectedMode ||
      modeAction === 'Applying' ||
      modeAction === 'Restarting'
    )
      return;
    setPendingMode(nextMode);
  };

  const handleModeChange = async () => {
    if (
      !onRestartWithMode ||
      !pendingMode ||
      modeAction === 'Applying' ||
      modeAction === 'Restarting'
    )
      return;
    const nextMode = pendingMode;
    setPendingMode(null);
    setModeAction('Applying');
    setMessage(t('terminal.savingConfig'));
    try {
      const nextRuntime = await onRestartWithMode(nextMode);
      setModeAction('Restarting');
      setMessage(t('terminal.restartingRuntime'));
      rebindTerminal(nextRuntime?.runtime_id);
      setSelectedMode(nextMode);
    } catch (error) {
      setModeAction('Error');
      setMessage(error instanceof Error ? error.message : String(error));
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

  const toggleOutputFollow = () => {
    const next = !followsOutputRef.current;
    followsOutputRef.current = next;
    setFollowsOutput(next);
    if (next) {
      termRef.current?.scrollToBottom();
      setIsScrolledUp(false);
    }
  };

  const confirmClose = async (stopRuntime: boolean) => {
    if (!onClose || closing) return;
    setClosing(true);
    try {
      await onClose(stopRuntime);
    } finally {
      setClosing(false);
      setCloseConfirmOpen(false);
    }
  };

  const displayName = agentName || agentId;
  const showRecoverOverlay = shouldShowTerminalRecoverOverlay({
    connection,
    recovering,
    connectingForMs,
  });
  const showConnectingStatus =
    connection === 'CONNECTING' && !showRecoverOverlay && connectingForMs >= 800;
  const waitingSlowly = slowRetry && connection === 'CONNECTING' && !showRecoverOverlay;
  const windowChrome = chrome === 'window';

  const takeControl = () => {
    const host = containerRef.current as AgentTerminalHostElement | null;
    if (typeof host?.__takeControl === 'function') {
      host.__takeControl();
      return;
    }
    const ws = wsRef.current;
    if (ws?.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'lease_acquire' }));
    }
  };

  const cancelMissionAdmission = () => {
    const ws = wsRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({ type: 'mission_cancel' }));
    setMessage(tRef.current('terminal.promotion.cancelRequested'));
  };

  const modeButtons = (
    <div className="nx-agent-terminal__modes" role="group" aria-label={t('terminal.modeAriaLabel')}>
      {(['Safe', 'YOLO'] as const).map((m) => (
        <button
          key={m}
          type="button"
          className="nx-agent-terminal__mode"
          data-active={selectedMode === m ? 'true' : 'false'}
          onClick={() => requestModeChange(m)}
          disabled={
            !onRestartWithMode ||
            loadingMode ||
            connection === 'CONNECTING' ||
            recovering ||
            modeAction === 'Applying' ||
            modeAction === 'Restarting'
          }
          title={t('terminal.switchMode', { mode: m })}
        >
          {m}
        </button>
      ))}
    </div>
  );

  const transportMessage =
    message && !showRecoverOverlay && !waitingSlowly ? (
      <span className="nx-terminal-message" title={message}>
        {connection === 'CONNECTING' ? (
          <RefreshCw size={12} className="nx-spin-slow" />
        ) : modeAction === 'Error' ? (
          <ShieldAlert size={12} />
        ) : (
          <Unplug size={12} />
        )}
        {message}
      </span>
    ) : showConnectingStatus && !message ? (
      <span className="nx-terminal-message" role="status">
        <RefreshCw size={12} className="nx-spin-slow" />
        {t('terminal.connectingTransport')}
      </span>
    ) : null;

  const terminalActions = (
    <div className="nx-agent-terminal__controls">
      <button
        type="button"
        className={styles.followBtn}
        data-tour="agent-terminal-follow"
        aria-label={t(followsOutput ? 'terminal.pauseFollowing' : 'terminal.resumeFollowing')}
        aria-pressed={followsOutput}
        title={t(followsOutput ? 'terminal.pauseFollowing' : 'terminal.resumeFollowing')}
        onClick={toggleOutputFollow}
      >
        {followsOutput ? <Pause size={12} /> : <Play size={12} />}
      </button>
      {role === 'CONTROL' ? null : (
        <>
          <span className="nx-agent-terminal__lease" data-role="VIEW_ONLY">
            {keyboardFree ? t('terminal.keyboardFree') : t('agents.viewOnlyLabel')}
          </span>
          {missionAdmissionInProgress ? (
            <button
              type="button"
              className="nx-agent-terminal__ask-btn"
              data-tour="terminal-mission-cancel"
              disabled={connection !== 'CONNECTED'}
              onClick={cancelMissionAdmission}
            >
              {t('terminal.promotion.cancelAdmission')}
            </button>
          ) : (
            <Tooltip content={t('terminal.takeControlTooltip')}>
              <button
                type="button"
                className="nx-agent-terminal__ask-btn"
                disabled={connection !== 'CONNECTED'}
                onClick={takeControl}
              >
                {t('terminal.takeControl')}
              </button>
            </Tooltip>
          )}
        </>
      )}
      {ptyTitle && !windowChrome && (
        <span className="nx-agent-terminal__pty-title" title={ptyTitle}>
          {ptyTitle}
        </span>
      )}
      {/* In a small window the slot stays when there is nothing to say: losing a toolbar row
          would resize the terminal. */}
      {windowChrome ? (
        <span className={styles.messageSlot}>{transportMessage}</span>
      ) : (
        transportMessage
      )}
      <VoiceCaptureButton
        sessionKey={agentId + ':' + boundRuntimeId}
        context="terminal"
        disabled={!(role === 'CONTROL' || keyboardFree) || connection !== 'CONNECTED'}
        onTranscript={handleVoiceTranscript}
      />
      <Tooltip content={t('terminal.prepareInstruction', 'Preparar instrução para o Agente')}>
        <button
          type="button"
          className="nx-agent-terminal__ask-btn"
          aria-label={t('terminal.prepareInstruction', 'Preparar instrução para o Agente')}
          onClick={() => {
            setPreparationOpen(true);
            if (availableSkills.length === 0) {
              void loadSkills();
            }
          }}
        >
          <Sparkles size={13} />
          <span>
            {windowChrome
              ? t('terminal.prepareInstructionShort', 'Instrução')
              : t('terminal.prepareInstruction', 'Preparar instrução para o Agente')}
          </span>
          {availableSkills.length > 0 && (
            <span className={styles.skillsCountBadge}>{availableSkills.length}</span>
          )}
        </button>
      </Tooltip>
      {/* The skills catalog drawer (AgentTerminalSkillsDrawer) used to be
          unreachable: its open state was never set. This button opens it, and
          the prepare-instruction flow above stays on its own control. */}
      <Tooltip content={t('terminal.skillsTooltip')}>
        <button
          type="button"
          className="nx-agent-terminal__ask-btn"
          aria-label={t('terminal.skillsCatalog', 'Catálogo de skills')}
          onClick={() => {
            setAskOpen(true);
            if (availableSkills.length === 0) {
              void loadSkills();
            }
          }}
        >
          <BookOpen size={13} />
          <span>{t('terminal.skillsCatalogShort', 'Skills')}</span>
        </button>
      </Tooltip>
      {onClose && !windowChrome && (
        <Tooltip content={t('terminal.closeTerminalTooltip')}>
          <button type="button" onClick={() => setCloseConfirmOpen(true)}>
            {t('terminal.closeTerminal')}
          </button>
        </Tooltip>
      )}
      <div className={styles.zoomGroup}>
        <button
          type="button"
          className={styles.zoomBtn}
          onClick={() => setSearchOpen(true)}
          title={t('terminal.search')}
          aria-label={t('terminal.search')}
        >
          <Search size={11} />
        </button>
      </div>
      {/* Terminal Font Size Zoom Controls */}
      <div className={styles.zoomGroup} role="group" aria-label={t('terminal.fontSizeGroup')}>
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

      {projectId && (
        <FeatureTour projectId={projectId} surface="agent-terminal" compact={windowChrome} />
      )}
    </div>
  );

  return (
    <section
      className={`nx-agent-terminal ${styles.terminalRoot}`}
      data-feature-tour-scope={`agent-terminal-${agentId}-${boundRuntimeId}`}
      data-chrome={chrome}
      aria-label={t('terminal.terminalForAgent', { agentId })}
      onPointerDown={(e) => {
        const target = e.target as HTMLElement | null;
        if (
          !target?.closest('button, input, select, textarea, [role="button"], [role="menuitem"]')
        ) {
          termRef.current?.focus();
        }
      }}
    >
      {!windowChrome && (
        <header className="nx-agent-terminal__header">
          <div className="nx-agent-terminal__identity">
            <span className={styles.agentBadge}>AGENT</span>
            <strong className={styles.agentTitle} title={agentId}>
              {displayName}
            </strong>
            {provider && (
              <span className={styles.providerBadge}>
                nexus {provider}
                {profile && profile !== 'default' ? `:${profile}` : ''}
              </span>
            )}
            <ExecutionRoleSelector
              runtimeId={boundRuntimeId}
              provider={provider}
              disabled={!boundRuntimeId || connection === 'CONNECTING'}
            />
            <span data-state={connection}>{connection.toLowerCase()}</span>
          </div>
          <div className="nx-agent-terminal__status">
            {modeButtons}
            {terminalActions}
          </div>
        </header>
      )}
      {windowChrome && (
        <div
          className={`nx-agent-terminal__toolbar nx-agent-terminal__toolbar--actions ${styles.compactToolbar}`}
          role="group"
          aria-label={t('terminal.actionsGroup')}
        >
          <div className={styles.toolbarLeft}>
            <ExecutionRoleSelector
              runtimeId={boundRuntimeId}
              provider={provider}
              compact
              disabled={!boundRuntimeId || connection === 'CONNECTING'}
            />
            {modeButtons}
          </div>
          {terminalActions}
        </div>
      )}
      {askOpen && (
        <AgentTerminalSkillsDrawer
          open={askOpen}
          onClose={() => setAskOpen(false)}
          skills={availableSkills}
          skillsSearch={skillsSearch}
          onSearch={setSkillsSearch}
          selectedCategory={selectedSkillCategory}
          onCategory={setSelectedSkillCategory}
          categories={skillCategories}
          selectedSkills={selectedSkills}
          onToggleSkill={handleToggleSkill}
          onInsertSkill={handleInsertSkillToTerminal}
          onCopySkill={handleCopySkill}
          copiedSkillId={copiedSkillId}
          askPrompt={askPrompt}
          onAskPrompt={setAskPrompt}
          onSend={() => void handleSendPrompt()}
          asking={asking}
          askFeedback={askFeedback}
        />
      )}
      <TaskPreparationDialog
        open={preparationOpen}
        agentId={agentId}
        agentName={agentName || displayName}
        projectId={projectId}
        initialPrompt={initialPrompt}
        startIfNeeded={false}
        onClose={() => setPreparationOpen(false)}
        onSubmit={async (prompt, skills, _startIfNeeded, contextFingerprintId) => {
          await nexus.askAgent(
            agentId,
            prompt,
            false,
            skills,
            projectId && contextFingerprintId ? { projectId, contextFingerprintId } : undefined,
          );
        }}
      />
      {closeConfirmOpen && onClose && (
        <TerminalActionDialog
          close
          busy={closing}
          onCancel={() => setCloseConfirmOpen(false)}
          onCloseTab={() => void confirmClose(false)}
          onStopRuntime={() => void confirmClose(true)}
        />
      )}
      <TerminalActionDialog
        mode={pendingMode || undefined}
        busy={modeAction === 'Applying' || modeAction === 'Restarting'}
        onCancel={() => setPendingMode(null)}
        onConfirmMode={() => void handleModeChange()}
      />
      <TerminalActionDialog
        promotion={promotionPrompt || undefined}
        onCancel={() => setPromotionPrompt('')}
        onPromotionAnswer={(answer) => {
          const socket = wsRef.current;
          if (socket?.readyState === WebSocket.OPEN) {
            socket.send(JSON.stringify({ type: 'promotion_answer', data: answer }));
          }
          setPromotionPrompt('');
        }}
      />
      <div className={styles.terminalViewport}>
        {waitingSlowly && (
          <div className={styles.retryBar} role="status">
            <span>{message}</span>
            <Button
              onClick={() =>
                (containerRef.current as AgentTerminalHostElement | null)?.__triggerReconnect?.()
              }
            >
              {t('terminal.retryNow')}
            </Button>
            <Button onClick={() => void handleManualStartOrRecover()}>
              {t('terminal.startOrRecoverAgent')}
            </Button>
          </div>
        )}
        {searchOpen && (
          <TerminalSearchBar
            addon={searchAddonRef}
            onClose={() => {
              setSearchOpen(false);
              termRef.current?.focus();
            }}
          />
        )}
        <div
          ref={containerRef}
          className="nx-agent-terminal__xterm"
          onPointerDown={() => termRef.current?.focus()}
        />
        {(promotionNotice || blockedPromotionPrompt) && (
          <section
            className={`${styles.resourcePickerWrapper} ${styles.terminalRecoveryPrompt}`}
            aria-label={t('terminal.promotion.recoveryTitle')}
          >
            <strong role="status" aria-live="polite" aria-atomic="true">
              {promotionNotice || t('terminal.promotion.recoveryTitle')}
            </strong>
            {blockedPromotionPrompt && (
              <>
                <Textarea
                  aria-label={t('terminal.promotion.recoveryPrompt')}
                  readOnly
                  rows={3}
                  value={blockedPromotionPrompt}
                  onChange={() => undefined}
                />
                <Button
                  size="sm"
                  disabled={
                    promotionPromptRestored ||
                    missionAdmissionInProgress ||
                    role !== 'CONTROL' ||
                    !termRef.current ||
                    wsRef.current?.readyState !== WebSocket.OPEN
                  }
                  onClick={() => {
                    const term = termRef.current;
                    const socket = wsRef.current;
                    if (
                      !term ||
                      role !== 'CONTROL' ||
                      socket?.readyState !== WebSocket.OPEN ||
                      promotionPromptRestored ||
                      missionAdmissionInProgress
                    )
                      return;
                    recoveryPasteRef.current = blockedPromotionPrompt;
                    term.paste(blockedPromotionPrompt);
                    promotionPromptRestoredRef.current = true;
                    setPromotionPromptRestored(true);
                    setMessage(t('terminal.promotion.recoveryInserted'));
                    window.requestAnimationFrame(() => term.focus());
                  }}
                >
                  {promotionPromptRestored
                    ? t('terminal.promotion.recoveryInserted')
                    : t('terminal.promotion.restore')}
                </Button>
              </>
            )}
            <IconButton
              label={t('terminal.promotion.dismissRecovery')}
              onClick={() => {
                const promptId = (initialPromptIdRef.current || '').trim();
                if (promptId && recoverablePromptIdRef.current === promptId) {
                  writeInitialPromptReceipt(agentId, promptId, 'discarded');
                  onInitialPromptStoredRef.current?.();
                }
                setPromotionNotice('');
                setBlockedPromotionPrompt('');
                setPromotionPromptRestored(false);
                promotionPromptRestoredRef.current = false;
                recoveryPasteRef.current = '';
                admissionPromptRef.current = '';
                admissionPromptIdRef.current = '';
                recoverablePromptIdRef.current = '';
                recoveryNoticeKeyRef.current = '';
                clearTerminalMissionRecovery(recoveryScope);
                window.requestAnimationFrame(() => termRef.current?.focus());
              }}
            >
              <X size={16} aria-hidden="true" />
            </IconButton>
          </section>
        )}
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
      </div>

      {showRecoverOverlay && (
        <div className={styles.recoverOverlay} data-window-chrome={windowChrome ? 'true' : 'false'}>
          <div className={styles.recoverHeader}>
            {recovering ? <RefreshCw size={18} className="nx-spin-slow" /> : <Unplug size={18} />}
            <strong className={styles.recoverTitle}>
              {recovering
                ? t('terminal.recoverTitleReconnecting')
                : t('terminal.recoverTitleStopped')}
            </strong>
          </div>
          <p className={styles.recoverText}>
            {recovering
              ? t('terminal.recoverNoticeReconnecting')
              : t('terminal.recoverNoticeStopped')}
          </p>
          {message && connection === 'ERROR' && <p className={styles.errorMessage}>{message}</p>}
          {diagnosticCode && connection === 'ERROR' && (
            <details className={styles.errorMessage}>
              <summary>
                {t('terminal.diagnosticDetails', { defaultValue: 'Detalhes técnicos' })}
              </summary>
              <code>{diagnosticCode}</code>
              <p>
                {t('terminal.runtimeId', { defaultValue: 'Runtime' })}: {boundRuntimeId || '—'}
              </p>
            </details>
          )}
          {needsResourceSelection && (
            <div className={styles.resourcePickerWrapper}>
              <ResourcePicker
                agentId={agentId}
                preferProvider={provider}
                onSelected={() => void handleResourceSelected()}
              />
            </div>
          )}
          <div className={styles.recoverActions}>
            <button
              type="button"
              className={`nx-button ${styles.actionButtonContent}`}
              data-tone="brand"
              disabled={recovering}
              onClick={() => void handleManualStartOrRecover()}
            >
              {recovering ? <RefreshCw size={13} className="nx-spin-slow" /> : <Play size={13} />}
              <span>{recovering ? t('terminal.starting') : t('terminal.startOrRecoverAgent')}</span>
            </button>
            <button
              type="button"
              className={`nx-button ${styles.actionButtonContent}`}
              title={t('terminal.reconnectWsTooltip')}
              disabled={recovering || connection === 'CONNECTING'}
              onClick={() => {
                setDiagnosticCode('');
                setMessage(t('terminal.reconnectingTransport'));
                setConnection('CONNECTING');
                if (
                  containerRef.current &&
                  (containerRef.current as AgentTerminalHostElement).__triggerReconnect
                ) {
                  (containerRef.current as AgentTerminalHostElement).__triggerReconnect?.();
                } else {
                  setConnectNonce((n) => n + 1);
                }
              }}
            >
              <RefreshCw size={13} />
              <span>{t('terminal.reconnectWs')}</span>
            </button>
            {onDelete && (
              <button
                type="button"
                className={`nx-button ${styles.actionButtonContent}`}
                data-tone="danger"
                disabled={recovering || deleting}
                onClick={() => void handleDeleteAgent()}
              >
                <Trash2 size={13} />
                <span>{deleting ? t('terminal.removing') : t('terminal.removeAgent')}</span>
              </button>
            )}
          </div>
        </div>
      )}
      <ConfirmDialog
        open={deleteConfirmOpen}
        title={t('agents.confirmRemoveTitle')}
        description={t('agents.confirmRemove', { name: displayName })}
        onConfirm={() => void executeDeleteAgent()}
        onCancel={() => setDeleteConfirmOpen(false)}
      />
    </section>
  );
};
