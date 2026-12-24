import React, { useLayoutEffect, useRef } from 'react';
import { SendHorizontal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';
import styles from './PhoneTerminal.module.scss';

/** Writes in the phone's own text field, so correction and dictation work. */
export const TerminalComposer: React.FC<{
  draft: string;
  ctrl: boolean;
  onDraft: (next: string | ((current: string) => string)) => void;
  onControlCharacter: (character: string) => void;
  /** Types the text; with submit, presses Enter after it. */
  onSend: (submit: boolean) => void;
}> = ({ draft, ctrl, onDraft, onControlCharacter, onSend }) => {
  const { t } = useTranslation();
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
      <textarea
        ref={fieldRef}
        rows={1}
        value={draft}
        autoFocus
        autoCapitalize="sentences"
        aria-label={t('mobile.composer.label')}
        placeholder={ctrl ? t('mobile.composer.ctrl') : t('mobile.composer.placeholder')}
        onChange={(event) => {
          const typed = (event.nativeEvent as InputEvent).data;
          if (ctrl && typed) {
            onControlCharacter(typed.slice(-1));
            return;
          }
          onDraft(event.target.value);
        }}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            onSend(true);
          }
        }}
      />
      <VoiceCaptureButton
        context="terminal"
        className={styles.voice}
        onTranscript={(text) =>
          onDraft((current) => (current.trim() ? `${current.trimEnd()} ${text}` : text))
        }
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
