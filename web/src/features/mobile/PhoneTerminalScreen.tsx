import React, { Suspense, lazy, useEffect, useLayoutEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  ChevronDown,
  ChevronUp,
  Copy,
  Eye,
  Hand,
  Keyboard,
  ZoomIn,
  ZoomOut,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton } from '../../design-system';
import { nexus } from '../../nexus/api';
import { FeatureTour } from '../work/FeatureTour';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';
import { StopAgentButton } from './StopAgentButton';
import { PhoneTerminalSwitcher, type PhoneTerminalSession } from './PhoneTerminalSwitcher';
import { connectPhoneInput } from './phoneTerminalInput';
import { TerminalComposer } from './TerminalComposer';
import { TerminalKeyRow } from './TerminalKeyRow';
import { rememberCommand } from './terminalCommandMemory';
import { useTerminalDraft, withoutDelivered } from './terminalDraft';
import {
  altSequence,
  appendReview,
  controlSequence,
  isMissionNavigationOrInterrupt,
  keySequence,
  pasteSequence,
  type TerminalKey,
} from './terminalKeys';
import { resolveHarnessProfile, type HarnessId, type HarnessShortcut } from './terminalProfiles';
import { usePhoneTerminal } from './usePhoneTerminal';
import { usePhoneTerminalMission } from './usePhoneTerminalMission';
import terminalPalette from '../../workspace/terminals/terminalPalette.module.scss';
import { ReopenViaConnect } from '../../shared/ReopenViaConnect';
import styles from './PhoneTerminal.module.scss';

const TerminalCommandSheet = lazy(() => import('./TerminalCommandSheet'));
const TerminalReadCopySheet = lazy(() => import('./TerminalReadCopySheet'));

/** Agents read a line break glued to a paste as part of the text. */
const ENTER_AFTER_PASTE_MS = 120;
/** Prevents the Type button from staying locked if the server never answers lease_acquire. */
const ACQUIRE_TIMEOUT_MS = 5_000;
/** Separates consecutive Esc bytes so CLIs reliably detect double-Escape rewind. */
const DOUBLE_ESC_GAP_MS = 60;

/**
 * One terminal at a time, opened as a spectator. Writing is a separate step
 * because it takes the terminal, and its size, from the computer.
 */
export const PhoneTerminalScreen: React.FC<{
  runtimeId: string;
  /** Drafts follow the agent, not one of its runs. */
  draftKey: string;
  provider?: string;
  initialPrompt?: string;
  /** The prompt is now a stored draft and must not be offered again. */
  onInitialPromptStored?: () => void;
  projectId: string;
  sessions: PhoneTerminalSession[];
  onBack: () => void;
  onSelect: (session: PhoneTerminalSession) => void;
  onRuntimeChanged: (runtimeId: string) => void;
  /** Leads to the screen that can start the agent again. */
  onRestart?: () => void | Promise<void>;
  agentId?: string;
  onStopped: () => void;
}> = ({
  runtimeId,
  draftKey,
  provider,
  initialPrompt,
  onInitialPromptStored,
  projectId,
  sessions,
  onBack,
  onSelect,
  onRuntimeChanged,
  onRestart,
  agentId,
  onStopped,
}) => {
  const { t } = useTranslation();
  const [harnessOverride, setHarnessOverride] = useState<HarnessId | null>(null);
  useEffect(() => {
    setHarnessOverride(null);
  }, [runtimeId]);
  const effectiveProvider = harnessOverride ?? provider;
  const profile = resolveHarnessProfile(effectiveProvider);
  const [ctrl, setCtrl] = useState(false);
  const [alt, setAlt] = useState(false);
  const [draft, setDraft] = useTerminalDraft(draftKey, initialPrompt, onInitialPromptStored);
  const [editing, setEditing] = useState(Boolean(initialPrompt));
  const [feedback, setFeedback] = useState('');
  const [missingEnter, setMissingEnter] = useState('');
  const [enterPending, setEnterPending] = useState(false);
  const [sending, setSending] = useState(false);
  const [acquiring, setAcquiring] = useState(false);
  const [attaching, setAttaching] = useState(false);
  const [commandsOpen, setCommandsOpen] = useState(false);
  const [readerOpen, setReaderOpen] = useState(false);
  const enterPendingRef = useRef(false);
  const ctrlLatch = useRef(false);
  const altLatch = useRef(false);
  const escTimer = useRef(0);

  const { missionCheckRequired, promotionFeedback, handlePromotion, clearMissionCheck } =
    usePhoneTerminalMission({
      draftKey,
      t,
      setDraft,
      setEditing,
      setFeedback,
    });

  const terminal = usePhoneTerminal(runtimeId, onRuntimeChanged, handlePromotion);
  const { status, send } = terminal;
  const typing = status === 'typing';

  const toggleCtrl = (value: boolean) => {
    ctrlLatch.current = value;
    setCtrl(value);
    if (value) {
      altLatch.current = false;
      setAlt(false);
    }
  };
  const toggleAlt = (value: boolean) => {
    altLatch.current = value;
    setAlt(value);
    if (value) {
      ctrlLatch.current = false;
      setCtrl(false);
    }
  };

  const answerPromotion = (answer: 'y' | 'n') => {
    if (!terminal.answerPromotion(answer)) {
      setFeedback(t('mobile.controlUnavailable'));
      return;
    }
    terminal.dismissPromotion();
    setFeedback('');
  };

  useEffect(() => {
    if (
      terminal.errorCode === 'HOST_LEASE_WRITE_FAILED' ||
      terminal.errorCode === 'HOST_LEASE_TRANSFER_FAILED'
    ) {
      setFeedback(t('mobile.controlUnavailable'));
    } else if (terminal.errorCode === 'MISSION_ADMISSION_NOT_OWNER') {
      setFeedback(t('terminal.promotion.cancelNotOwner'));
    } else if (terminal.errorCode === 'MISSION_ADMISSION_NOT_ACTIVE') {
      setFeedback(t('terminal.promotion.cancelNotActive'));
    } else if (terminal.errorCode === 'MISSION_ADMISSION_IN_PROGRESS') {
      setFeedback(t('mobile.missionInputPaused'));
    } else if (terminal.errorCode === 'MISSION_ADMISSION_RELEASED') {
      setFeedback((current) => (current === t('mobile.missionInputPaused') ? '' : current));
    } else if (!terminal.errorCode) {
      setFeedback((current) => (current === t('mobile.missionInputPaused') ? '' : current));
    }
  }, [t, terminal.errorCode]);

  useEffect(() => {
    if (!acquiring) return;
    const timer = window.setTimeout(() => {
      setAcquiring(false);
      setFeedback(t('mobile.controlUnavailable'));
    }, ACQUIRE_TIMEOUT_MS);
    return () => window.clearTimeout(timer);
  }, [acquiring, t]);

  useEffect(() => {
    if (status !== 'watching' || terminal.errorCode) {
      setAcquiring(false);
    }
    if (status === 'typing') {
      setFeedback((current) =>
        current === t('mobile.controlUnavailable') ||
        current === t('mobile.missionInputPaused') ||
        current === t('terminal.promotion.cancelNotOwner') ||
        current === t('terminal.promotion.cancelNotActive')
          ? ''
          : current,
      );
    }
  }, [status, t, terminal.errorCode]);

  const clearPendingEsc = () => {
    if (escTimer.current) {
      window.clearTimeout(escTimer.current);
      escTimer.current = 0;
    }
  };

  const keyboard = useRef<ReturnType<typeof connectPhoneInput> | null>(null);

  const sendKey = (data: string) => {
    clearPendingEsc();
    let input = data;
    // A latched Ctrl or Alt turns a letter into a command, not into text.
    if (ctrlLatch.current || altLatch.current) keyboard.current?.forget();
    if (ctrlLatch.current) {
      toggleCtrl(false);
      if (data.length === 1) input = controlSequence(data);
    } else if (altLatch.current) {
      toggleAlt(false);
      if (data.length === 1) input = altSequence(data);
    }
    if (missionCheckRequired && !isMissionNavigationOrInterrupt(input)) {
      setFeedback(t('mobile.missionPending'));
      return false;
    }
    // Once the person types or presses a key, the offered Enter no longer
    // belongs to the text that was pasted.
    setMissingEnter('');
    return send(input);
  };

  const triggerKey = (id: TerminalKey) => {
    keyboard.current?.forget();
    clearPendingEsc();
    toggleCtrl(false);
    toggleAlt(false);
    if (id === 'doubleEsc') {
      if (!sendKey('\x1b')) return;
      escTimer.current = window.setTimeout(() => {
        escTimer.current = 0;
        send('\x1b');
      }, DOUBLE_ESC_GAP_MS);
      return;
    }
    sendKey(keySequence(id, terminal.modes()));
  };

  const triggerShortcut = (shortcut: HarnessShortcut) => {
    if (shortcut.key) {
      triggerKey(shortcut.key);
      return;
    }
    if (shortcut.sequence) sendText(shortcut.sequence);
  };

  // A button writes past the on-screen keyboard, which must not erase it later.
  const sendText = (text: string) => {
    keyboard.current?.forget();
    return sendKey(text);
  };

  const review = (text: string) => {
    toggleCtrl(false);
    toggleAlt(false);
    setDraft((current) => appendReview(current, text));
    setEditing(true);
  };

  const handlers = useRef({ sendKey, review });
  useLayoutEffect(() => {
    handlers.current = { sendKey, review };
  });

  const directLabel = t('mobile.directInput');
  const { bundleRef } = terminal;
  useLayoutEffect(() => {
    const term = bundleRef.current?.term;
    if (!typing || editing || !term) return;
    const connected = connectPhoneInput(
      term,
      directLabel,
      (data) => handlers.current.sendKey(data),
      (text) => handlers.current.review(text),
    );
    if (!connected) return;
    keyboard.current = connected;
    return () => {
      keyboard.current = null;
      connected.dispose();
    };
  }, [bundleRef, directLabel, editing, typing]);

  const enterTimer = useRef(0);
  const [restarting, setRestarting] = useState(false);
  const enterRetryRef = useRef(false);
  useEffect(() => {
    toggleCtrl(false);
    toggleAlt(false);
  }, [t, typing]);

  useEffect(() => {
    return () => {
      if (escTimer.current) {
        window.clearTimeout(escTimer.current);
        escTimer.current = 0;
      }
      if (!enterTimer.current) return;
      window.clearTimeout(enterTimer.current);
      enterTimer.current = 0;
      if (enterPendingRef.current) enterPendingRef.current = false;
    };
  }, [typing]);

  useEffect(() => {
    if (typing || !enterPending) return;
    setEnterPending(false);
    setSending(false);
    setFeedback(t('mobile.pasteNotSubmitted'));
  }, [enterPending, t, typing]);

  const current = sessions.find((session) => session.runtimeId === runtimeId);
  const next = sessions.find((session) => session.needsYou && session.runtimeId !== runtimeId);
  const finished = status === 'ended' || status === 'revoked' || status === 'unavailable';

  // The text is already there: sending it again would repeat it. A second
  // Enter would answer whatever the agent asks next, so one goes out at a time.
  const sendOnlyEnter = async () => {
    if (missionCheckRequired) {
      setFeedback(t('mobile.missionPending'));
      return;
    }
    if (enterRetryRef.current) return;
    enterRetryRef.current = true;
    setSending(true);
    const outcome = await terminal.deliver('\r').catch(() => 'unsent' as const);
    enterRetryRef.current = false;
    setSending(false);
    if (outcome !== 'delivered') {
      setFeedback(t(outcome === 'unconfirmed' ? 'mobile.unconfirmed' : 'mobile.inputNotSent'));
      return;
    }
    if (missingEnter) setDraft((current) => withoutDelivered(current, missingEnter));
    setMissingEnter('');
    setFeedback('');
  };

  const sendDraft = async (submit: boolean, overrideText?: string) => {
    if (missionCheckRequired) {
      setFeedback(t('mobile.missionPending'));
      return;
    }
    const text = overrideText ?? draft;
    const clearDraftText = overrideText === undefined;
    const sequence = pasteSequence(text, terminal.modes());
    if (!sequence && /[\r\n]/.test(text)) {
      setFeedback(t('mobile.multilineWarning'));
      return;
    }
    if (sending) return;
    terminal.takePromotion();
    setMissingEnter('');
    setSending(true);
    let enterScheduled = false;
    try {
      const outcome = await terminal.deliver(sequence);
      // The draft stays until the computer confirms; repeating it is the person's call.
      if (outcome !== 'delivered') {
        setFeedback(
          promotionFeedback(terminal.takePromotion()) ||
            (outcome === 'unconfirmed' ? t('mobile.unconfirmed') : t('mobile.inputNotSent')),
        );
        return;
      }
      setFeedback(promotionFeedback(terminal.takePromotion()));
      if (!submit && clearDraftText) setDraft((currentText) => withoutDelivered(currentText, text));
      toggleCtrl(false);
      toggleAlt(false);
      if (submit) {
        rememberCommand(text);
        enterScheduled = true;
        enterPendingRef.current = true;
        setEnterPending(true);
        window.clearTimeout(enterTimer.current);
        enterTimer.current = window.setTimeout(() => {
          enterTimer.current = 0;
          void terminal
            .deliver('\r')
            .then((enterOutcome) => {
              if (enterOutcome === 'delivered') {
                if (clearDraftText) setDraft((currentText) => withoutDelivered(currentText, text));
                setFeedback(promotionFeedback(terminal.takePromotion()));
                return;
              }
              // A refusal with a reason is not a lost Enter: offering it again
              // would press past what the computer just decided.
              const reason = promotionFeedback(terminal.takePromotion());
              if (!reason) setMissingEnter(text);
              setFeedback(reason || t('mobile.pasteNotSubmitted'));
            })
            .catch(() => {
              setMissingEnter(text);
              setFeedback(t('mobile.pasteNotSubmitted'));
            })
            .finally(() => {
              enterPendingRef.current = false;
              setEnterPending(false);
              setSending(false);
            });
        }, ENTER_AFTER_PASTE_MS);
      }
    } catch {
      setFeedback(t('mobile.inputNotSent'));
    } finally {
      if (!enterScheduled) setSending(false);
    }
  };

  const handleAttach = async (file: File) => {
    setAttaching(true);
    try {
      const uploaded = await nexus.uploadRuntimeAttachment(runtimeId, file);
      const token = `${profile.attachPrefix}${uploaded.path}`;
      setDraft((currentText) => appendReview(currentText, `${token} `));
      setEditing(true);
      setFeedback(t('mobile.composer.attached', { name: uploaded.name }));
    } catch {
      setFeedback(t('mobile.composer.attachFailed'));
    } finally {
      setAttaching(false);
    }
  };

  const busy = sending || enterPending;

  return (
    <section
      className={`${styles.screen} ${terminalPalette.palette}`}
      data-status={status}
      data-runtime-id={runtimeId}
      data-feature-tour-scope
      data-tour="mobile-terminal"
      aria-label={current?.title ?? t('mobile.terminal')}
    >
      <header className={styles.header}>
        <IconButton label={t('mobile.backToAgents')} onClick={onBack} disabled={busy}>
          <ArrowLeft size={20} strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        <PhoneTerminalSwitcher
          current={current}
          sessions={sessions}
          harnessName={profile.name}
          status={status}
          onSelect={onSelect}
          disabled={busy}
        />
        <IconButton label={t('mobile.copyTerminal')} onClick={() => setReaderOpen(true)}>
          <Copy size={19} strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        {typing ? (
          <Button onClick={terminal.release} disabled={busy}>
            {t('mobile.done')}
          </Button>
        ) : (
          <>
            <FeatureTour projectId={projectId} surface="mobile-terminal" headless />
            {finished ? null : (
              <StopAgentButton
                runtimeId={runtimeId}
                agentId={agentId}
                name={current?.title ?? t('mobile.terminal')}
                projectName={current?.projectName}
                onStopped={onStopped}
              />
            )}
            {terminal.canZoom ? (
              <IconButton
                label={terminal.whole ? t('mobile.zoomIn') : t('mobile.zoomOut')}
                onClick={() => terminal.toggleWhole(!terminal.whole)}
              >
                {terminal.whole ? (
                  <ZoomIn size={19} strokeWidth={1.75} aria-hidden="true" />
                ) : (
                  <ZoomOut size={19} strokeWidth={1.75} aria-hidden="true" />
                )}
              </IconButton>
            ) : null}
          </>
        )}
      </header>
      {next && !typing ? (
        <button type="button" className={styles.next} onClick={() => onSelect(next)}>
          <Hand size={16} aria-hidden="true" />
          <span>{t('mobile.nextNeedsYou', { agent: next.title })}</span>
        </button>
      ) : null}
      {/* A zoomed screen scrolls here; focusable only while watching, so that
          a touch while typing never closes the keyboard. */}
      <div
        className={styles.frame}
        ref={terminal.frameRef}
        role="group"
        aria-label={t('mobile.terminalArea')}
        tabIndex={typing ? undefined : 0}
      >
        <div className={styles.stage} ref={terminal.stageRef}>
          <div className={styles.host} ref={terminal.hostRef} />
        </div>
      </div>
      <footer className={typing ? styles.typing : styles.watching}>
        {terminal.scrolledUp ? (
          <Button onClick={terminal.scrollToEnd} data-testid="jump-bottom">
            {t('mobile.jumpToBottom')}
          </Button>
        ) : null}
        <p className={styles.feedback} role="status" aria-live="polite" aria-atomic="true">
          {feedback}
        </p>
        {status === 'reconnecting' ? <ReopenViaConnect /> : null}
        {missingEnter && typing ? (
          <div className={styles.enterRetry}>
            <Button onClick={() => void sendOnlyEnter()} disabled={sending}>
              {t('mobile.sendEnterOnly')}
            </Button>
          </div>
        ) : null}
        {terminal.promotion?.role === 'STARTING' ? (
          <Button
            data-tour="terminal-mission-cancel"
            disabled={status !== 'watching' && status !== 'typing'}
            onClick={() => {
              if (!terminal.cancelMissionAdmission()) setFeedback(t('mobile.controlUnavailable'));
            }}
          >
            {t('terminal.promotion.cancelAdmission')}
          </Button>
        ) : null}
        {missionCheckRequired && !busy ? (
          <Button onClick={clearMissionCheck}>{t('mobile.missionChecked')}</Button>
        ) : null}
        {typing && terminal.promotion?.role === 'ASK' ? (
          <div
            className={styles.draftPreview}
            role="group"
            aria-label={t('terminal.promotion.title')}
          >
            <strong>{t('terminal.promotion.question')}</strong>
            <p>{terminal.promotion.data}</p>
            <div className={styles.tools}>
              <Button tone="brand" onClick={() => answerPromotion('y')}>
                {t('terminal.promotion.promote')}
              </Button>
              <Button onClick={() => answerPromotion('n')}>{t('terminal.promotion.keep')}</Button>
            </div>
          </div>
        ) : null}
        {!typing && draft.trim() && (
          <div className={styles.draftPreview} aria-label={t('mobile.draft')}>
            <strong>{t('mobile.draftReady')}</strong>
            <p>{draft}</p>
            <Button onClick={() => setDraft('')}>{t('mobile.clearDraft')}</Button>
          </div>
        )}
        <TerminalKeyRow
          editing={editing}
          ctrl={ctrl}
          alt={alt}
          provider={effectiveProvider}
          minimal={!typing}
          onCtrl={toggleCtrl}
          onAlt={toggleAlt}
          onKey={triggerKey}
          onText={(text) => sendText(text)}
          onShortcut={triggerShortcut}
          onOpenCommands={() => setCommandsOpen(true)}
          onHideKeyboard={() => bundleRef.current?.term.textarea?.blur()}
        >
          <div className={styles.primarySlot}>
            {typing ? (
              <button
                type="button"
                className={styles.mode}
                aria-pressed={editing}
                aria-label={editing ? t('mobile.hideEditor') : t('mobile.openEditor')}
                data-draft={Boolean(draft)}
                onPointerDown={(event) => event.preventDefault()}
                onClick={() => {
                  toggleCtrl(false);
                  toggleAlt(false);
                  setEditing(!editing);
                }}
              >
                {editing ? <Keyboard size={19} aria-hidden="true" /> : t('mobile.textMode')}
              </button>
            ) : (
              <p role="status">
                <Eye size={16} aria-hidden="true" />
                <span>{t(`mobile.status.${status}`)}</span>
              </p>
            )}
          </div>
          <VoiceCaptureButton
            context="terminal"
            sessionKey={runtimeId}
            className={styles.voice}
            onFeedback={setFeedback}
            onTranscript={review}
          />
          {typing && editing && /[\r\n]/.test(draft) && (
            <button
              type="button"
              className={styles.mode}
              onPointerDown={(event) => event.preventDefault()}
              onClick={() => {
                setDraft((currentText) => currentText.replace(/\r\n?|\n/g, ' '));
                setFeedback('');
              }}
            >
              {t('mobile.joinLines')}
            </button>
          )}
          {!typing && (
            <div className={styles.scrollControls}>
              <IconButton
                label={t('mobile.scrollUp')}
                onClick={() => {
                  if (!terminal.scrollPage(-1)) {
                    setFeedback(t('mobile.scrollNeedsControl'));
                  }
                }}
              >
                <ChevronUp size={18} strokeWidth={2} aria-hidden="true" />
              </IconButton>
              <IconButton
                label={t('mobile.scrollDown')}
                onClick={() => {
                  if (!terminal.scrollPage(1)) {
                    setFeedback(t('mobile.scrollNeedsControl'));
                  }
                }}
              >
                <ChevronDown size={18} strokeWidth={2} aria-hidden="true" />
              </IconButton>
            </div>
          )}
          {!typing &&
            (finished ? (
              onRestart && status === 'ended' ? (
                <Button
                  tone="brand"
                  disabled={restarting}
                  aria-busy={restarting}
                  onClick={() => {
                    setRestarting(true);
                    void Promise.resolve(onRestart()).finally(() => setRestarting(false));
                  }}
                >
                  {t('mobile.restart')}
                </Button>
              ) : (
                <Button onClick={onBack}>{t('mobile.backToAgents')}</Button>
              )
            ) : status === 'reconnecting' ? (
              <Button tone="brand" onClick={terminal.retry}>
                {t('mobile.retryNow')}
              </Button>
            ) : (
              <Button
                tone="brand"
                onClick={() => {
                  if (terminal.acquire()) {
                    setAcquiring(true);
                  } else {
                    setFeedback(t('mobile.controlUnavailable'));
                  }
                }}
                disabled={status !== 'watching' || acquiring}
                aria-busy={acquiring}
              >
                <Keyboard size={18} aria-hidden="true" />
                {t(acquiring ? 'mobile.acquiring' : 'mobile.type')}
              </Button>
            ))}
        </TerminalKeyRow>
        {typing && editing && (
          <TerminalComposer
            draft={draft}
            provider={effectiveProvider}
            ctrl={ctrl}
            sending={sending || missionCheckRequired}
            attaching={attaching}
            onDraft={(nextValue) => {
              if (ctrl) toggleCtrl(false);
              if (alt) toggleAlt(false);
              if (feedback === t('mobile.multilineWarning')) setFeedback('');
              setDraft(nextValue);
            }}
            onControlCharacter={sendKey}
            onAttach={(file) => void handleAttach(file)}
            onSend={(submit) => void sendDraft(submit)}
          />
        )}
      </footer>
      {commandsOpen ? (
        <Suspense fallback={null}>
          <TerminalCommandSheet
            open={commandsOpen}
            onClose={() => setCommandsOpen(false)}
            provider={effectiveProvider}
            projectId={projectId}
            canSendDirect={typing && !busy && !missionCheckRequired}
            typing={typing}
            onSelectHarness={setHarnessOverride}
            onInsert={(text) => {
              setDraft((currentText) => {
                if (!currentText) return text;
                const sep = /\s$/.test(currentText) ? '' : ' ';
                return `${currentText}${sep}${text}`;
              });
              setEditing(true);
            }}
            onSendCommand={(command) => void sendDraft(true, command)}
            onRunShortcut={triggerShortcut}
          />
        </Suspense>
      ) : null}
      {readerOpen ? (
        <Suspense fallback={null}>
          <TerminalReadCopySheet
            open={readerOpen}
            onClose={() => setReaderOpen(false)}
            getVisibleText={terminal.copyText}
            lines={terminal.scrollbackLines(500)}
          />
        </Suspense>
      ) : null}
    </section>
  );
};
