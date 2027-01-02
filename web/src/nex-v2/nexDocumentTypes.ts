export const NEX_DOCUMENT_LIMITS = {
  bytes: 1024 * 1024,
  pages: 20,
  rows: 200,
  columns: 26,
  cells: 1000,
  characters: 64000,
} as const;

export class NexDocumentError extends Error {
  constructor(readonly code: 'type' | 'size' | 'empty' | 'invalid' | 'limit' | 'unsupported') {
    super(code);
  }
}

export interface NexDocument {
  name: string;
  kind: 'txt' | 'csv' | 'pdf';
  entries: { ref: string; text: string; unreadable: boolean }[];
  totals: { column: string; count: number; sum: number; average: number }[];
}

export function checkDocumentText(text: string) {
  if (text.length > NEX_DOCUMENT_LIMITS.characters) throw new NexDocumentError('limit');
  for (const char of text) {
    const code = char.charCodeAt(0);
    if ((code < 32 && !'\t\n\r'.includes(char)) || (code >= 127 && code < 160))
      throw new NexDocumentError('invalid');
  }
}
