import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { localReminderValue, originLimit, textLimit, type LocalNote } from './nexNoteStorage';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';

interface Props {
  initial: LocalNote;
  stale: boolean;
  busy: boolean;
  onSave: (item: LocalNote) => void;
  onCancel: () => void;
}

export function NexNoteEditor({ initial, stale, busy, onSave, onCancel }: Props) {
  const { t } = useTranslation('nexNotes');
  const input = useRef<HTMLTextAreaElement>(null);
  const [text, setText] = useState(initial.text);
  const [origin, setOrigin] = useState(initial.origin);
  const [value, setValue] = useState(localReminderValue(initial.reminder));
  const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const unchanged = value === localReminderValue(initial.reminder);
  const reminder = unchanged ? initial.reminder : value ? Date.parse(value) : null;
  const invalid =
    reminder !== null &&
    (!Number.isFinite(reminder) ||
      reminder < 0 ||
      reminder > 253402300799999 ||
      localReminderValue(reminder) !== value);
  useEffect(() => {
    input.current?.focus();
  }, []);
  return (
    <form
      className={styles.group}
      autoComplete="off"
      onSubmit={(event) => {
        event.preventDefault();
        if (text.trim() && !invalid && !busy && !stale)
          onSave({
            ...initial,
            text: text.trim(),
            origin: origin.trim(),
            reminder,
            zone: unchanged ? initial.zone : zone,
          });
      }}
    >
      <label className={notes.field}>
        {t('text')}
        <textarea
          ref={input}
          data-note-text
          required
          spellCheck={false}
          maxLength={textLimit}
          rows={3}
          value={text}
          onChange={(event) => setText(event.target.value)}
        />
      </label>
      <label className={notes.field}>
        {t('origin')}
        <input
          data-note-origin
          spellCheck={false}
          maxLength={originLimit}
          value={origin}
          onChange={(event) => setOrigin(event.target.value)}
        />
      </label>
      <label className={notes.field}>
        {t('reminder', { zone })}
        <input
          type="datetime-local"
          data-note-reminder
          value={value}
          aria-invalid={invalid}
          onChange={(event) => setValue(event.target.value)}
        />
      </label>
      {invalid && <span role="alert">{t('invalid')}</span>}
      <p className={styles.cardMeta}>{t('schedule')}</p>
      <div className={styles.cardActions}>
        <button
          type="submit"
          data-note-save
          className={styles.primaryBtn}
          disabled={!text.trim() || invalid || busy || stale}
        >
          {t('save')}
        </button>
        <button
          type="button"
          data-note-cancel
          className={styles.secondaryBtn}
          disabled={busy}
          onClick={onCancel}
        >
          {t('cancel')}
        </button>
      </div>
    </form>
  );
}
