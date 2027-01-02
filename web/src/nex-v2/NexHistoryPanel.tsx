import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import './nexHistoryMessages';
import {
  changeNexHistory,
  previewNexHistory,
  readNexBackup,
  type NexHistoryScope,
} from './nexHistoryClient';
import styles from './NexChatTab.module.scss';

interface HistoryProps extends NexHistoryScope {
  label: string;
  archived: boolean;
  onClose: () => void;
  onRestore: (id: string, title: string) => void;
}

const button = styles.smallBtn + ' ' + styles.copyReplyButton;

export function NexHistoryPanel(props: HistoryProps) {
  const { t, i18n } = useTranslation('nexHistory');
  const { projectId, conversationId } = props;
  const [preview, setPreview] = useState<Awaited<ReturnType<typeof previewNexHistory>>>();
  const [file, setFile] = useState<Awaited<ReturnType<typeof readNexBackup>>>();
  const [title, setTitle] = useState(() => t('defaultName'));
  const [selection, setSelection] = useState(0);
  const [removing, setRemoving] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<'failed' | 'invalid'>();
  const [revision, setRevision] = useState(0);
  const back = useRef<HTMLButtonElement>(null);
  const alive = useRef(false);
  const dates = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' });
  const numbers = new Intl.NumberFormat(i18n.language);
  const pairs = (count: number) => t('pair', { count, total: numbers.format(count) });
  const point = preview?.recovery.points.find((p) => p.sequence === selection);
  const enabled = preview?.recovery.enabled;
  const reload = () => {
    setPreview(undefined);
    setFile(undefined);
    setError(undefined);
    setRemoving(false);
    setRevision((previous) => previous + 1);
  };

  useEffect(() => {
    back.current?.focus();
    alive.current = true;
    const controller = new AbortController();
    void previewNexHistory({ projectId, conversationId }, controller.signal)
      .then((data) => {
        if (controller.signal.aborted) return;
        setPreview(data);
        setSelection(data.recovery.points[0]?.sequence ?? 0);
      })
      .catch(() => {
        if (!controller.signal.aborted) setError('failed');
      });
    return () => {
      controller.abort();
      alive.current = false;
    };
  }, [projectId, conversationId, revision]);

  async function pick(candidate?: File) {
    setFile(undefined);
    setError(undefined);
    if (!candidate || !preview) return;
    setBusy(true);
    try {
      setFile(await readNexBackup(candidate, projectId, preview.limit));
    } catch {
      setError('invalid');
    } finally {
      setBusy(false);
    }
  }

  async function run(action: Parameters<typeof changeNexHistory>[1]) {
    setBusy(true);
    setError(undefined);
    try {
      const id = await changeNexHistory({ projectId, conversationId }, action);
      if (!alive.current) return;
      if (id) props.onRestore(id, title.trim());
      else reload();
    } catch {
      setError(action.operation === 'import' ? 'invalid' : 'failed');
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className={styles.threadPicker} aria-label={t('open')}>
      <button type="button" ref={back} className={button} disabled={busy} onClick={props.onClose}>
        {t('back')}
      </button>
      <strong className={styles.chatText}>{props.label}</strong>
      {!preview && !error && <p role="status">{t('loading')}</p>}
      {preview && (
        <>
          {!preview.complete ? (
            <p role="alert">{t('damaged')}</p>
          ) : !preview.summary.length ? (
            <p className={styles.emptyText}>{t('empty')}</p>
          ) : (
            <>
              <details data-nex-history-summary>
                <summary className={styles.copyReplyButton}>{t('summary')}</summary>
                {preview.summary.map((item) => (
                  <article className={styles.proposalBox} key={item.user_sequence}>
                    <span className={styles.sourceLabel}>
                      {dates.format(new Date(item.created_at))} ·{' '}
                      {t(item.source === 'configured_model' ? 'model' : 'local')}
                    </span>
                    <p className={styles.chatText}>
                      #{item.user_sequence} · {item.question}
                    </p>
                    <p className={styles.chatText}>
                      #{item.assistant_sequence} · {item.answer}
                    </p>
                    {!!item.evidence_ids?.length && (
                      <p className={styles.chatText}>
                        {t('refs', { ids: item.evidence_ids.join(', ') })}
                      </p>
                    )}
                  </article>
                ))}
              </details>
              <details data-nex-history-context>
                <summary className={styles.copyReplyButton}>{t('context')}</summary>
                <p className={styles.emptyText}>{t('hint')}</p>
                {preview.context.map((turn) => (
                  <p className={styles.chatText} key={turn.sequence}>
                    <strong>{t(turn.role === 'user' ? 'you' : 'assistant')}</strong> ·{' '}
                    {turn.content}
                  </p>
                ))}
              </details>
            </>
          )}
          <section className={styles.memoryBox} aria-label={t('checkpoints')}>
            <strong>{t('checkpoints')}</strong>
            <p className={styles.emptyText}>{t('retention')}</p>
            {enabled && <span role="status">{t('active')}</span>}
            <button
              type="button"
              data-nex-history-toggle
              className={button}
              disabled={busy || (!enabled && (props.archived || !preview.complete))}
              onClick={() =>
                enabled && !removing
                  ? setRemoving(true)
                  : void run({ operation: enabled ? 'disable' : 'enable' })
              }
            >
              {t(removing ? 'remove' : enabled ? 'disable' : 'enable')}
            </button>
            {point && (
              <select
                aria-label={t('checkpoints')}
                disabled={busy}
                value={selection}
                onChange={(event) => setSelection(Number(event.target.value))}
              >
                {preview.recovery.points.map((entry) => (
                  <option key={entry.sequence} value={entry.sequence}>
                    {t('point', {
                      date: dates.format(new Date(entry.created_at)),
                      total: pairs(entry.exchanges),
                    })}
                  </option>
                ))}
              </select>
            )}
          </section>
          <label>
            {t('copy')}
            <input
              maxLength={120}
              value={title}
              disabled={busy}
              onChange={(event) => setTitle(event.target.value)}
            />
          </label>
          {point && (
            <button
              type="button"
              className={button}
              data-nex-history-restore
              disabled={busy || !title.trim()}
              onClick={() =>
                void run({ operation: 'restore', sequence: point.sequence, title: title.trim() })
              }
            >
              {t('restore')}
            </button>
          )}
          <label>
            {t('file')}
            <input
              data-nex-history-import
              type="file"
              accept=".json,application/json"
              disabled={busy}
              onChange={(event) => void pick(event.target.files?.[0])}
            />
          </label>
          {file && (
            <>
              <p className={styles.emptyText}>{t('fileInfo', { total: pairs(file.exchanges) })}</p>
              <button
                type="button"
                className={button}
                data-nex-history-confirm
                disabled={busy || !title.trim()}
                onClick={() =>
                  void run({ operation: 'import', title: title.trim(), backup: file.data })
                }
              >
                {t('confirm')}
              </button>
            </>
          )}
        </>
      )}
      {error && (
        <>
          <p role="alert" className={styles.chatText}>
            {t(error, { limit: pairs(preview?.limit ?? 80) })}
          </p>
          {error === 'failed' && (
            <button type="button" className={button} onClick={reload}>
              {t('retry')}
            </button>
          )}
        </>
      )}
    </section>
  );
}
