import React, { useLayoutEffect, useRef } from 'react';
import { SendHorizontal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { terminalSuggestions } from './terminalSuggestions';
import styles from './PhoneTerminal.module.scss';

/** Writes in the phone's own text field, so correction and dictation work. */
export const TerminalComposer: React.FC<{
  draft: string;
  provider?: string;
  ctrl: boolean;
  onDraft: (next: string | ((current: string) => string)) => void;
  onControlCharacter: (character: string) => void;
  /** Types the text; with submit, presses Enter after it. */
  onSend: (submit: boolean) => void;
}> = ({ draft, provider, ctrl, onDraft, onControlCharacter, onSend }) => {
  const { t } = useTranslation();
  const [atEnd, setAtEnd] = React.useState(true);
  const [composing, setComposing] = React.useState(false);
  const suggestions = atEnd && !composing && !ctrl ? terminalSuggestions(draft, provider) : [];
  const fieldRef = useRef<HTMLTextAreaElement>(null);
  useLayoutEffect(() => {
    const field = fieldRef.current;
    if (!field) return;
    field.style.height = 'auto';
    field.style.height = `${field.scrollHeight + 2}px`;
  }, [draft]);
  return (
    <form
      className={styles.composer}
      onSubmit={(event) => {
        event.preventDefault();
        onSend(true);
      }}
    >
      {suggestions.length > 0 && (
        <div className={styles.suggestions} role="group" aria-label={t('mobile.suggestions')}>
          {suggestions.map((command) => (
            <button
              key={command}
              type="button"
              onPointerDown={(event) => event.preventDefault()}
              onClick={() => {
                onDraft(command);
                fieldRef.current?.focus();
              }}
            >
              {command}
            </button>
          ))}
        </div>
      )}
      <textarea
        ref={fieldRef}
        rows={1}
        value={draft}
        autoFocus
        autoCapitalize="off"
        autoComplete="off"
        onSelect={(event) => {
          const field = event.currentTarget;
          setAtEnd(field.selectionStart === field.value.length);
        }}
        onCompositionStart={() => setComposing(true)}
        onCompositionEnd={() => setComposing(false)}
        aria-label={t('mobile.composer.label')}
        placeholder={ctrl ? t('mobile.composer.ctrl') : t('mobile.composer.placeholder')}
        onChange={(event) => {
          const { data, inputType, isComposing } = event.nativeEvent as InputEvent;
          if (ctrl && inputType === 'insertText' && !isComposing && data?.length === 1) {
            onControlCharacter(data);
            return;
          }
          onDraft(event.target.value);
        }}
        onKeyDown={(event) => {
          if (
            !event.nativeEvent.isComposing &&
            event.key === 'Enter' &&
            (event.ctrlKey || event.metaKey)
          ) {
            event.preventDefault();
            onSend(true);
          }
        }}
      />
      <button
        type="button"
        className={styles.insert}
        disabled={!draft}
        onPointerDown={(event) => event.preventDefault()}
        onClick={() => onSend(false)}
        title={t('mobile.composer.insertHint')}
      >
        {t('mobile.composer.insert')}
      </button>
      <button
        type="submit"
        className={styles.send}
        disabled={!draft.trim()}
        aria-label={t('mobile.composer.send')}
        onPointerDown={(event) => event.preventDefault()}
      >
        <SendHorizontal size={20} aria-hidden="true" />
      </button>
    </form>
  );
};
