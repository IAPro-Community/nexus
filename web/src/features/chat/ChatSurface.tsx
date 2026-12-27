import React, { useEffect, useRef, useState } from 'react';
import { ArrowLeft, MessageSquarePlus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, ConfirmDialog, InlineAlert, SearchInput, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus, NexusAPIError } from '../../nexus/api';
import { FeatureTour } from '../work/FeatureTour';
import { ChatThread, type ProviderChoice } from './ChatThread';
import type { ChatAccountOption } from './ChatControlsBar';
import { ChatThreadRow } from './ChatThreadRow';
import { useChatSessions } from './useChatSessions';
import styles from './ChatSurface.module.scss';

export type ChatSurfaceProps = { projectId: string };

/** `key` survives the moment a new conversation gets its id on the server. */
type OpenThread = { key: string; sessionId: string };

/**
 * Durable project chat. Conversations and turns live in the Nexus store; each
 * message runs one turn of an agent CLI, and only what it answered is shown.
 */
export const ChatSurface: React.FC<ChatSurfaceProps> = ({ projectId }) => {
  const { t } = useTranslation();
  const { sessions, error, refresh, add, replace, drop } = useChatSessions(projectId);
  const [thread, setThread] = useState<OpenThread | null>(null);
  const [listOpen, setListOpen] = useState(false);
  const [query, setQuery] = useState('');
  const [deleting, setDeleting] = useState('');
  const [providers, setProviders] = useState<ProviderChoice[]>([]);
  const [accounts, setAccounts] = useState<ChatAccountOption[]>([]);
  const drafts = useRef(0);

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
              availability: typeof item.availability === 'string' ? item.availability : undefined,
            })),
        );
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, []);

  // Opens on the conversation being answered, or on the most recent one.
  useEffect(() => {
    if (!sessions || thread) return;
    const first = sessions.find((session) => session.active_run) ?? sessions[0];
    setThread(first ? { key: first.id, sessionId: first.id } : { key: 'new', sessionId: '' });
  }, [sessions, thread]);

  const show = (next: OpenThread) => {
    setThread(next);
    setListOpen(false);
  };
  const startNew = () => {
    drafts.current += 1;
    show({ key: `new-${drafts.current}`, sessionId: '' });
  };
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

  const needle = query.trim().toLowerCase();
  const visible = sessions.filter(({ title }) =>
    (title || t('workspaceChat.untitled')).toLowerCase().includes(needle),
  );
  const current = sessions.find(({ id }) => id === thread.sessionId);

  return (
    <div className={styles.surface} data-workspace-chat="v1" data-feature-tour-scope="chat">
      <h1 className="nx-sr-only">{t('nav.chat')}</h1>
      <div className={styles.layout} data-view={listOpen ? 'list' : 'thread'}>
        <aside className={styles.rail} aria-label={t('workspaceChat.threads')}>
          <Button tone="brand" onClick={startNew}>
            <MessageSquarePlus size={15} aria-hidden="true" /> {t('workspaceChat.newThread')}
          </Button>
          {sessions.length > 0 ? (
            <SearchInput
              value={query}
              onChange={setQuery}
              placeholder={t('workspaceChat.searchPlaceholder')}
            />
          ) : null}
          {visible.length > 0 ? (
            <ul className={styles.list}>
              {visible.map((session) => (
                <ChatThreadRow
                  key={session.id}
                  session={session}
                  current={session.id === thread.sessionId}
                  onOpen={() =>
                    session.id === thread.sessionId
                      ? setListOpen(false)
                      : show({ key: session.id, sessionId: session.id })
                  }
                  onRename={(title) =>
                    void change(nexus.renameWorkspaceChatSession(projectId, session.id, title))
                  }
                  onDelete={() => setDeleting(session.id)}
                />
              ))}
            </ul>
          ) : (
            <p className={styles.note}>
              {t(sessions.length ? 'workspaceChat.noMatch' : 'workspaceChat.emptyDescription')}
            </p>
          )}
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
          </div>
          <ChatThread
            key={thread.key}
            projectId={projectId}
            session={current}
            providers={providers}
            accounts={accounts}
            onCreated={(session) => {
              add(session);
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
