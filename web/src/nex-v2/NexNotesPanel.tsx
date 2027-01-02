import { lazy, Suspense, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NexNoteEditor } from './NexNoteEditor';
import { NexNoteItem } from './NexNoteItem';
import { newNexRequestId } from './nexV2Client';
import {
  dueNote,
  noteExcerpt,
  noteLimit,
  readNotes,
  writeNotes,
  type LocalNote,
} from './nexNoteStorage';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';
import './nexMeetingMessages';

const NexMeetingPanel = lazy(() => import('./NexMeetingPanel'));

type Intent =
  | { type: 'meeting' }
  | { type: 'edit'; item: LocalNote; version: string | null }
  | { type: 'delete'; item: LocalNote }
  | { type: 'revoke' };

export function NexNotesPanel({ scope, personal }: { scope: string; personal: boolean }) {
  const { t, i18n } = useTranslation('nexNotes');
  const { t: meeting } = useTranslation('nexMeeting');
  const [book, setBook] = useState(() => readNotes(scope));
  const [query, setQuery] = useState('');
  const [intent, setIntent] = useState<Intent>();
  const [error, setError] = useState<'changed' | 'failed'>();
  const [busy, setBusy] = useState(false);
  const [now, setNow] = useState(Date.now);
  const details = useRef<HTMLDetailsElement>(null);
  const search = useRef<HTMLInputElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const summary = useRef<HTMLElement>(null);
  const ready = book.status === 'enabled';
  const count = book.items.filter((item) => dueNote(item, now)).length;
  const format = new Intl.NumberFormat(i18n.language);
  const results = book.items
    .flatMap((item) => {
      const excerpt = noteExcerpt(item, query);
      return excerpt === null ? [] : [{ item, excerpt, due: dueNote(item, now) }];
    })
    .sort((a, b) => Number(b.due) - Number(a.due));

  useEffect(() => {
    function sync(event: StorageEvent) {
      if (event.key !== scope && event.key !== null) return;
      const next = readNotes(scope);
      setBook(next);
      if (next.status !== 'enabled') setQuery('');
      setIntent((old) => (next.status === 'enabled' && old?.type === 'edit' ? old : undefined));
      setError(next.status === 'enabled' ? 'changed' : undefined);
    }
    window.addEventListener('storage', sync);
    return () => window.removeEventListener('storage', sync);
  }, [scope]);

  useEffect(() => {
    if (!ready || intent) return;
    function shortcut(event: KeyboardEvent) {
      if (
        event.defaultPrevented ||
        event.isComposing ||
        event.altKey ||
        event.metaKey ||
        !event.ctrlKey ||
        !event.shiftKey ||
        event.key.toLowerCase() !== 'f' ||
        !details.current ||
        !search.current
      )
        return;
      event.preventDefault();
      details.current.open = true;
      search.current.focus();
      search.current.select();
    }
    window.addEventListener('keydown', shortcut);
    return () => window.removeEventListener('keydown', shortcut);
  }, [ready, intent]);

  // Only schedule the next reminder while Attention is mounted. No polling or
  // system notifications. Recompute overdue reminders on resume.
  useEffect(() => {
    const next = Math.min(
      ...book.items.flatMap((item) =>
        !item.done && item.reminder !== null && item.reminder > now ? [item.reminder] : [],
      ),
    );
    if (!Number.isFinite(next)) return;
    const refresh = () => setNow(Date.now());
    const timer = window.setTimeout(refresh, Math.min(2147483647, Math.max(1, next - Date.now())));
    window.addEventListener('focus', refresh);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('focus', refresh);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [now, book]);

  useEffect(() => {
    if (intent && intent.type !== 'edit') cancel.current?.focus();
  }, [intent]);

  function close() {
    setIntent(undefined);
    setError(undefined);
    summary.current?.focus();
  }

  async function commit(items: LocalNote[] | null) {
    if (busy) return;
    setBusy(true);
    const result = await writeNotes(scope, book, items);
    setBusy(false);
    if (result === 'failed') {
      setError('failed');
      return;
    }
    const next = readNotes(scope);
    setBook(next);
    setNow(Date.now());
    if (next.status !== 'enabled') setQuery('');
    if (result === 'changed') {
      if (intent?.type !== 'edit' || next.status !== 'enabled') setIntent(undefined);
      setError('changed');
      return;
    }
    setError(undefined);
    if (intent?.type === 'edit' || intent?.type === 'meeting') setQuery('');
    if (intent || !ready) close();
  }

  function save(item: LocalNote) {
    if (!item.id) item = { ...item, id: newNexRequestId() };
    void commit([item, ...book.items.filter((other) => other.id !== item.id)]);
  }

  function edit(item?: LocalNote) {
    setError(undefined);
    setIntent({
      type: 'edit',
      version: book.raw,
      item: item ?? {
        id: '',
        text: '',
        origin: '',
        reminder: null,
        done: false,
        zone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      },
    });
  }

  return (
    <details
      ref={details}
      className={styles.updateRow + ' ' + notes.notes}
      data-nex-notes
      data-feature-tour-scope="nex-local-notes"
      data-tour="nex-local-notes"
      onToggle={(event) => {
        if (event.currentTarget.open) event.currentTarget.scrollIntoView?.({ block: 'start' });
      }}
    >
      <summary ref={summary} className={styles.updateTitle}>
        {t('title')}{' '}
        <span role="status">{count > 0 && t('due', { total: format.format(count) })}</span>
      </summary>
      <div className={styles.group}>
        <p data-note-scope className={styles.cardMeta}>
          {t(personal ? 'personalScope' : 'projectScope')}
        </p>
        {error && <div role="alert">{t(error)}</div>}
        {ready && intent?.type === 'meeting' ? (
          <Suspense fallback={<span role="status">{meeting('open')}</span>}>
            <NexMeetingPanel
              remaining={noteLimit - book.items.length}
              busy={busy}
              onSave={(tasks) =>
                void commit([
                  ...tasks.map((task) => ({ ...task, id: newNexRequestId() })),
                  ...book.items,
                ])
              }
              onCancel={close}
            />
          </Suspense>
        ) : intent?.type === 'edit' ? (
          <NexNoteEditor
            initial={intent.item}
            busy={busy}
            stale={intent.version !== book.raw}
            onSave={save}
            onCancel={close}
          />
        ) : intent ? (
          <>
            <strong>{t(intent.type === 'delete' ? 'removeQuestion' : 'revokeQuestion')}</strong>
            {intent.type === 'delete' && (
              <p className={styles.cardMeta}>{noteExcerpt(intent.item, '')}</p>
            )}
            <div className={styles.cardActions}>
              <button
                type="button"
                ref={cancel}
                data-note-cancel
                className={styles.secondaryBtn}
                disabled={busy}
                onClick={close}
              >
                {t('cancel')}
              </button>
              <button
                type="button"
                data-note-confirm
                className={styles.primaryBtn}
                disabled={busy}
                onClick={() =>
                  void commit(
                    intent.type === 'delete'
                      ? book.items.filter((item) => item.id !== intent.item.id)
                      : null,
                  )
                }
              >
                {t('confirm')}
              </button>
            </div>
          </>
        ) : (
          <>
            {book.status === 'disabled' ? (
              <>
                <p className={styles.cardMeta}>{t('consent')}</p>
                <button
                  type="button"
                  data-note-enable
                  className={styles.primaryBtn}
                  disabled={busy}
                  onClick={() => void commit([])}
                >
                  {t('enable')}
                </button>
              </>
            ) : ready ? (
              <>
                <label className={notes.field}>
                  {t('search')}
                  <input
                    ref={search}
                    data-note-search
                    type="search"
                    autoComplete="off"
                    spellCheck={false}
                    aria-keyshortcuts="Control+Shift+F"
                    maxLength={72}
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                  />
                </label>
                {book.items.length < noteLimit ? (
                  <button
                    type="button"
                    data-note-new
                    className={styles.primaryBtn}
                    disabled={busy}
                    onClick={() => edit()}
                  >
                    {t('add')}
                  </button>
                ) : (
                  <p className={styles.cardMeta}>
                    {t('limit', { total: format.format(noteLimit) })}
                  </p>
                )}
                <button
                  type="button"
                  data-meeting-open
                  data-tour="nex-local-meeting"
                  className={styles.secondaryBtn}
                  disabled={busy}
                  onClick={() => {
                    setError(undefined);
                    setIntent({ type: 'meeting' });
                  }}
                >
                  {meeting('open')}
                </button>
                {!results.length && <span role="status">{t(query ? 'noMatch' : 'empty')}</span>}
                {results.map(({ item, excerpt, due }) => (
                  <NexNoteItem
                    key={item.id}
                    item={item}
                    excerpt={excerpt}
                    due={due}
                    busy={busy}
                    onEdit={() => edit(item)}
                    onChange={(changed) =>
                      void commit(book.items.map((x) => (x.id === item.id ? changed : x)))
                    }
                    onRemove={() => setIntent({ type: 'delete', item })}
                  />
                ))}
              </>
            ) : (
              <>
                <span role="alert">{t(book.status)}</span>
                <button
                  type="button"
                  className={styles.secondaryBtn}
                  onClick={() => setBook(readNotes(scope))}
                >
                  {t('retry')}
                </button>
              </>
            )}
            {(ready || book.status === 'corrupt') && (
              <button
                type="button"
                data-note-revoke
                disabled={busy}
                className={styles.secondaryBtn}
                onClick={() => setIntent({ type: 'revoke' })}
              >
                {t('revoke')}
              </button>
            )}
          </>
        )}
      </div>
    </details>
  );
}
