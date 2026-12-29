import {
  byteString,
  type PdfDictionary,
  pdfDictionary,
  pdfID,
  PdfReader,
  type PdfValue,
  unsupported,
} from './nexDocumentPdfSyntax';
import { readPdfText } from './nexDocumentPdfText';
import {
  NEX_DOCUMENT_LIMITS as limits,
  type NexDocument,
  NexDocumentError,
} from './nexDocumentTypes';

interface PdfObject {
  dictionary: PdfDictionary;
  start?: number;
  length?: number;
}

// Resolve only the active page tree, never text-like substrings found by
// scanning streams or stale revisions. Accept one classic cross-reference table.
function indexPdf(data: string) {
  const end = data.lastIndexOf('startxref');
  if (!/^%PDF-1\.[0-7][\r\n]/.test(data) || end < 0) throw new NexDocumentError('invalid');
  const tail = /^startxref\s+(\d{1,8})\s+%%EOF\s*$/.exec(data.slice(end));
  if (!tail) unsupported();
  const offset = Number(tail[1]);
  const xref = new PdfReader(data.slice(offset, end));
  const count = Number(xref.match(/xref\s+0\s+(\d+)\s+/y)?.[1]);
  if (!count) unsupported();
  if (count > 256) throw new NexDocumentError('limit');
  const offsets = new Map<number, number>();
  for (let i = 0; i < count; i++) {
    const row = xref.match(/(\d{10}) (\d{5}) ([nf])\s+/y);
    if (!row) unsupported();
    if (row[3] === 'f') continue;
    const start = Number(row[1]);
    if (!i || row[2] !== '00000' || start >= offset || offsets.has(start)) unsupported();
    offsets.set(start, i);
  }
  if (!xref.match(/trailer/y)) unsupported();
  const trailer = pdfDictionary(xref.read());
  if (
    !xref.skip() ||
    trailer.get('/Size') !== count ||
    trailer.has('/Prev') ||
    trailer.has('/XRefStm') ||
    trailer.has('/Encrypt')
  )
    unsupported();
  const starts = [...offsets.keys()].sort((a, b) => a - b);
  const ranges = new Map<number, [number, number]>();
  starts.forEach((start, i) => ranges.set(offsets.get(start)!, [start, starts[i + 1] ?? offset]));
  const cache = new Map<number, PdfObject>();

  function object(id: number) {
    const cached = cache.get(id);
    if (cached) return cached;
    const range = ranges.get(id);
    if (!range) unsupported();
    const reader = new PdfReader(data.slice(range[0], range[1]));
    if (Number(reader.match(/(\d+)\s+0\s+obj\b/y)?.[1]) !== id) unsupported();
    const dictionary = pdfDictionary(reader.read());
    const result: PdfObject = { dictionary };
    reader.skip();
    if (reader.match(/stream\r?\n/y)) {
      const length = dictionary.get('/Length');
      if (typeof length !== 'number' || !Number.isSafeInteger(length) || length < 0) unsupported();
      result.start = range[0] + reader.offset;
      result.length = length;
      reader.offset += length;
      if (!reader.match(/(?:\r?\n)?endstream\b/y)) unsupported();
      reader.skip();
    }
    if (!reader.match(/endobj\b/y) || !reader.skip()) unsupported();
    cache.set(id, result);
    return result;
  }

  function resolve(value: PdfValue | undefined) {
    if (value instanceof Map) return value;
    const result = object(pdfID(value));
    if (result.start !== undefined) unsupported();
    return result.dictionary;
  }

  const root = resolve(trailer.get('/Root'));
  if (
    root.get('/Type') !== '/Catalog' ||
    root.has('/OpenAction') ||
    root.has('/AA') ||
    root.has('/AcroForm') ||
    root.has('/Names') ||
    root.has('/OCProperties')
  )
    unsupported();
  const seen = new Set<number>();
  const pages: { page: PdfDictionary; resources: PdfValue | undefined }[] = [];
  function visit(id: number, parent?: number, resources?: PdfValue, depth = 0) {
    if (seen.has(id) || depth > 12) unsupported();
    seen.add(id);
    const page = resolve({ id });
    if (parent !== undefined && pdfID(page.get('/Parent')) !== parent) unsupported();
    const inherited = page.get('/Resources') ?? resources;
    if (page.get('/Type') === '/Page' && parent !== undefined) {
      if (pages.length >= limits.pages) throw new NexDocumentError('limit');
      pages.push({ page, resources: inherited });
      return;
    }
    const kids = page.get('/Kids');
    if (page.get('/Type') !== '/Pages' || !Array.isArray(kids)) unsupported();
    const before = pages.length;
    for (const child of kids) visit(pdfID(child), id, inherited, depth + 1);
    if (page.get('/Count') !== pages.length - before) unsupported();
  }
  visit(pdfID(root.get('/Pages')));
  if (!pages.length) throw new NexDocumentError('empty');
  return { pages, object, resolve };
}

async function content(buffer: ArrayBuffer, stream: PdfObject, budget: { remaining: number }) {
  const { start, length, dictionary } = stream;
  if (start === undefined || !length || dictionary.has('/F') || dictionary.has('/DecodeParms'))
    unsupported();
  const filter = dictionary.get('/Filter');
  if (filter === undefined) {
    budget.remaining -= length;
    if (budget.remaining < 0) throw new NexDocumentError('limit');
    return byteString(new Uint8Array(buffer, start, length));
  }
  if (filter !== '/FlateDecode' || typeof DecompressionStream === 'undefined') unsupported();
  // Feeding a whole compressed blob in one write can make the native decoder
  // allocate the entire inflated stream before the first budget check.
  let offset = 0;
  const input = new ReadableStream<Uint8Array<ArrayBuffer>>({
    pull(controller) {
      if (offset === length) return controller.close();
      const size = Math.min(1024, length - offset);
      controller.enqueue(new Uint8Array(buffer, start + offset, size));
      offset += size;
    },
  });
  const reader = input.pipeThrough(new DecompressionStream('deflate')).getReader();
  let text = '';
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) return text;
      budget.remaining -= value.byteLength;
      if (budget.remaining < 0) throw new NexDocumentError('limit');
      text += byteString(value);
    }
  } finally {
    await reader.cancel().catch(() => {});
  }
}

export async function readNexPdf(buffer: ArrayBuffer) {
  const { pages, object, resolve } = indexPdf(byteString(new Uint8Array(buffer)));
  const entries: NexDocument['entries'] = [];
  const budget = { remaining: 256 * 1024 };
  let characters = 0;
  for (const { page, resources } of pages) {
    const ref = String(entries.length + 1);
    try {
      if (page.has('/AA') || page.has('/Annots') || page.has('/Group')) unsupported();
      const fonts = resolve(resolve(resources).get('/Font'));
      const contents = page.get('/Contents');
      const id = pdfID(Array.isArray(contents) && contents.length === 1 ? contents[0] : contents);
      const source = await content(buffer, object(id), budget);
      const text = readPdfText(source, (name) => resolve(fonts.get(name)));
      characters += text.length;
      if (characters > limits.characters) throw new NexDocumentError('limit');
      entries.push({ ref, text, unreadable: false });
    } catch (error) {
      if (error instanceof NexDocumentError && error.code === 'limit') throw error;
      entries.push({ ref, text: '', unreadable: true });
    }
  }
  return entries;
}
