import { checkDocumentText } from './nexDocumentTypes';
import { type PdfDictionary, type PdfValue, PdfReader, unsupported } from './nexDocumentPdfSyntax';

// Built-in Roman fonts have a known simple mapping. Subset fonts or custom
// character maps require a full PDF reader.
function fontEncoding(font: PdfDictionary) {
  const name = font.get('/BaseFont');
  const encoding = font.get('/Encoding');
  const base =
    /^\/(?:Helvetica|Courier)(?:-Bold|-Oblique|-BoldOblique)?$|^\/Times-(?:Roman|Bold|Italic|BoldItalic)$/;
  if (
    font.get('/Subtype') !== '/Type1' ||
    typeof name !== 'string' ||
    !base.test(name) ||
    font.has('/ToUnicode') ||
    font.has('/FontDescriptor')
  )
    unsupported();
  if (encoding === '/WinAnsiEncoding') return 'win';
  if (!encoding || encoding === '/StandardEncoding') return 'standard';
  return unsupported();
}

function literal(value: PdfValue, encoding: string) {
  if (!value || typeof value !== 'object' || !('bytes' in value)) unsupported();
  const text = value.bytes;
  if (encoding === 'standard') {
    if (/[^ -~]/.test(text)) unsupported();
    return text.replace(/'/g, '’').replace(/`/g, '‘');
  }
  if (encoding !== 'win') unsupported();
  return new TextDecoder('windows-1252').decode(Uint8Array.from(text, (c) => c.charCodeAt(0)));
}

const drawing = new Map([
  ['q', 0],
  ['Q', 0],
  ['cm', 6],
  ['rg', 3],
  ['RG', 3],
  ['g', 1],
  ['G', 1],
  ['k', 4],
  ['K', 4],
  ['w', 1],
  ['TL', 1],
  ['Tc', 1],
  ['Tw', 1],
  ['Tz', 1],
]);

export function readPdfText(input: string, getFont: (name: string) => PdfDictionary) {
  const reader = new PdfReader(input);
  const args: PdfValue[] = [];
  let text = '';
  let inside = false;
  let encoding = '';
  let line = false;
  while (!reader.skip()) {
    const op = reader.read();
    if (typeof op !== 'string' || op.startsWith('/')) {
      if (args.length === 6) unsupported();
      args.push(op);
      continue;
    }
    const numbers = args.every((v) => typeof v === 'number');
    if (op === 'BT' || op === 'ET') {
      if (args.length || inside === (op === 'BT')) unsupported();
      inside = op === 'BT';
      line = true;
    } else if (op === 'Tf' && inside) {
      if (
        args.length !== 2 ||
        typeof args[0] !== 'string' ||
        typeof args[1] !== 'number' ||
        args[1] <= 0
      )
        unsupported();
      encoding = fontEncoding(getFont(args[0]));
    } else if (inside && ['Td', 'TD', 'Tm', 'T*'].includes(op)) {
      if (!numbers || args.length !== (op === 'Tm' ? 6 : op === 'T*' ? 0 : 2)) unsupported();
      line = true;
    } else if (inside && ['Tj', 'TJ', "'"].includes(op)) {
      if (args.length !== 1 || !encoding) unsupported();
      if (text && (line || op === "'")) text += '\n';
      line = false;
      if (op === 'TJ') {
        if (!Array.isArray(args[0])) unsupported();
        for (const item of args[0]) {
          if (typeof item === 'number') {
            if (item <= -150) text += ' ';
          } else text += literal(item, encoding);
        }
      } else text += literal(args[0], encoding);
    } else if (!numbers || drawing.get(op) !== args.length) {
      unsupported();
    }
    args.length = 0;
  }
  if (inside || args.length || !text.trim()) unsupported();
  checkDocumentText(text);
  return text;
}
