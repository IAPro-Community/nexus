import type { NexDocument } from './nexDocument';

export type SourceEntry = NexDocument['entries'][number];

export function matchingEntries(entries: SourceEntry[], query: string) {
  const term = query.trim().toLowerCase();
  return entries.filter(
    (entry) => !entry.unreadable && entry.text.trim() && entry.text.toLowerCase().includes(term),
  );
}

export function compareSources(left: SourceEntry[], right: SourceEntry[]) {
  if (!left.length || !right.length) return 'gap';
  return left.length === right.length && left.every((item, i) => item.text === right[i].text)
    ? 'same'
    : 'different';
}

export function sourceExcerpt(text: string, query: string) {
  const index = Math.max(0, text.toLowerCase().indexOf(query.trim().toLowerCase()));
  const start = Math.max(0, index - 25);
  const end = start + Math.max(120, query.length + 50);
  return (start ? '…' : '') + text.slice(start, end) + (end < text.length ? '…' : '');
}

// Align by result order. This compares literal excerpts, never inferred facts.
export function comparisonIndex(left: SourceEntry[], right: SourceEntry[]) {
  const index = left.findIndex((entry, i) => entry.text !== right[i]?.text);
  return index >= 0 ? index : right.length > left.length ? left.length : 0;
}
