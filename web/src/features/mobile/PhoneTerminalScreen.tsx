import React, { useEffect, useRef, useState } from 'react';
import { ArrowLeft, Eye, Hand, Keyboard, ZoomIn, ZoomOut } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton } from '../../design-system';
import { FeatureTour } from '../work/FeatureTour';
import { PhoneTerminalSwitcher, type PhoneTerminalSession } from './PhoneTerminalSwitcher';
import { TerminalComposer } from './TerminalComposer';
import { TerminalKeyRow } from './TerminalKeyRow';
import { useTerminalDraft } from './terminalDraft';
import { controlSequence, keySequence, pasteSequence } from './terminalKeys';
import { usePhoneTerminal } from './usePhoneTerminal';
import styles from './PhoneTerminal.module.scss';

/** Agents read a line break glued to a paste as part of the text. */
const ENTER_AFTER_PASTE_MS = 120;

/**
 * One terminal at a time, opened as a spectator. Writing is a separate step
 * because it takes the terminal, and its size, from the computer.
 */
export const PhoneTerminalScreen: React.FC<{
  runtimeId: string;
  /** Drafts follow the agent, not one of its runs. */
  draftKey: string;
  initialPrompt?: string;
  projectId: string;
  sessions: PhoneTerminalSession[];
  onBack: () => void;
  onSelect: (session: PhoneTerminalSession) => void;
  onRuntimeChanged: (runtimeId: string) => void;
  /** Leads to the screen that can start the agent again. */
  onRestart?: () => void;
}> = ({
  runtimeId,
  draftKey,
  initialPrompt,
  projectId,
  sessions,
  onBack,
  onSelect,
  onRuntimeChanged,
  onRestart,
}) => {
  const { t } = useTranslation();
  const terminal = usePhoneTerminal(runtimeId, onRuntimeChanged);
  const { status, send } = terminal;
  const typing = status === 'typing';
  const [ctrl, setCtrl] = useState(false);
  const [draft, setDraft] = useTerminalDraft(draftKey, initialPrompt);
  const enterTimer = useRef(0);
  useEffect(() => () => window.clearTimeout(enterTimer.current), []);
  useEffect(() => setCtrl(false), [typing]);

  const current = sessions.find((session) => session.runtimeId === runtimeId);
  const next = sessions.find((session) => session.needsYou && session.runtimeId !== runtimeId);
  const finished = status === 'ended' || status === 'revoked' || status === 'unavailable';

  const sendDraft = (submit: boolean) => {
    if (!send(pasteSequence(draft, terminal.modes()))) return;
    setDraft('');
    if (submit) {
      window.clearTimeout(enterTimer.current);
      enterTimer.current = window.setTimeout(() => send('\r'), ENTER_AFTER_PASTE_MS);
    }
  };

  return (
    <section
      className={styles.screen}
      data-status={status}
      data-runtime-id={runtimeId}
      data-feature-tour-scope
      data-tour="mobile-terminal"
      aria-label={current?.title ?? t('mobile.terminal')}
    >
      <header className={styles.header}>
        <IconButton label={t('mobile.backToAgents')} onClick={onBack}>
          <ArrowLeft size={20} aria-hidden="true" />
        </IconButton>
        <PhoneTerminalSwitcher current={current} sessions={sessions} onSelect={onSelect} />
        {typing ? (
          <Button onClick={terminal.release}>{t('mobile.done')}</Button>
        ) : (
          <>
            <FeatureTour projectId={projectId} surface="mobile-terminal" compact />
            <IconButton
              label={terminal.whole ? t('mobile.zoomIn') : t('mobile.zoomOut')}
              onClick={() => terminal.toggleWhole(!terminal.whole)}
            >
              {terminal.whole ? (
                <ZoomIn size={20} aria-hidden="true" />
              ) : (
                <ZoomOut size={20} aria-hidden="true" />
              )}
            </IconButton>
          </>
        )}
      </header>
      {next && !typing ? (
        <button type="button" className={styles.next} onClick={() => onSelect(next)}>
          <Hand size={16} aria-hidden="true" />
          <span>{t('mobile.nextNeedsYou', { agent: next.title })}</span>
        </button>
      ) : null}
      <div className={styles.frame} ref={terminal.frameRef}>
        <div className={styles.stage} ref={terminal.stageRef}>
          <div className={styles.host} ref={terminal.hostRef} />
        </div>
      </div>
      {typing ? (
        <footer className={styles.typing}>
          <TerminalKeyRow
            ctrl={ctrl}
            onCtrl={setCtrl}
            onKey={(key) => send(keySequence(key, terminal.modes()))}
          />
          <TerminalComposer
            draft={draft}
            ctrl={ctrl}
            onDraft={setDraft}
            onControlCharacter={(character) => {
              send(controlSequence(character));
              setCtrl(false);
            }}
            onSend={sendDraft}
          />
        </footer>
      ) : (
        <footer className={styles.watching}>
          <p role="status">
            <Eye size={16} aria-hidden="true" />
            <span>{t(`mobile.status.${status}`)}</span>
          </p>
          {finished ? (
            onRestart && status === 'ended' ? (
              <Button tone="brand" onClick={onRestart}>
                {t('mobile.restart')}
              </Button>
            ) : (
              <Button onClick={onBack}>{t('mobile.backToAgents')}</Button>
            )
          ) : (
            <Button tone="brand" onClick={terminal.acquire} disabled={status !== 'watching'}>
              <Keyboard size={18} aria-hidden="true" />
              {t('mobile.type')}
            </Button>
          )}
        </footer>
      )}
    </section>
  );
};
