import { useCallback, useEffect, useRef, useState } from 'react';
import { nexus, type WorkspaceChatRunView } from '../../nexus/api';

const POLL_MS = 1500;
// The server stops a turn after 10 minutes; a little more lets it say so.
const GIVE_UP_MS = 11 * 60 * 1000;

const isOver = (run: WorkspaceChatRunView) =>
  run.status === 'COMPLETED' || run.status === 'FAILED' || run.status === 'CANCELLED';
const messageOf = (cause: unknown) => (cause instanceof Error ? cause.message : String(cause));

export type SendOptions = {
  provider: string;
  profile?: string;
  model?: string;
  mode: 'SAFE' | 'YOLO';
  viaMaestro?: boolean;
  /** Files of an earlier try, already with the server. */
  attachmentIds?: string[];
};

/**
 * One conversation, one turn at a time. The server owns the turn: leaving the
 * screen does not stop it, and a lost connection is not a failed answer.
 */
export function useChatRun({
  projectId,
  initialRun,
  ensureSession,
  prepareFiles,
  onAccepted,
  onDelivery,
  reload,
  onChanged,
}: {
  projectId: string;
  initialRun?: WorkspaceChatRunView;
  ensureSession: (text: string) => Promise<string>;
  /** Hands the files of this message to the server and returns their ids. */
  prepareFiles?: (sessionId: string) => Promise<string[]>;
  /** The server took the message: nothing of it needs to stay in the composer. */
  onAccepted?: (attachmentIds: string[]) => void;
  /** Whether the text reached the computer, told even after the screen is gone. */
  onDelivery?: (text: string, delivered: boolean) => void;
  reload: (sessionId: string) => Promise<void>;
  /** The list of conversations should be read again. */
  onChanged: () => void;
}) {
  const [run, setRun] = useState<WorkspaceChatRunView | null>(initialRun ?? null);
  const [busy, setBusy] = useState(Boolean(initialRun));
  const [cancelling, setCancelling] = useState(false);
  const [offline, setOffline] = useState(false);
  const [error, setError] = useState('');
  /** Text the server did not keep yet, so it never leaves the screen. */
  const [pending, setPending] = useState('');
  const [retryText, setRetryText] = useState('');
  /** The message never left this screen: there is no answer to wait for. */
  const [unsent, setUnsent] = useState(false);
  /** Null while no message was accepted: the files are still in the composer. */
  const retryFiles = useRef<string[] | null>(null);
  const alive = useRef(true);
  const busyRef = useRef(Boolean(initialRun));
  const request = useRef<{ text: string; key: string } | null>(null);
  const followed = useRef(new Set<string>());
  const callbacks = { ensureSession, prepareFiles, onAccepted, onDelivery, reload, onChanged };
  const latest = useRef(callbacks);
  latest.current = callbacks;

  const follow = useCallback(
    async (started: WorkspaceChatRunView, text: string) => {
      followed.current.add(started.id);
      const deadline = Date.now() + GIVE_UP_MS;
      let current = started;
      setRun(started);
      while (alive.current && !isOver(current)) {
        if (Date.now() > deadline) {
          setError('timeout');
          return;
        }
        await new Promise((resolve) => window.setTimeout(resolve, POLL_MS));
        if (!alive.current) return;
        try {
          current = await nexus.getWorkspaceChatRun(projectId, started.session_id, started.id);
          if (!alive.current) return;
          setOffline(false);
          setRun(current);
        } catch {
          // The turn goes on in the server; keep asking instead of calling it failed.
          if (alive.current) setOffline(true);
        }
      }
      if (!alive.current) return;
      if (current.status !== 'COMPLETED') setRetryText(text);
      await latest.current.reload(started.session_id);
      // The conversation now holds the message itself.
      if (alive.current) setPending('');
    },
    [projectId],
  );

  const finish = useCallback(() => {
    if (!alive.current) return;
    busyRef.current = false;
    setBusy(false);
    setRun(null);
    setCancelling(false);
    setOffline(false);
    latest.current.onChanged();
  }, []);

  // A turn accepted before this screen opened is followed from here on.
  const resumed = useRef(initialRun);
  useEffect(() => {
    alive.current = true;
    if (resumed.current) {
      void follow(resumed.current, '')
        .catch((cause: unknown) => alive.current && setError(messageOf(cause)))
        .finally(finish);
    }
    return () => {
      alive.current = false;
    };
  }, [follow, finish]);

  // A turn another device started while this conversation was open.
  useEffect(() => {
    if (!initialRun || followed.current.has(initialRun.id) || busyRef.current) return;
    busyRef.current = true;
    setBusy(true);
    void follow(initialRun, '')
      .catch((cause: unknown) => alive.current && setError(messageOf(cause)))
      .finally(finish);
  }, [initialRun, follow, finish]);

  const send = useCallback(
    async (text: string, options: SendOptions) => {
      const { provider, profile, model, mode, attachmentIds, viaMaestro } = options;
      if (busyRef.current) return;
      busyRef.current = true;
      setBusy(true);
      setError('');
      setRetryText('');
      setUnsent(false);
      setPending(text);
      let prepared = false;
      // Once the computer takes the message, nothing that fails afterwards may
      // offer to send it again: a second send would run it twice.
      let accepted = false;
      retryFiles.current = attachmentIds ?? null;
      try {
        const sessionId = await latest.current.ensureSession(text);
        const files = attachmentIds ?? (await latest.current.prepareFiles?.(sessionId)) ?? [];
        // The same key only for the same message: a lost answer must not run
        // twice, and another message must not receive the previous run.
        prepared = true;
        const content = JSON.stringify([text, files]);
        if (request.current?.text !== content) {
          request.current = { text: content, key: `msg_${crypto.randomUUID()}` };
        }
        const started = await nexus.startWorkspaceChatRun(
          projectId,
          sessionId,
          text,
          request.current.key,
          provider,
          undefined,
          mode,
          {
            preferProfile: profile ?? '',
            preferModel: model ?? '',
            attachmentIds: files,
            viaMaestro,
          },
        );
        accepted = true;
        latest.current.onDelivery?.(text, true);
        request.current = null;
        retryFiles.current = files;
        latest.current.onAccepted?.(files);
        // A failed reload must not stop following the run that did start.
        const reloaded = await latest.current.reload(sessionId).then(
          () => true,
          () => false,
        );
        if (!alive.current) return;
        if (reloaded) setPending('');
        latest.current.onChanged();
        await follow(started, text);
      } catch (cause) {
        if (!accepted) latest.current.onDelivery?.(text, false);
        if (!alive.current) return;
        // A 409 carries the turn already running here, started elsewhere.
        const other = (cause as { payload?: { active_run?: WorkspaceChatRunView } } | null)?.payload
          ?.active_run;
        if (!accepted) {
          setRetryText(text);
          setUnsent(!prepared);
        }
        if ((cause as Error | null)?.name === 'AbortError') return;
        if (other) await follow(other, text);
        else setError(messageOf(cause));
      } finally {
        finish();
      }
    },
    [projectId, follow, finish],
  );

  const cancel = async () => {
    if (!run || cancelling) return;
    setCancelling(true);
    try {
      const next = await nexus.cancelWorkspaceChatRun(projectId, run.session_id, run.id);
      if (alive.current && busyRef.current) setRun(next);
    } catch (cause) {
      if (alive.current) {
        setError(messageOf(cause));
        setCancelling(false);
      }
    }
  };

  /** Sends the failed message again, with the files that went with it. */
  const retry = (options: SendOptions) =>
    send(retryText, {
      ...options,
      attachmentIds: retryFiles.current ?? undefined,
    });

  return { run, busy, cancelling, offline, error, pending, retryText, unsent, send, retry, cancel };
}
