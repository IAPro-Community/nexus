/** What was dictated goes after what is already written; nothing is replaced. */
export function appendDictation(current: string, said: string): string {
  if (!current) return said;
  return /\s$/.test(current) ? `${current}${said}` : `${current} ${said}`;
}
