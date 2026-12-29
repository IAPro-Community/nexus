import {
  NEX_DOCUMENT_LIMITS as limits,
  type NexDocument,
  NexDocumentError,
} from './nexDocumentTypes';

// Choose the separator from the first record outside quoted cells. Never
// reinterpret a comma decimal as a separator in a semicolon-delimited table.
function separator(text: string) {
  let quoted = false;
  const candidates = new Set<string>();
  for (const char of text) {
    if (char === '"') quoted = !quoted;
    if (quoted) continue;
    if (char === '\n') break;
    if (',;\t'.includes(char)) candidates.add(char);
  }
  if (candidates.has(';') && candidates.has('\t')) throw new NexDocumentError('invalid');
  if (candidates.has(';')) return ';';
  return candidates.has('\t') ? '\t' : ',';
}

function csvRows(text: string, delimiter: string) {
  const rows: string[][] = [];
  let row: string[] = [];
  let value = '';
  let quoted = false;
  let closed = false;
  let cells = 0;
  for (let i = 0; i < text.length; i++) {
    const char = text[i];
    if (quoted) {
      if (char !== '"') value += char;
      else if (text[i + 1] === '"') {
        value += '"';
        i++;
      } else {
        quoted = false;
        closed = true;
      }
    } else if (char === delimiter || char === '\n') {
      if (++cells > limits.cells || row.length >= limits.columns)
        throw new NexDocumentError('limit');
      row.push(value);
      value = '';
      closed = false;
      if (char === '\n') {
        if (rows.length >= limits.rows) throw new NexDocumentError('limit');
        if (rows.length && rows[0].length !== row.length) throw new NexDocumentError('invalid');
        rows.push(row);
        row = [];
      }
    } else if (closed) throw new NexDocumentError('invalid');
    else if (char === '"' && !value) quoted = true;
    else if (char === '"') throw new NexDocumentError('invalid');
    else value += char;
  }
  if (quoted) throw new NexDocumentError('invalid');
  return rows;
}

// Sum exact hundredths. Skip the entire column on formulas, grouping, mixed
// decimal conventions or excess precision, instead of reporting partial sums.
function numericTotal(rows: string[][], index: number, delimiter: string) {
  let sum = 0;
  let count = 0;
  let decimal = '';
  for (const [row, values] of rows.entries()) {
    const value = values[index].trim();
    if (!value || (row === 0 && /^\p{L}/u.test(value))) continue;
    const match = /^([+-]?)(0|[1-9]\d{0,12})(?:([.,])(\d{1,2}))?$/.exec(value);
    if (!match) return null;
    const [, sign, integer, point, fraction = ''] = match;
    if (point && (point === delimiter || (decimal && decimal !== point))) return null;
    if (point) decimal = point;
    const scaled = Number(integer + fraction.padEnd(2, '0'));
    sum += sign === '-' ? -scaled : scaled;
    if (!Number.isSafeInteger(sum) || Math.abs(sum) >= 1e15) return null;
    count++;
  }
  return count ? { count, sum: sum / 100, average: sum / (count * 100) } : null;
}

export function readNexCsv(text: string): Pick<NexDocument, 'entries' | 'totals'> {
  const delimiter = separator(text);
  const rows = csvRows(text.endsWith('\n') ? text : text + '\n', delimiter);
  const entries = rows.flatMap((row, i) =>
    row.map((text, j) => ({ ref: String.fromCharCode(65 + j) + (i + 1), text, unreadable: false })),
  );
  if (entries.every((entry) => !entry.text.trim())) throw new NexDocumentError('empty');
  const totals = rows[0].flatMap((_, i) => {
    const total = numericTotal(rows, i, delimiter);
    return total ? [{ column: String.fromCharCode(65 + i), ...total }] : [];
  });
  return { entries, totals };
}
