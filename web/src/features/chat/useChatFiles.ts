import { useCallback, useEffect, useRef, useState } from 'react';
import {
  removeChatAttachment,
  uploadChatAttachment,
  type ChatAttachment,
} from '../../nexus/chatAttachments';
import { NexusRequestError } from '../../api';
import { loadVoiceSettings, transcribesHere } from '../voice/voiceSettingsCache';
import { toWav } from '../voice/wav';
import {
  CHAT_FILE_LIMITS,
  MAX_FILES,
  chatFileKind,
  checkChatFile,
  type ChatFileKind,
  type ChatFileProblem,
} from './chatFiles';

export type PendingChatFile = {
  id: string;
  file: File;
  kind: ChatFileKind;
  previewUrl?: string;
  state: 'waiting' | 'uploading' | 'ready' | 'failed';
  progress: number;
  uploaded?: ChatAttachment;
};

export class UntranscribedAudioError extends Error {}

/** Audio goes as WAV when this computer is the one that will transcribe it. */
async function readable(file: File): Promise<File> {
  if (!file.type.startsWith('audio/') || file.type === 'audio/wav') return file;
  try {
    if (!transcribesHere(await loadVoiceSettings())) return file;
    const wav = await toWav(file);
    // WAV is larger than what it came from: past the limit, keep the original.
    if (wav.size > CHAT_FILE_LIMITS.audio) return file;
    const name = `${file.name.replace(/\.[^.]*$/, '')}.wav`;
    return new File([wav], name, { type: 'audio/wav' });
  } catch {
    return file; // kept as it is; the reply says it was not transcribed
  }
}
/** The server read the file and will never take it: sending again is useless. */
export class RefusedFileError extends Error {
  constructor(
    name: string,
    readonly reason: ChatFileProblem | 'full',
  ) {
    super(name);
  }
}
const REFUSED: Record<number, ChatFileProblem | 'full'> = { 400: 'type', 413: 'size', 429: 'full' };

/**
 * Files chosen for the next message. They leave the computer only when the
 * message is sent, and one that already arrived is not sent twice.
 */
export function useChatFiles(projectId: string) {
  const [files, setFiles] = useState<PendingChatFile[]>([]);
  const [problems, setProblems] = useState<{ name: string; reason: ChatFileProblem }[]>([]);
  const current = useRef(files);
  const warned = useRef(new Set<string>());
  const aborter = useRef<AbortController | null>(null);

  const update = useCallback((next: PendingChatFile[]) => {
    current.current = next;
    setFiles(next);
  }, []);
  const patch = useCallback(
    (id: string, change: Partial<PendingChatFile>) =>
      update(current.current.map((item) => (item.id === id ? { ...item, ...change } : item))),
    [update],
  );
  useEffect(
    () => () => {
      aborter.current?.abort();
      current.current.forEach(({ previewUrl }) => previewUrl && URL.revokeObjectURL(previewUrl));
    },
    [],
  );

  const add = useCallback(
    (chosen: File[]) => {
      const accepted: PendingChatFile[] = [];
      const refused: { name: string; reason: ChatFileProblem }[] = [];
      for (const file of chosen) {
        const reason =
          checkChatFile(file) ??
          (current.current.length + accepted.length >= MAX_FILES ? 'count' : null);
        const kind = chatFileKind(file);
        if (reason || !kind) {
          refused.push({ name: file.name, reason: reason ?? 'type' });
          continue;
        }
        accepted.push({
          id: `file_${crypto.randomUUID()}`,
          file,
          kind,
          previewUrl: kind === 'image' ? URL.createObjectURL(file) : undefined,
          state: 'waiting',
          progress: 0,
        });
      }
      setProblems(refused);
      if (accepted.length) update([...current.current, ...accepted]);
    },
    [update],
  );
  const remove = useCallback(
    (id: string) => {
      const target = current.current.find((item) => item.id === id);
      if (target?.previewUrl) URL.revokeObjectURL(target.previewUrl);
      update(current.current.filter((item) => item.id !== id));
      setProblems([]);
      // Best effort: an unsent file otherwise leaves with its conversation.
      if (target?.uploaded) void removeChatAttachment(projectId, target.uploaded).catch(() => {});
    },
    [projectId, update],
  );
  /** Takes the files of an accepted message out of the composer, and only them. */
  const clear = useCallback(
    (sent: string[]) => {
      const left: PendingChatFile[] = [];
      for (const item of current.current) {
        if (!item.uploaded || !sent.includes(item.uploaded.id)) left.push(item);
        else if (item.previewUrl) URL.revokeObjectURL(item.previewUrl);
      }
      update(left);
      setProblems([]);
    },
    [update],
  );

  /** Sends what is still missing and returns every id, or fails as a whole. */
  const upload = useCallback(
    async (sessionId: string): Promise<string[]> => {
      const control = new AbortController();
      aborter.current = control;
      const ids: string[] = [];
      let untranscribed = '';
      try {
        for (const item of current.current) {
          let stored = item.uploaded;
          if (stored?.session_id !== sessionId) {
            patch(item.id, { state: 'uploading', progress: 0 });
            try {
              stored = await uploadChatAttachment(projectId, sessionId, await readable(item.file), {
                signal: control.signal,
                onProgress: (progress) => patch(item.id, { progress }),
              });
            } catch (cause) {
              patch(item.id, { state: control.signal.aborted ? 'waiting' : 'failed' });
              const reason = cause instanceof NexusRequestError ? REFUSED[cause.status] : undefined;
              if (reason) throw new RefusedFileError(item.file.name, reason);
              throw cause;
            }
            patch(item.id, { state: 'ready', progress: 1, uploaded: stored });
          }
          if (stored.transcript_error && !warned.current.has(stored.id)) {
            // Said once: sending again is the person's decision to go on.
            warned.current.add(stored.id);
            untranscribed = item.file.name;
          }
          ids.push(stored.id);
        }
      } finally {
        if (aborter.current === control) aborter.current = null;
      }
      if (untranscribed) throw new UntranscribedAudioError(untranscribed);
      return ids;
    },
    [patch, projectId],
  );
  const cancelUpload = useCallback(() => aborter.current?.abort(), []);

  return { files, problems, add, remove, clear, upload, cancelUpload };
}
