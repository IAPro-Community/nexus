import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { readNexDocument, NexDocumentError, type NexDocument } from './nexDocument';
import {
  compareSources,
  comparisonIndex,
  sourceExcerpt,
  matchingEntries,
  type SourceEntry,
} from './nexSourceComparison';
import { notebookKey, readNotes } from './nexNoteStorage';
import { nexProjectChoices } from './nexV2Client';
import { NexSourceResults } from './NexSourceResults';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';
import './nexSourceMessages';
import NexResearchPicker, { type ResearchPage } from './NexResearchPicker';

type Slot =
  | {
      file: NexDocument;
      date: number;
      version: number;
      page?: Pick<ResearchPage, 'project' | 'url' | 'truncated'>;
    }
  | { error: 'invalid' | 'limit' | 'empty' | 'loading' }
  | null;
export default function NexSourceSearch({ projectId }: { projectId: string }) {
  const { t, i18n } = useTranslation('nexSources');
  const container = useRef<HTMLDetailsElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const versions = useRef([0, 0, 0]);
  const [query, setQuery] = useState('');
  const [slots, setSlots] = useState<Slot[]>([null, null]);
  const [projects, setProjects] = useState<SourceEntry[] | 'loading' | 'unavailable' | null>(null);
  const [notebook, setNotebook] = useState<SourceEntry[] | 'noNotes' | null>(null);
  const [epoch, setEpoch] = useState(0);
  const pinned =
    projectId ||
    slots.flatMap((s) => (s && 'file' in s && s.page ? [s.page.project] : []))[0] ||
    '';
  const scope = notebookKey(projectId);
  useEffect(() => {
    const shortcut = (event: KeyboardEvent) => {
      if (
        event.defaultPrevented ||
        event.isComposing ||
        event.shiftKey ||
        event.altKey ||
        !(event.ctrlKey || event.metaKey) ||
        event.key.toLowerCase() !== 'k' ||
        !container.current
      )
        return;
      event.preventDefault();
      container.current.open = true;
      input.current?.focus();
    };
    const tickets = versions.current;
    window.addEventListener('keydown', shortcut);
    return () => {
      window.removeEventListener('keydown', shortcut);
      tickets.forEach((_, i) => tickets[i]++);
    };
  }, []);
  const includeNotes = notebook !== null;
  useEffect(() => {
    if (!includeNotes) return;
    const refresh = () => {
      const book = readNotes(scope);
      setNotebook(
        book.status === 'enabled'
          ? book.items.map((item, i) => ({
              ref: String(i + 1),
              text: [item.origin, item.text].filter(Boolean).join('\n'),
              unreadable: false,
            }))
          : 'noNotes',
      );
    };
    refresh();
    window.addEventListener('storage', refresh);
    window.addEventListener('nex-notes-updated', refresh);
    return () => {
      window.removeEventListener('storage', refresh);
      window.removeEventListener('nex-notes-updated', refresh);
    };
  }, [scope, includeNotes]);
  async function toggleProjects(enabled: boolean) {
    const ticket = ++versions.current[2];
    setProjects(enabled ? 'loading' : null);
    if (!enabled) return;
    try {
      const data = await nexProjectChoices();
      if (ticket === versions.current[2])
        setProjects(
          data
            .filter((p) => typeof p.name === 'string' && typeof p.id === 'string')
            .map((p) => ({ ref: p.id, text: p.name, unreadable: false })),
        );
    } catch {
      if (ticket === versions.current[2]) setProjects('unavailable');
    }
  }
  function reset() {
    setEpoch((n) => n + 1);
    versions.current.forEach((_, i) => versions.current[i]++);
    setQuery('');
    setSlots([null, null]);
    setNotebook(null);
    setProjects(null);
  }
  async function choose(index: number, file?: File) {
    const ticket = ++versions.current[index];
    const update = (slot: Slot) => {
      if (versions.current[index] === ticket)
        setSlots((prev) => prev.map((item, i) => (i === index ? slot : item)));
    };
    if (!file) {
      update(null);
      return;
    }
    update({ error: 'loading' });
    try {
      const parsed = await readNexDocument(file);
      update({ file: parsed, date: file.lastModified, version: ticket });
    } catch (error) {
      const code = error instanceof NexDocumentError ? error.code : 'invalid';
      update({
        error:
          code === 'limit' || code === 'size' ? 'limit' : code === 'empty' ? 'empty' : 'invalid',
      });
    }
  }
  const matches = slots.map((slot) =>
    slot && 'file' in slot ? matchingEntries(slot.file.entries, query) : [],
  );
  const difference = comparisonIndex(matches[0], matches[1]);
  const fmt = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium' });
  return (
    <details
      ref={container}
      className={styles.updateRow + ' ' + notes.notes}
      data-nex-sources
      data-feature-tour-scope="nex-local-sources"
      data-tour="nex-local-sources"
      onToggle={(event) => {
        if (!event.currentTarget.open) reset();
        else event.currentTarget.scrollIntoView?.({ block: 'start' });
      }}
    >
      <summary className={styles.updateTitle}>{t('title')}</summary>
      <div className={styles.group}>
        <p className={styles.cardMeta}>{t('hint')}</p>
        <label className={notes.field}>
          {t('search')}
          <input
            ref={input}
            type="search"
            autoComplete="off"
            spellCheck={false}
            maxLength={150}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </label>
        <label className={notes.item}>
          <input
            type="checkbox"
            data-source-notes
            checked={includeNotes}
            onChange={(e) => setNotebook(e.target.checked ? [] : null)}
          />
          {t('notes')}
        </label>
        <label className={notes.item}>
          <input
            type="checkbox"
            data-source-projects
            checked={projects !== null}
            onChange={(e) => void toggleProjects(e.target.checked)}
          />
          {t('projects')}
        </label>
        <p className={styles.cardMeta}>{t('formats')}</p>
        {slots.map((slot, i) => (
          <div key={i} className={styles.group}>
            <label className={notes.field}>
              {t('file', { slot: i + 1 })}
              <input
                type="file"
                accept=".txt,.csv,.pdf"
                disabled={slot !== null && 'error' in slot && slot.error === 'loading'}
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  e.target.value = '';
                  if (file) void choose(i, file);
                }}
              />
            </label>
            {!slot && (
              <NexResearchPicker
                key={JSON.stringify([epoch, pinned])}
                projectId={pinned}
                onPage={({ project, title, url, text, truncated, date }) => {
                  const version = ++versions.current[i];
                  const file: NexDocument = {
                    kind: 'txt',
                    name: title || url,
                    totals: [],
                    entries: text
                      .split(/\r?\n/)
                      .map((text, n) => ({ ref: 'L' + (n + 1), text, unreadable: false })),
                  };
                  setSlots((previous) =>
                    previous.some((s) => s && 'file' in s && s.page && s.page.project !== project)
                      ? previous
                      : previous.map((item, j) =>
                          i === j
                            ? { file, date, version, page: { project, url, truncated } }
                            : item,
                        ),
                  );
                }}
              />
            )}
            {slot && (
              <>
                <span role="status">
                  {'error' in slot ? t(slot.error) : <bdi>{slot.file.name}</bdi>}
                </span>
                <button
                  type="button"
                  data-source-remove={i}
                  className={styles.secondaryBtn}
                  onClick={() => void choose(i)}
                >
                  {t('remove')}
                </button>
              </>
            )}
          </div>
        ))}
        <button
          type="button"
          data-source-clear
          className={styles.secondaryBtn}
          onClick={() => {
            reset();
            if (container.current) {
              container.current.open = false;
              container.current.querySelector('summary')?.focus();
            }
          }}
        >
          {t('clear')}
        </button>
        {slots.every((slot) => slot && 'file' in slot) && (
          <output data-source-comparison>
            {t(compareSources(matches[0], matches[1]))} {t('partial')}
            {slots.map((slot, i) => {
              if (!slot || !('file' in slot)) return null;
              const entry = matches[i][difference];
              return (
                <span key={i}>
                  <br />
                  <bdi>
                    <strong>{slot.file.name}</strong>
                  </bdi>{' '}
                  ·{' '}
                  {entry ? (
                    <bdi>
                      {entry.ref} · {sourceExcerpt(entry.text, query)}
                    </bdi>
                  ) : (
                    t('missing')
                  )}
                </span>
              );
            })}
          </output>
        )}
        <p className={styles.cardMeta}>{t('links')}</p>
        {slots.map(
          (slot, i) =>
            slot &&
            'file' in slot && (
              <div key={i} data-source-file={i}>
                <span className={styles.cardMeta}>
                  {slot.page ? (
                    <>
                      <bdi>{slot.page.url}</bdi> ·{' '}
                      {t('captured', {
                        date: new Intl.DateTimeFormat(i18n.language, {
                          dateStyle: 'medium',
                          timeStyle: 'short',
                        }).format(slot.date),
                      })}{' '}
                      {slot.page.truncated && t('partialPage')}
                    </>
                  ) : Number.isFinite(new Date(slot.date).getTime()) ? (
                    t('modified', { date: fmt.format(slot.date) })
                  ) : (
                    t('unknown')
                  )}
                </span>
                <NexSourceResults
                  key={JSON.stringify([slot.version, query])}
                  title={slot.file.name}
                  entries={matches[i]}
                  document={slot.file}
                  query={query}
                />
              </div>
            ),
        )}
        {typeof notebook === 'string' ? (
          <span role="status">{t(notebook)}</span>
        ) : (
          notebook && (
            <NexSourceResults
              key={'notes' + query}
              title={t('note')}
              entries={matchingEntries(notebook, query)}
              query={query}
            />
          )
        )}
        {typeof projects === 'string' ? (
          <span role="status">{t(projects)}</span>
        ) : (
          projects && (
            <NexSourceResults
              key={'projects' + query}
              title={t('project')}
              entries={matchingEntries(projects, query)}
              query={query}
            />
          )
        )}
      </div>
    </details>
  );
}
