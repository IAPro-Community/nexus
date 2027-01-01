import React, { useEffect, useRef, useState } from 'react';
import { ArrowLeft, MessageSquarePlus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, ConfirmDialog, InlineAlert, SearchInput, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { NEW_CONVERSATION } from '../../shared/chatLink';
import { nexus, NexusAPIError, type SearchDirectory } from '../../nexus/api';
import type { ProviderAccount } from '../../types';
import { accountGlances } from '../usage/accountGlance';
import { FeatureTour } from '../work/FeatureTour';
import { useSessionRole } from '../../shared/useSessionRole';
import { lastViewedChat, rememberViewedChat } from './chatLastViewed';
import { keepUnsentText, unsentText } from './chatUnsent';
import { ChatThread, type ProviderChoice } from './ChatThread';
import type { ChatAccountOption } from './ChatControlsBar';
import { ChatThreadRow } from './ChatThreadRow';
import { useChatSearch } from './useChatSearch';
import { useChatSessions } from './useChatSessions';
import styles from './ChatSurface.module.scss';

export type ChatSurfaceProps = {
  projectId: string;
  /** Conversation of the address: a link, a search result or a new one. */
  sessionId?: string;
  /** The address follows the open conversation, so reloading returns to it. */
  onSession?: (sessionId: string) => void;
  /** Conversations of every project, for the search that finds nothing here. */
  conversations?: SearchDirectory['conversations'];
  onOpenElsewhere?: (projectId: string, sessionId: string, draft?: string) => void;
  /** Where a new conversation can start. */
  projects?: { id: string; name: string }[];
  /** Text already written for the new conversation of the address. */
  draft?: string;
};

const ELSEWHERE = 8;

/** `key` survives the moment a new conversation gets its id on the server. */
type OpenThread = { key: string; sessionId: string; draft?: string };

/**
 * Durable project chat. Conversations and turns live in the Nexus store; each
 * message runs one turn of an agent CLI, and only what it answered is shown.
 */
export const ChatSurface: React.FC<ChatSurfaceProps> = ({
  projectId,
  sessionId: linked = '',
  onSession,
  conversations = [],
  onOpenElsewhere,
  projects = [],
  draft = '',
}) => {
  const { t } = useTranslation();
  const { sessions, error, refresh, add, replace, drop, hasOlder, showOlder } =
    useChatSessions(projectId);
  const [thread, setThread] = useState<OpenThread | null>(null);
  const [listOpen, setListOpen] = useState(false);
  const [query, setQuery] = useState('');
  const needle = query.trim().toLowerCase();
  const search = useChatSearch(projectId, needle);
  const [deleting, setDeleting] = useState('');
  const [notFound, setNotFound] = useState('');
  const [providers, setProviders] = useState<ProviderChoice[]>([]);
  const [accounts, setAccounts] = useState<ChatAccountOption[]>([]);
  const drafts = useRef(0);
  const readOnly = useSessionRole() === 'viewer';

  useEffect(() => {
    let current = true;
    nexus
      .listProviderInstallations()
      .then((list) => {
        if (!current) return;
        setProviders(
          asArray<Awaited<ReturnType<typeof nexus.listProviderInstallations>>[number]>(list)
            .filter(({ installed }) => installed)
            .map(({ id, display_name }) => ({ value: id, label: display_name || id })),
        );
      })
      // Without the names the automatic choice still works.
      .catch(() => undefined);
    nexus
      .listResources?.()
      .then((res) => {
        if (!current) return;
        const glances = accountGlances(asArray<ProviderAccount>(res?.accounts), Date.now());
        setAccounts(
          asArray<Record<string, unknown>>(res?.accounts)
            .filter((item) => typeof item.provider === 'string' && typeof item.profile === 'string')
            .map((item) => ({
              provider: String(item.provider),
              profile: String(item.profile),
              label:
                typeof item.display_name === 'string' && item.display_name
                  ? item.display_name
                  : `${String(item.provider)} · ${String(item.profile)}`,
              quota: glances.find(
                (glance) => glance.provider === item.provider && glance.profile === item.profile,
              ),
            })),
        );
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, []);

  // The list holds the most recent ones; a link may lead to an older one.
  const startsNew = linked === NEW_CONVERSATION;
  const missing = Boolean(
    linked &&
    !startsNew &&
    sessions &&
    !sessions.some(({ id }) => id === linked) &&
    linked !== notFound,
  );
  useEffect(() => {
    if (!missing) return;
    let current = true;
    nexus.getWorkspaceChatSession(projectId, linked).then(
      (session) => current && add(session),
      () => {
        if (!current) return;
        setNotFound(linked);
        toast.error(t('workspaceChat.linkNotFound'));
      },
    );
    return () => {
      current = false;
    };
  }, [add, linked, missing, projectId, t]);

  // Opens on the conversation being answered, or on the most recent one.
  useEffect(() => {
    if (!sessions || thread || missing || startsNew) return;
    const viewed = lastViewedChat(projectId);
    const first =
      sessions.find((session) => session.id === linked) ??
      sessions.find((session) => session.active_run) ??
      sessions.find((session) => session.id === viewed) ??
      sessions[0];
    setThread(first ? { key: first.id, sessionId: first.id } : { key: 'new', sessionId: '' });
  }, [linked, missing, projectId, sessions, startsNew, thread]);

  const shownId = thread?.sessionId;
  useEffect(() => {
    if (shownId) rememberViewedChat(projectId, shownId);
  }, [projectId, shownId]);

  // A link followed while the chat is open. The answered one is not repeated:
  // the person may already have moved on to another conversation.
  const followed = useRef(linked);
  useEffect(() => {
    if (!linked || startsNew || linked === followed.current) return;
    if (!sessions?.some((session) => session.id === linked)) return;
    followed.current = linked;
    setThread({ key: linked, sessionId: linked });
    setListOpen(false);
  }, [linked, sessions, startsNew]);

  const show = (next: OpenThread) => {
    followed.current = next.sessionId;
    setThread(next);
    setListOpen(false);
    onSession?.(next.sessionId);
  };
  const startNew = (text = '') => {
    drafts.current += 1;
    show({ key: `new-${drafts.current}`, sessionId: '', draft: text });
  };
  // Asked for by the address, once: opening it then leaves the plain chat there.
  const asked = useRef(false);
  const ready = sessions !== null;
  useEffect(() => {
    if (!startsNew) asked.current = false;
    else if (ready && !asked.current) {
      asked.current = true;
      startNew(draft);
    }
  });
  const change = async (work: Promise<unknown>) => {
    try {
      await work;
    } catch (cause) {
      toast.error(cause instanceof Error ? cause.message : String(cause));
    }
    await refresh();
  };
  const remove = async (id: string) => {
    await change(
      nexus.deleteWorkspaceChatSession(projectId, id).then(
        () => {
          drop(id);
          search.patch(id);
          setThread((open) => (open?.sessionId === id ? null : open));
        },
        (cause: unknown) => {
          const conflict = cause instanceof NexusAPIError && cause.status === 409;
          throw conflict ? new Error(t('workspaceChat.deleteUnconfirmed')) : cause;
        },
      ),
    );
  };

  if (!sessions || !thread) {
    return (
      <div className={styles.waiting}>
        {error ? (
          <InlineAlert tone="danger" title={t('workspaceChat.loadFailed')}>
            {error}{' '}
            <Button size="sm" onClick={() => void refresh()}>
              {t('common.retry')}
            </Button>
          </InlineAlert>
        ) : (
          <Spinner label={t('workspaceChat.loading')} />
        )}
      </div>
    );
  }

  const titled = sessions.filter(({ title }) =>
    (title || t('workspaceChat.untitled')).toLowerCase().includes(needle),
  );
  // After the titles, the conversations that only say the words inside.
  const visible = [
    ...titled,
    ...search.matches.filter(({ id }) => !titled.some((session) => session.id === id)),
  ];
  const snippets = new Map(search.matches.map(({ id, snippet }) => [id, snippet]));
  const elsewhere = needle
    ? conversations
        .filter(
          (entry) =>
            entry.project_id !== projectId &&
            `${entry.title} ${entry.project_name}`.toLowerCase().includes(needle),
        )
        .slice(0, ELSEWHERE)
    : [];
  const current = sessions.find(({ id }) => id === thread.sessionId);
  const unsentKey = `${projectId}:${thread.sessionId || 'new'}`;

  return (
    <div className={styles.surface} data-workspace-chat="v1" data-feature-tour-scope="chat">
      <h1 className="nx-sr-only">{t('nav.chat')}</h1>
      <div className={styles.layout} data-view={listOpen ? 'list' : 'thread'}>
        <aside className={styles.rail} aria-label={t('workspaceChat.threads')}>
          {readOnly ? null : (
            <Button tone="brand" onClick={() => startNew()}>
              <MessageSquarePlus size={15} aria-hidden="true" /> {t('workspaceChat.newThread')}
            </Button>
          )}
          {sessions.length > 0 ? (
            <div data-tour="chat-search">
              <SearchInput
                value={query}
                onChange={setQuery}
                placeholder={t('workspaceChat.searchPlaceholder')}
              />
            </div>
          ) : null}
          {visible.length > 0 ? (
            <ul className={styles.list}>
              {visible.map((session) => (
                <ChatThreadRow
                  key={session.id}
                  session={session}
                  note={snippets.get(session.id)}
                  current={session.id === thread.sessionId}
                  onOpen={() => {
                    if (session.id === thread.sessionId) return setListOpen(false);
                    // Found inside and older than the list: it has to be in it to open.
                    if (!sessions.some(({ id }) => id === session.id)) add(session);
                    show({ key: session.id, sessionId: session.id });
                  }}
                  onRename={(title) =>
                    void change(
                      nexus
                        .renameWorkspaceChatSession(projectId, session.id, title)
                        .then(() => search.patch(session.id, title)),
                    )
                  }
                  onDelete={() => setDeleting(session.id)}
                  readOnly={readOnly}
                />
              ))}
            </ul>
          ) : (
            <p className={styles.note}>
              {t(
                search.searching
                  ? 'workspaceChat.searching'
                  : sessions.length
                    ? 'workspaceChat.noMatch'
                    : 'workspaceChat.emptyDescription',
              )}
            </p>
          )}
          {hasOlder && !needle ? (
            <Button size="sm" onClick={showOlder}>
              {t('workspaceChat.showOlder')}
            </Button>
          ) : null}
          {elsewhere.length > 0 && onOpenElsewhere ? (
            <section className={styles.elsewhere} aria-labelledby="nx-chat-elsewhere">
              <h2 id="nx-chat-elsewhere">{t('workspaceChat.elsewhere')}</h2>
              <ul>
                {elsewhere.map((entry) => (
                  <li key={entry.id}>
                    <button
                      type="button"
                      onClick={() => onOpenElsewhere(entry.project_id, entry.id)}
                    >
                      <strong>{entry.title || t('workspaceChat.untitled')}</strong>
                      <small>{entry.project_name}</small>
                    </button>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
          {error ? (
            <p className={styles.note} role="alert">
              {t('workspaceChat.listStale')}
            </p>
          ) : null}
          <FeatureTour projectId={projectId} surface="chat" />
        </aside>
        <div className={styles.main}>
          <div className={styles.phoneBar}>
            <Button onClick={() => setListOpen(true)}>
              <ArrowLeft size={15} aria-hidden="true" /> {t('workspaceChat.showThreads')}
            </Button>
            <strong>{current?.title || t('workspaceChat.newThread')}</strong>
            {current && !readOnly ? (
              <Button
                className={styles.phoneNew}
                tone="brand"
                size="sm"
                aria-label={t('workspaceChat.newThread')}
                data-tour="chat-phone-new"
                onClick={() => startNew()}
              >
                <MessageSquarePlus size={16} aria-hidden="true" />
                <span className={styles.phoneNewLabel}>{t('workspaceChat.newShort')}</span>
              </Button>
            ) : null}
          </div>
          <ChatThread
            key={thread.key}
            projectId={projectId}
            session={current}
            providers={providers}
            accounts={accounts}
            initialText={thread.draft || unsentText(unsentKey)}
            onDraft={(text) => keepUnsentText(unsentKey, text)}
            projects={projects}
            onProject={
              onOpenElsewhere && ((target, text) => onOpenElsewhere(target, NEW_CONVERSATION, text))
            }
            onCreated={(session) => {
              add(session);
              followed.current = session.id;
              onSession?.(session.id);
              setThread((open) =>
                open?.key === thread.key ? { ...open, sessionId: session.id } : open,
              );
            }}
            onSessionUpdated={replace}
            onChanged={() => void refresh()}
          />
        </div>
      </div>
      <ConfirmDialog
        open={deleting !== ''}
        title={t('workspaceChat.deleteThread')}
        description={t('workspaceChat.deleteConfirm')}
        confirmLabel={t('workspaceChat.deleteThread')}
        onConfirm={() => {
          setDeleting('');
          void remove(deleting);
        }}
        onCancel={() => setDeleting('')}
      />
    </div>
  );
};
