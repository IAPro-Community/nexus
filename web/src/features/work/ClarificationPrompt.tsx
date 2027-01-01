import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Input } from '../../design-system';
import { asStringArray } from '../../lib/safeArray';
import { appendDictation } from '../voice/appendDictation';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';
import styles from './ClarificationPrompt.module.scss';

export type ClarificationPromptItem = {
  id: string;
  question: string;
  rationale?: string;
  severity?: string;
  suggested_options?: string[] | null;
  default_choice?: string;
};

/** Keyboard focus wrap for the options (arrow keys). */
export function nextOptionFocusIndex(current: number, length: number, delta: number): number {
  if (length <= 0) return 0;
  return (current + delta + length) % length;
}

/** One question: choosing an option answers it; a text answer needs the button or Enter. */
export const ClarificationPrompt: React.FC<{
  item: ClarificationPromptItem;
  /** Shown above the question. */
  title?: string;
  busy?: boolean;
  onAnswer: (answer: string) => void;
  onDismiss?: () => void;
  onRemember?: (answer: string) => void;
  allowDismiss?: boolean;
  showRemember?: boolean;
}> = ({
  item,
  title,
  busy = false,
  onAnswer,
  onDismiss,
  onRemember,
  allowDismiss = false,
  showRemember = false,
}) => {
  const { t } = useTranslation();
  const questionId = useId();
  const options = useMemo(
    () => asStringArray(item.suggested_options).filter(Boolean),
    [item.suggested_options],
  );
  const [text, setText] = useState('');
  const [writing, setWriting] = useState(false);
  const [remember, setRemember] = useState(false);
  const initial = Math.max(0, options.indexOf(item.default_choice || ''));
  const [current, setCurrent] = useState(initial);
  const list = useRef<HTMLDivElement>(null);
  const typed = writing || options.length === 0;

  useEffect(() => {
    setText('');
    setWriting(false);
    setRemember(false);
    setCurrent(initial);
  }, [item.id, initial]);

  const answer = (value: string) => {
    const next = value.trim();
    if (!next || busy) return;
    if (remember && onRemember) onRemember(next);
    else onAnswer(next);
  };

  const move = (event: React.KeyboardEvent) => {
    const delta = ['ArrowDown', 'ArrowRight'].includes(event.key)
      ? 1
      : ['ArrowUp', 'ArrowLeft'].includes(event.key)
        ? -1
        : 0;
    if (!delta) return;
    event.preventDefault();
    const next = nextOptionFocusIndex(current, options.length, delta);
    setCurrent(next);
    list.current?.querySelectorAll('button')[next]?.focus();
  };

  return (
    <section
      className={styles.root}
      data-severity={item.severity || 'RECOMMENDED'}
      aria-label={item.question}
    >
      {title ? <h3>{title}</h3> : null}
      <p id={questionId} className={styles.question}>
        {item.question}
      </p>
      {item.rationale ? <p className={styles.rationale}>{item.rationale}</p> : null}
      {typed ? (
        <form
          className={styles.options}
          onSubmit={(event) => {
            event.preventDefault();
            answer(text);
          }}
        >
          <Input
            value={text}
            onChange={setText}
            placeholder={t('flow.answerRequired')}
            aria-labelledby={questionId}
            autoFocus={writing}
            disabled={busy}
          />
          <VoiceCaptureButton
            context="field"
            sessionKey={item.id}
            disabled={busy}
            onTranscript={(said) => setText((current) => appendDictation(current, said))}
          />
          <Button tone="brand" type="submit" disabled={busy || !text.trim()}>
            {t('work.composer.answer')}
          </Button>
        </form>
      ) : (
        <div
          ref={list}
          className={styles.options}
          role="listbox"
          aria-labelledby={questionId}
          onKeyDown={move}
        >
          {options.map((option, index) => (
            <button
              key={option}
              type="button"
              role="option"
              aria-selected={index === current}
              tabIndex={index === current ? 0 : -1}
              disabled={busy}
              onFocus={() => setCurrent(index)}
              onClick={() => answer(option)}
            >
              {option}
            </button>
          ))}
        </div>
      )}
      <div className={styles.actions}>
        {options.length > 0 ? (
          <Button tone="ghost" disabled={busy} onClick={() => setWriting((open) => !open)}>
            {t(typed ? 'flow.chooseOption' : 'flow.otherOption')}
          </Button>
        ) : null}
        {allowDismiss && onDismiss ? (
          <Button tone="ghost" disabled={busy} onClick={onDismiss}>
            {t('work.composer.dismiss')}
          </Button>
        ) : null}
        {showRemember && onRemember ? (
          <label>
            <input
              type="checkbox"
              checked={remember}
              disabled={busy}
              onChange={(event) => setRemember(event.target.checked)}
            />
            {t('work.rememberThisForProject')}
          </label>
        ) : null}
      </div>
    </section>
  );
};
