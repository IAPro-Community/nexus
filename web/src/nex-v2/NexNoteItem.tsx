import { useTranslation } from 'react-i18next';
import { useNexClipboard } from './useNexClipboard';
import type { LocalNote } from './nexNoteStorage';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';

interface Props {
  item: LocalNote;
  excerpt: string;
  due: boolean;
  busy: boolean;
  onEdit: () => void;
  onChange: (note: LocalNote) => void;
  onRemove: () => void;
}

export function NexNoteItem({ item, excerpt, due, busy, onEdit, onChange, onRemove }: Props) {
  const { t, i18n } = useTranslation('nexNotes');
  const { copy, result } = useNexClipboard(item.text);
  return (
    <article
      className={styles.card}
      data-nex-note-due={due}
      data-note-item
      data-severity={due ? 'WARNING' : 'INFO'}
    >
      <label className={notes.item}>
        <input
          type="checkbox"
          data-note-check
          disabled={busy}
          checked={item.done}
          onChange={() => onChange({ ...item, done: !item.done })}
        />
        {item.done ? <s>{excerpt}</s> : <strong>{excerpt}</strong>}
      </label>
      <p className={styles.cardMeta}>
        {item.origin || t('manual')} · {item.zone}
      </p>
      {item.reminder !== null && (
        <span>
          {due && <strong>{t('overdue')} · </strong>}
          <time dateTime={new Date(item.reminder).toISOString()}>
            {new Intl.DateTimeFormat(i18n.language, {
              dateStyle: 'short',
              timeStyle: 'short',
              timeZone: item.zone,
            }).format(item.reminder)}
          </time>
        </span>
      )}
      <div className={styles.cardActions}>
        <button
          type="button"
          data-note-open
          className={styles.primaryBtn}
          disabled={busy}
          onClick={onEdit}
        >
          {t('open')}
        </button>
        <button
          type="button"
          data-note-copy
          className={styles.secondaryBtn}
          onClick={() => void copy()}
        >
          {t('copy')}
        </button>
        {!item.done && item.reminder !== null && (
          <button
            type="button"
            data-note-snooze
            className={styles.secondaryBtn}
            disabled={busy}
            onClick={() =>
              onChange({
                ...item,
                reminder: Math.max(Date.now(), item.reminder ?? 0) + 3600000,
              })
            }
          >
            {t('snooze')}
          </button>
        )}
        <button
          type="button"
          data-note-delete
          className={styles.secondaryBtn}
          disabled={busy}
          onClick={onRemove}
        >
          {t('remove')}
        </button>
      </div>
      <span role="status">
        {result === 'copied' ? t('copied') : result === 'failed' ? t('copyFailed') : ''}
      </span>
    </article>
  );
}
