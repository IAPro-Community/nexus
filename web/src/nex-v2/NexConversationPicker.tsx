import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { changeNexThread, nexProjectChoices, nexThreads, type NexThread } from './nexV2Client';
import { NexHistoryPanel } from './NexHistoryPanel';
import styles from './NexChatTab.module.scss';
import './nexPanelMessages';

export interface NexSelection {
  projectId: string;
  conversationId: string;
  label: string;
}

export function NexConversationPicker({
  initial,
  onSelect,
  onClose,
}: {
  initial: NexSelection;
  onSelect: (selection: NexSelection) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [projectId, setProjectId] = useState(initial.projectId);
  const [projects, setProjects] = useState<{ id: string; name: string }[]>([]);
  const [items, setItems] = useState<NexThread[]>([]);
  const [id, setId] = useState(initial.conversationId);
  const [title, setTitle] = useState('');
  const [search, setSearch] = useState('');
  const [error, setError] = useState(false);
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  const historyTrigger = useRef<HTMLButtonElement>(null);
  const selected = items.find((item) => item.conversation_id === id);
  const projectName = projectId
    ? (projects.find((p) => p.id === projectId)?.name ?? projectId)
    : t('nexV2.threadGlobal');
  useEffect(() => {
    void nexProjectChoices()
      .then(setProjects)
      .catch(() => setError(true));
  }, []);
  useEffect(() => {
    let current = true;
    const timer = window.setTimeout(() => {
      void nexThreads(projectId, search)
        .then((data) => {
          if (current) setItems(data);
        })
        .catch(() => {
          if (current) setError(true);
        });
    }, 150);
    return () => {
      current = false;
      window.clearTimeout(timer);
    };
  }, [projectId, search]);
  const open = (conversationId: string, name: string) =>
    onSelect({
      projectId,
      conversationId,
      label: projectName + ' · ' + (name || t('nexV2.threadDefault')),
    });
  const run = async (operation: Parameters<typeof changeNexThread>[2]) => {
    setBusy(true);
    setError(false);
    try {
      const next = await changeNexThread(projectId, id, operation, title.trim());
      if (operation === 'export') return;
      if (operation === 'archive' || operation === 'delete') open('', '');
      else open(next, operation === 'restore' ? (selected?.title ?? '') : title.trim());
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  };
  const reset = () => {
    setItems([]);
    setId('');
    setTitle('');
    setConfirm(false);
  };
  if (historyOpen && selected) {
    return (
      <NexHistoryPanel
        key={JSON.stringify([projectId, id])}
        projectId={projectId}
        conversationId={id}
        archived={selected.archived}
        label={projectName + ' · ' + (selected.title || t('nexV2.threadDefault'))}
        onRestore={open}
        onClose={() => {
          setHistoryOpen(false);
          requestAnimationFrame(() => historyTrigger.current?.focus());
        }}
      />
    );
  }
  return (
    <section className={styles.threadPicker} aria-label={t('nexV2.threads')}>
      <button type="button" className={styles.smallBtn} disabled={busy} onClick={onClose}>
        {t('nexV2.threadBack')}
      </button>
      <label>
        {t('nexV2.threadProject')}
        <select
          value={projectId}
          disabled={busy}
          onChange={(e) => {
            reset();
            setProjectId(e.target.value);
            setSearch('');
          }}
        >
          <option value="">{t('nexV2.threadGlobal')}</option>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>
      <input
        type="search"
        disabled={busy}
        aria-label={t('nexV2.threadSearch')}
        placeholder={t('nexV2.threadSearch')}
        value={search}
        onChange={(e) => {
          reset();
          setSearch(e.target.value);
        }}
      />
      <label>
        {t('nexV2.threads')}
        <select
          data-nex-thread-list
          disabled={busy}
          value={selected ? id : '_'}
          onChange={(e) => {
            setId(e.target.value);
            setTitle(items.find((item) => item.conversation_id === e.target.value)?.title ?? '');
            setConfirm(false);
          }}
        >
          {!selected && (
            <option value="_" disabled>
              {t('nexV2.threadSelect')}
            </option>
          )}
          {items.map((item) => (
            <option value={item.conversation_id} key={item.conversation_id}>
              {item.archived ? t('nexV2.threadArchived') + ' · ' : ''}
              {item.title || t('nexV2.threadDefault')}
            </option>
          ))}
        </select>
      </label>
      <input
        data-nex-thread-title
        maxLength={120}
        disabled={busy}
        aria-label={t('nexV2.threadName')}
        placeholder={t('nexV2.threadName')}
        value={title}
        onChange={(e) => setTitle(e.target.value)}
      />
      <div className={styles.toolbar}>
        <button
          type="button"
          data-nex-thread-create
          className={styles.smallBtn}
          disabled={busy || !title.trim()}
          onClick={() => void run('create')}
        >
          {t('nexV2.threadCreate')}
        </button>
        {selected && (
          <>
            {!selected.archived && (
              <button
                type="button"
                className={styles.smallBtn}
                data-nex-thread-open
                disabled={busy}
                onClick={() => open(id, selected.title)}
              >
                {t('nexV2.threadOpen')}
              </button>
            )}
            <button
              type="button"
              className={styles.smallBtn}
              disabled={busy}
              onClick={() => void run('export')}
            >
              {t('nexV2.threadExport')}
            </button>
            <button
              type="button"
              ref={historyTrigger}
              data-nex-thread-history
              className={styles.smallBtn}
              disabled={busy}
              onClick={() => {
                setConfirm(false);
                setHistoryOpen(true);
              }}
            >
              {t('nexHistory:open')}
            </button>
            {id && (
              <>
                {!selected.archived && (
                  <button
                    type="button"
                    className={styles.smallBtn}
                    disabled={busy || !title.trim()}
                    onClick={() => void run('rename')}
                  >
                    {t('nexV2.threadRename')}
                  </button>
                )}
                <button
                  type="button"
                  className={styles.smallBtn}
                  disabled={busy}
                  onClick={() => void run(selected.archived ? 'restore' : 'archive')}
                >
                  {t(selected.archived ? 'nexV2.threadRestore' : 'nexV2.threadArchive')}
                </button>
                <button
                  type="button"
                  className={styles.smallBtn}
                  disabled={busy}
                  onClick={() => (confirm ? void run('delete') : setConfirm(true))}
                >
                  {t(confirm ? 'nexV2.threadConfirm' : 'nexV2.threadDelete')}
                </button>
              </>
            )}
          </>
        )}
      </div>
      {error && <p role="alert">{t('nexV2.threadError')}</p>}
    </section>
  );
}
