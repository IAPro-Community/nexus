import { readNexCsv } from './nexDocumentCsv';
import { readNexPdf } from './nexDocumentPdf';
import {
  checkDocumentText,
  NEX_DOCUMENT_LIMITS,
  type NexDocument,
  NexDocumentError,
} from './nexDocumentTypes';

export { NEX_DOCUMENT_LIMITS, NexDocumentError, type NexDocument } from './nexDocumentTypes';

const mimeTypes = {
  txt: ['text/plain'],
  csv: ['text/csv', 'text/plain', 'application/csv', 'application/vnd.ms-excel'],
  pdf: ['application/pdf'],
};

// Caller supplies a single selected File. Never open paths, interpret markup,
// persist contents or transfer any document data to the Core or a model.
export async function readNexDocument(file: File): Promise<NexDocument> {
  const name = file.name;
  const kind = /\.(txt|csv|pdf)$/i.exec(name)?.[1].toLowerCase();
  if (kind !== 'txt' && kind !== 'csv' && kind !== 'pdf') throw new NexDocumentError('type');
  const mime = file.type.split(';')[0].trim().toLowerCase();
  if (mime && mime !== 'application/octet-stream' && !mimeTypes[kind].includes(mime))
    throw new NexDocumentError('type');
  if (file.size === 0) throw new NexDocumentError('empty');
  if (file.size > NEX_DOCUMENT_LIMITS.bytes) throw new NexDocumentError('size');
  try {
    const buffer = await file.arrayBuffer();
    if (buffer.byteLength !== file.size) throw new NexDocumentError('invalid');
    if (kind === 'pdf') return { name, kind, entries: await readNexPdf(buffer), totals: [] };
    const text = new TextDecoder('utf-8', { fatal: true }).decode(buffer);
    checkDocumentText(text);
    if (!text.trim()) throw new NexDocumentError('empty');
    if (text.startsWith('%PDF-')) throw new NexDocumentError('type');
    const normalized = text.replace(/\r\n?/g, '\n');
    if (kind === 'csv') return { name, kind, ...readNexCsv(normalized) };
    const lines = normalized.replace(/\n$/, '').split('\n');
    if (lines.length > NEX_DOCUMENT_LIMITS.rows) throw new NexDocumentError('limit');
    const entries = lines.map((text, i) => ({ ref: 'L' + (i + 1), text, unreadable: false }));
    return { name, kind, entries, totals: [] };
  } catch (error) {
    if (error instanceof NexDocumentError) throw error;
    throw new NexDocumentError('invalid');
  }
}
