import { NexDocumentError } from './nexDocumentTypes';

export type PdfDictionary = Map<string, PdfValue>;
export type PdfValue =
  string | number | { bytes: string } | { id: number } | PdfValue[] | PdfDictionary;

export function unsupported(): never {
  throw new NexDocumentError('unsupported');
}

export function byteString(data: Uint8Array) {
  let result = '';
  for (let i = 0; i < data.length; i += 8192)
    result += String.fromCharCode(...data.subarray(i, i + 8192));
  return result;
}

// Parse data only. Unknown PDF features never reach a viewer, script engine,
// URL loader or native decoder. Each object and content stream has a work cap.
export class PdfReader {
  offset = 0;
  private tokens = 0;
  constructor(readonly input: string) {}

  match(pattern: RegExp) {
    pattern.lastIndex = this.offset;
    const found = pattern.exec(this.input);
    if (found) this.offset = pattern.lastIndex;
    return found;
  }

  skip() {
    this.match(/(?:[ \t\r\n\f]|%[^\r\n]*)*/y);
    return this.offset === this.input.length;
  }

  read(depth = 0): PdfValue {
    if (depth > 12 || ++this.tokens > 16000) throw new NexDocumentError('limit');
    if (this.skip()) unsupported();
    if (this.match(/<</y)) {
      const dictionary: PdfDictionary = new Map();
      while (true) {
        if (this.skip()) unsupported();
        if (this.match(/>>/y)) return dictionary;
        const key = this.read(depth + 1);
        if (typeof key !== 'string' || !key.startsWith('/') || dictionary.has(key)) unsupported();
        dictionary.set(key, this.read(depth + 1));
      }
    }
    if (this.match(/\[/y)) {
      const array: PdfValue[] = [];
      while (true) {
        if (this.skip()) unsupported();
        if (this.match(/\]/y)) return array;
        array.push(this.read(depth + 1));
      }
    }
    if (this.match(/\(/y)) return { bytes: this.literal() };
    if (this.match(/</y)) {
      const hex = this.match(/([0-9a-fA-F\s]*)>/y)?.[1].replace(/\s/g, '');
      if (hex === undefined || hex.length % 2) unsupported();
      return { bytes: hex.replace(/../g, (v) => String.fromCharCode(parseInt(v, 16))) };
    }
    const ref = this.match(/(\d{1,8})\s+0\s+R(?=[\s<>/[\]]|$)/y);
    if (ref) return { id: Number(ref[1]) };
    const word = this.match(/\/?[^\s<>()[\]/%#]+/y)?.[0];
    if (!word) unsupported();
    if (/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/.test(word)) {
      const number = Number(word);
      if (!Number.isFinite(number)) unsupported();
      return number;
    }
    return word;
  }

  private literal() {
    let depth = 1;
    let result = '';
    while (this.offset < this.input.length) {
      const c = this.input[this.offset++];
      if (c === ')') {
        if (!--depth) return result;
      } else if (c === '(') depth++;
      else if (c === '\\') {
        if (this.match(/\r\n?|\n/y)) continue;
        const octal = this.match(/[0-7]{1,3}/y);
        if (octal) {
          const code = parseInt(octal[0], 8);
          if (code > 255) unsupported();
          result += String.fromCharCode(code);
        } else {
          const escaped = this.input[this.offset++];
          if (!escaped || !'nrtbf()\\'.includes(escaped)) unsupported();
          result += '\n\r\t\b\f()\\'['nrtbf()\\'.indexOf(escaped)];
        }
        continue;
      }
      result += c;
    }
    return unsupported();
  }
}

export function pdfDictionary(value: PdfValue | undefined): PdfDictionary {
  if (!(value instanceof Map)) unsupported();
  return value;
}

export function pdfID(value: PdfValue | undefined): number {
  if (!value || typeof value !== 'object' || !('id' in value)) unsupported();
  return value.id;
}
