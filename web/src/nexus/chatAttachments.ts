import { NexusRequestError, getCSRFToken, getDesktopAuthToken, getDesktopBaseUrl } from '../api';

/** A file kept with a conversation, as the server recognized it. */
export type ChatAttachment = {
  id: string;
  session_id: string;
  name: string;
  kind: 'image' | 'document' | 'audio' | 'text' | string;
  mime_type: string;
  size_bytes: number;
  transcript?: string;
  transcriber?: string;
  /** The audio was kept, but could not be turned into text. */
  transcript_error?: string;
};

const pathOf = (projectId: string, sessionId: string) =>
  `${getDesktopBaseUrl() || ''}/api/v1/projects/${encodeURIComponent(projectId)}/workspace-chat/sessions/${encodeURIComponent(sessionId)}/attachments`;

function authHeaders(): Record<string, string> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  const csrf = getCSRFToken();
  if (csrf) headers['X-CSRF-Token'] = csrf;
  const auth = getDesktopAuthToken();
  if (auth) headers.Authorization = `Bearer ${auth}`;
  return headers;
}

/** XMLHttpRequest because fetch does not report how much was sent. */
export function uploadChatAttachment(
  projectId: string,
  sessionId: string,
  file: File,
  { onProgress, signal }: { onProgress?: (fraction: number) => void; signal?: AbortSignal } = {},
): Promise<ChatAttachment> {
  return new Promise((resolve, reject) => {
    const aborted = () => new DOMException('Aborted', 'AbortError');
    if (signal?.aborted) {
      reject(aborted());
      return;
    }
    const http = new XMLHttpRequest();
    const abort = () => http.abort();
    http.open('POST', pathOf(projectId, sessionId));
    http.withCredentials = true;
    for (const [name, value] of Object.entries(authHeaders())) http.setRequestHeader(name, value);
    http.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress?.(event.loaded / event.total);
    };
    http.onload = () => {
      let body: (ChatAttachment & { error?: string }) | null = null;
      try {
        body = JSON.parse(http.responseText) as ChatAttachment & { error?: string };
      } catch {
        // Answered below: without a body there is no stored file.
      }
      if (http.status === 201 && body?.id) resolve(body);
      else
        reject(
          new NexusRequestError(http.status, body ?? {}, body?.error || `HTTP ${http.status}`),
        );
    };
    http.onerror = () => reject(new TypeError('Network error'));
    http.onabort = () => reject(aborted());
    http.onloadend = () => signal?.removeEventListener('abort', abort);
    signal?.addEventListener('abort', abort);
    const form = new FormData();
    form.append('file', file);
    http.send(form);
  });
}

export async function readChatAttachment(
  projectId: string,
  sessionId: string,
  id: string,
): Promise<Blob> {
  const response = await fetch(`${pathOf(projectId, sessionId)}/${encodeURIComponent(id)}`, {
    headers: authHeaders(),
    credentials: 'include',
  });
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  return response.blob();
}
