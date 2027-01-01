import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexus } from '../../nexus/api';
import type { ComposerSessionView } from '../../types';
import { useNexusAttachments, useNexusConversationRuntime } from '../conversation';
import { mapNetworkError } from './composerBootstrapStream';
import { readComposerDraft, saveComposerDraft } from './composerDraft';
import type { useComposerSession } from './useComposerSession';

/** The message field of an open plan: sending, images and stopping. */
export function useComposerThread(
  view: ComposerSessionView,
  composer: ReturnType<typeof useComposerSession>,
) {
  const { t } = useTranslation();
  const [uploading, setUploading] = useState(false);
  const abort = useRef<AbortController | null>(null);
  const restore = useRef<(text: string) => void>(() => undefined);
  const { sendText, setError, cancelConversation, conversationRunning } = composer;
  const sessionId = view.session.id;

  const attachments = useNexusAttachments({
    sessionId,
    onInvalid: (reason, file) =>
      setError(
        t(
          reason === 'too_large'
            ? 'work.composer.imageTooLarge'
            : 'work.composer.imageNotSupported',
          { name: file.name },
        ),
      ),
  });

  const upload = async (signal: AbortSignal) => {
    const sent = [];
    for (const file of attachments.takeFiles()) {
      const created = await nexus.uploadComposerAttachment(sessionId, file, signal);
      sent.push({
        id: created.id,
        name: created.name,
        mimeType: created.mime_type,
        url: `/api/v1/attachments/${created.id}`,
        size: created.size,
      });
    }
    return sent;
  };

  const onSend = async ({ text }: { text: string }) => {
    abort.current?.abort();
    const controller = new AbortController();
    abort.current = controller;
    setUploading(true);
    let sent = false;
    try {
      const images = await upload(controller.signal);
      if (!controller.signal.aborted) {
        sent = await sendText(text, images.length ? images : undefined);
      }
    } catch (reason) {
      setError(mapNetworkError(reason, t));
    } finally {
      if (abort.current === controller) abort.current = null;
      setUploading(false);
    }
    // A message that did not go through returns to the field instead of being lost.
    if (sent) attachments.clear();
    else restore.current(text);
  };

  const running = conversationRunning || uploading;
  const runtime = useNexusConversationRuntime({
    events: composer.conversationEvents,
    isRunning: running,
    isDisabled: view.session.state === 'FINALIZED',
    onSend,
    onCancel: useCallback(() => {
      abort.current?.abort();
      cancelConversation();
    }, [cancelConversation]),
  });
  restore.current = (text) => {
    const field = runtime.thread.composer;
    if (!field.getState().text) field.setText(text);
  };

  // Put the unsent message back after a reload, then follow what is typed.
  useEffect(() => {
    const field = runtime.thread.composer;
    const { message } = readComposerDraft(sessionId);
    if (message && !field.getState().text) field.setText(message);
    return field.subscribe(() => saveComposerDraft(sessionId, { message: field.getState().text }));
  }, [runtime, sessionId]);

  return useMemo(() => ({ runtime, attachments, running }), [runtime, attachments, running]);
}
