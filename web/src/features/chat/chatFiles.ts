import type { ChatAttachment } from '../../nexus/chatAttachments';

export const MAX_FILES = 10;
const MB = 1 << 20;
const TEXT_EXTENSIONS =
  '.txt .md .log .json .csv .yaml .yml .diff .patch .ts .tsx .js .go .py .sh .css .scss .html .xml .toml .sql'.split(
    ' ',
  );
const AUDIO_EXTENSIONS = '.mp3 .m4a .wav .ogg .webm .flac'.split(' ');
const IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/webp'];

/** What the file picker offers. The server decides again from the content. */
export const ACCEPTED_FILES = [
  ...IMAGE_TYPES,
  'application/pdf',
  'audio/*',
  ...AUDIO_EXTENSIONS,
  ...TEXT_EXTENSIONS,
].join(',');

export type ChatFileKind = 'image' | 'audio' | 'document' | 'text';
export type ChatFileProblem = 'type' | 'size' | 'empty' | 'count';

const extensionOf = (name: string) => {
  const dot = name.lastIndexOf('.');
  return dot < 0 ? '' : name.slice(dot).toLowerCase();
};

export function chatFileKind(file: { name: string; type: string }): ChatFileKind | null {
  const type = file.type.toLowerCase();
  const extension = extensionOf(file.name);
  if (IMAGE_TYPES.includes(type)) return 'image';
  if (type.startsWith('audio/') || AUDIO_EXTENSIONS.includes(extension)) return 'audio';
  if (type === 'application/pdf' || extension === '.pdf') return 'document';
  return TEXT_EXTENSIONS.includes(extension) ? 'text' : null;
}

export const CHAT_FILE_LIMITS: Record<ChatFileKind, number> = {
  image: 8 * MB,
  document: 8 * MB,
  audio: 25 * MB,
  text: 2 * MB,
};

export function checkChatFile(file: File): ChatFileProblem | null {
  const kind = chatFileKind(file);
  if (!kind) return 'type';
  if (file.size === 0) return 'empty';
  return file.size > CHAT_FILE_LIMITS[kind] ? 'size' : null;
}

export function formatBytes(bytes: number, locale: string): string {
  const [value, unit] =
    bytes < 1024
      ? [bytes, 'byte']
      : bytes < MB
        ? [bytes / 1024, 'kilobyte']
        : [bytes / MB, 'megabyte'];
  return new Intl.NumberFormat(locale, {
    style: 'unit',
    unit,
    maximumFractionDigits: value < 10 ? 1 : 0,
  }).format(value);
}

/** Files recorded with a message. Anything else in the payload is ignored. */
export function attachmentsOf(payload: Record<string, unknown> | undefined): ChatAttachment[] {
  const list = payload?.attachments;
  return Array.isArray(list)
    ? list.filter(
        (item): item is ChatAttachment =>
          Boolean(item) &&
          typeof (item as ChatAttachment).id === 'string' &&
          typeof (item as ChatAttachment).name === 'string',
      )
    : [];
}
