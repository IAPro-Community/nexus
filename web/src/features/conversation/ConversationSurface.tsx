import React, { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  AssistantRuntimeProvider,
  ComposerPrimitive,
  MessagePrimitive,
  ThreadPrimitive,
  useAuiState,
  type AssistantRuntime,
} from '@assistant-ui/react';
import { Paperclip, Send, Square, X } from 'lucide-react';
import { Button, ContextDrawer, IconButton, Spinner } from '../../design-system';
import { AgentActivity } from './AgentActivity';
import { AssistantMarkdown } from './assistantMarkdown';
import { ToolCard } from './ToolCard';
import { asActivityPayload, asToolPayload } from './nexusConversationMapper';
import type { NexusAttachment } from './types';
import { isAllowedImageMime } from './types';
import styles from './ConversationSurface.module.scss';

export type ConversationInspectorVariant = 'split' | 'drawer' | 'responsive';

/** Extra content under a message of the person, by message id. */
type MessageExtra = (messageId: string) => React.ReactNode;
const MessageExtraContext = createContext<MessageExtra | undefined>(undefined);

export type ConversationSurfaceProps = {
  runtime: AssistantRuntime;
  emptyLabel?: string;
  inspector?: React.ReactNode;
  inspectorOpen?: boolean;
  onToggleInspector?: () => void;
  hideInspectorChrome?: boolean;
  inspectorVariant?: ConversationInspectorVariant;
  inspectorTitle?: string;
  pendingAttachments?: NexusAttachment[];
  onAddFiles?: (files: File[]) => void;
  /** Picker filter of an owner that validates the files itself. Default: images only. */
  acceptedFiles?: string;
  /** Sits right above the message field, such as the files to send. */
  composerTop?: React.ReactNode;
  messageExtra?: MessageExtra;
  onRemoveAttachment?: (id: string) => void;
  header?: React.ReactNode;
  footer?: React.ReactNode;
  threadEnd?: React.ReactNode;
  threadEndFocusRequest?: number;
  composerLeading?: React.ReactNode;
  composerTrailing?: React.ReactNode;
  error?: string;
  loading?: boolean;
  /** `plain`: no avatars, the person's messages on the right, tools under the text. */
  variant?: 'plain';
  /** Shown in place of the messages, which stay one switch away. */
  document?: React.ReactNode;
  documentLabel?: string;
  placeholder?: string;
  /** Hides the message field: there is nothing left to answer here. */
  readOnly?: boolean;
  /** Draws the messages as a card, with the details column beside it. */
  framed?: boolean;
};

function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(() =>
    typeof window === 'undefined' ? false : window.matchMedia(query).matches,
  );
  useEffect(() => {
    const media = window.matchMedia(query);
    const onChange = () => setMatches(media.matches);
    onChange();
    media.addEventListener('change', onChange);
    return () => media.removeEventListener('change', onChange);
  }, [query]);
  return matches;
}

/**
 * Central conversational layout. Domain-agnostic — Composer/Work inject inspector slots.
 */
export const ConversationSurface: React.FC<ConversationSurfaceProps> = ({
  runtime,
  emptyLabel,
  inspector,
  inspectorOpen = true,
  onToggleInspector,
  hideInspectorChrome = false,
  inspectorVariant = 'responsive',
  inspectorTitle,
  pendingAttachments = [],
  onAddFiles,
  acceptedFiles,
  composerTop,
  messageExtra,
  onRemoveAttachment,
  header,
  footer,
  threadEnd,
  threadEndFocusRequest = 0,
  composerLeading,
  composerTrailing,
  error,
  loading,
  variant,
  document: documentView,
  documentLabel,
  placeholder,
  readOnly = false,
  framed = false,
}) => {
  const { t } = useTranslation();
  const fileRef = useRef<HTMLInputElement>(null);
  const threadEndRef = useRef<HTMLDivElement>(null);
  const [dragging, setDragging] = useState(false);
  const compactViewport = useMediaQuery('(max-width: 767px)');
  const useDrawer =
    Boolean(inspector) &&
    (inspectorVariant === 'drawer' || (inspectorVariant === 'responsive' && compactViewport));

  const acceptFiles = useCallback(
    (list: FileList | File[] | null) => {
      if (!onAddFiles || !list) return;
      const files = Array.from(list).filter((f) => acceptedFiles || isAllowedImageMime(f.type));
      if (files.length) onAddFiles(files);
    },
    [acceptedFiles, onAddFiles],
  );

  const attachLabel = acceptedFiles
    ? t('conversation.attachFile')
    : t('conversation.attachImage', 'Attach image');
  const placeholderText = placeholder || t('conversation.placeholder', 'Write a message…');
  const inspectorLabel = inspectorTitle || t('conversation.inspector', 'Details');

  useEffect(() => {
    if (!threadEndFocusRequest) return;
    threadEndRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    const focusable = threadEndRef.current?.querySelector<HTMLElement>(
      'button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])',
    );
    focusable?.focus({ preventScroll: true });
  }, [threadEndFocusRequest]);

  const question = threadEnd ? (
    <div ref={threadEndRef} className={styles.threadEnd} tabIndex={-1}>
      {threadEnd}
    </div>
  ) : null;

  return (
    <AssistantRuntimeProvider runtime={runtime}>
      <div
        className={styles.shell}
        data-variant={variant}
        data-framed={framed || undefined}
        data-inspector={!inspector ? 'none' : inspectorOpen && !useDrawer ? 'open' : 'closed'}
        onDragOver={(e) => {
          if (!onAddFiles) return;
          e.preventDefault();
          setDragging(true);
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(e) => {
          if (!onAddFiles) return;
          e.preventDefault();
          setDragging(false);
          acceptFiles(e.dataTransfer.files);
        }}
      >
        <div className={styles.main}>
          {header}
          {loading ? (
            <div className={styles.loading}>
              <Spinner label={t('common.loading', 'Loading…')} />
            </div>
          ) : null}
          <ThreadPrimitive.Root className={styles.threadRoot}>
            {documentView ? (
              <div
                className={styles.document}
                role="region"
                aria-label={documentLabel}
                tabIndex={0}
              >
                {question}
                {documentView}
              </div>
            ) : (
              <ThreadPrimitive.Viewport className={styles.viewport} autoScroll>
                <ThreadPrimitive.Empty>
                  <p className={styles.empty}>
                    {emptyLabel || t('conversation.empty', 'Start the conversation.')}
                  </p>
                </ThreadPrimitive.Empty>
                <MessageExtraContext.Provider value={messageExtra}>
                  <ThreadPrimitive.Messages
                    components={{
                      UserMessage: UserMessage,
                      AssistantMessage: AssistantMessage,
                      SystemMessage: SystemMessage,
                    }}
                  />
                </MessageExtraContext.Provider>
              </ThreadPrimitive.Viewport>
            )}

            {documentView ? null : question}

            {error ? (
              <div className={styles.error} role="alert" aria-live="assertive">
                {error}
              </div>
            ) : null}

            {pendingAttachments.length > 0 ? (
              <ul
                className={styles.pendingList}
                aria-label={t('conversation.attachments', 'Attachments')}
              >
                {pendingAttachments.map((att) => (
                  <li key={att.id} className={styles.pendingItem}>
                    {att.previewUrl ? (
                      <img src={att.previewUrl} alt={att.name} className={styles.pendingThumb} />
                    ) : (
                      <span>{att.name}</span>
                    )}
                    {onRemoveAttachment ? (
                      <IconButton
                        label={t('conversation.removeAttachment', 'Remove attachment')}
                        onClick={() => onRemoveAttachment(att.id)}
                      >
                        <X size={14} />
                      </IconButton>
                    ) : null}
                  </li>
                ))}
              </ul>
            ) : null}

            {composerTop}

            {readOnly ? null : (
              <div className={styles.composerDock}>
                <ComposerPrimitive.Root
                  className={`${styles.composer} ${dragging ? styles.dragging : ''}`.trim()}
                >
                  <div className={styles.composerTools}>
                    {onAddFiles ? (
                      <>
                        <input
                          ref={fileRef}
                          type="file"
                          accept={acceptedFiles || 'image/png,image/jpeg,image/webp'}
                          multiple
                          className={styles.fileInput}
                          aria-label={attachLabel}
                          tabIndex={-1}
                          onChange={(e) => {
                            acceptFiles(e.target.files);
                            e.target.value = '';
                          }}
                        />
                        <IconButton
                          label={attachLabel}
                          data-attach
                          onClick={() => fileRef.current?.click()}
                        >
                          <Paperclip size={16} />
                        </IconButton>
                      </>
                    ) : null}
                    {composerLeading}
                  </div>
                  <ComposerPrimitive.Input
                    className={styles.input}
                    rows={1}
                    aria-label={placeholderText}
                    placeholder={placeholderText}
                    submitOnEnter
                    onPaste={(e) => {
                      if (!onAddFiles) return;
                      const files = Array.from(e.clipboardData.files).filter(
                        (f) => acceptedFiles || isAllowedImageMime(f.type),
                      );
                      if (files.length) {
                        e.preventDefault();
                        onAddFiles(files);
                      }
                    }}
                  />
                  <div className={styles.composerActions}>
                    {composerTrailing}
                    <ComposerPrimitive.Cancel asChild>
                      <Button tone="ghost" size="sm" className={styles.cancelBtn}>
                        <Square size={14} /> {t('conversation.stop', 'Stop')}
                      </Button>
                    </ComposerPrimitive.Cancel>
                    <ComposerPrimitive.Send asChild>
                      <IconButton label={t('conversation.send', 'Send')} tone="brand">
                        <Send size={16} />
                      </IconButton>
                    </ComposerPrimitive.Send>
                  </div>
                </ComposerPrimitive.Root>
              </div>
            )}
            {footer}
          </ThreadPrimitive.Root>
        </div>

        {inspector && !useDrawer ? (
          <aside className={styles.inspector} aria-label={inspectorLabel}>
            {!hideInspectorChrome && onToggleInspector ? (
              <div className={styles.inspectorToggle}>
                <Button size="sm" onClick={onToggleInspector}>
                  {inspectorOpen
                    ? t('conversation.hideDetails', 'Hide details')
                    : t('conversation.showDetails', 'Show details')}
                </Button>
              </div>
            ) : null}
            {inspectorOpen ? <div className={styles.inspectorBody}>{inspector}</div> : null}
          </aside>
        ) : null}

        {inspector && useDrawer ? (
          <ContextDrawer
            open={inspectorOpen}
            onClose={() => onToggleInspector?.()}
            title={inspectorLabel}
            width="min(100vw, 26.5rem)"
          >
            {inspector}
          </ContextDrawer>
        ) : null}
      </div>
    </AssistantRuntimeProvider>
  );
};

const UserMessage: React.FC = () => {
  const extra = useContext(MessageExtraContext);
  const id = useAuiState((state) => state.message.id);
  return (
    <MessagePrimitive.Root className={`${styles.message} ${styles.user}`}>
      <span className={`${styles.avatar} ${styles.avatarUser}`} aria-hidden>
        U
      </span>
      <div className={styles.bubble}>
        <MessagePrimitive.Content />
        {extra?.(id)}
      </div>
    </MessagePrimitive.Root>
  );
};

const SystemMessage: React.FC = () => (
  <MessagePrimitive.Root className={`${styles.message} ${styles.system}`}>
    <MessagePrimitive.Content />
  </MessagePrimitive.Root>
);

const AssistantMessage: React.FC = () => (
  <MessagePrimitive.Root className={`${styles.message} ${styles.assistant}`}>
    <span className={`${styles.avatar} ${styles.avatarAssistant}`} aria-hidden>
      N
    </span>
    <div className={styles.assistantBody}>
      <MessagePrimitive.Content
        components={{
          Text: ({ text }) => <AssistantMarkdown text={text} className={styles.textPart} />,
          Image: ({ image }) => <img src={image} alt="" className={styles.imagePart} />,
          tools: {
            Fallback: ({ toolName, result, status }) => (
              <ToolCard
                tool={{
                  toolName,
                  status:
                    status?.type === 'running'
                      ? 'running'
                      : status?.type === 'incomplete'
                        ? 'failure'
                        : 'success',
                  summary: typeof result === 'string' ? result : undefined,
                  detail: typeof result === 'string' ? undefined : JSON.stringify(result, null, 2),
                }}
              />
            ),
          },
          data: {
            by_name: {
              'nexus.activity': ({ data }) => renderActivityIfPresent(data),
              'nexus.artifact': ({ data }) => (
                <pre className={styles.structuredPart}>{JSON.stringify(data, null, 2)}</pre>
              ),
            },
            Fallback: ({ data, name }) => (
              <pre className={styles.structuredPart}>
                {name}: {JSON.stringify(data)}
              </pre>
            ),
          },
        }}
      />
    </div>
  </MessagePrimitive.Root>
);

export function renderActivityIfPresent(payload: unknown): React.ReactNode {
  const activity = asActivityPayload(payload);
  if (!activity) return null;
  return <AgentActivity activity={activity} />;
}

export function renderToolIfPresent(payload: unknown): React.ReactNode {
  const tool = asToolPayload(payload);
  if (!tool) return null;
  return <ToolCard tool={tool} />;
}
