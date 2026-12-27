import { useCallback, useEffect, useRef, useState } from 'react';
import { uploadChatAttachment, type ChatAttachment } from '../../nexus/chatAttachments';
import {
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
    },
    [update],
  );
  const clear = useCallback(() => {
    current.current.forEach(({ previewUrl }) => previewUrl && URL.revokeObjectURL(previewUrl));
    warned.current.clear();
    update([]);
    setProblems([]);
  }, [update]);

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
              stored = await uploadChatAttachment(projectId, sessionId, item.file, {
                signal: control.signal,
                onProgress: (progress) => patch(item.id, { progress }),
              });
            } catch (cause) {
              patch(item.id, { state: control.signal.aborted ? 'waiting' : 'failed' });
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
