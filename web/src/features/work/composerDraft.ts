/** Unsent Composer text, kept in this tab so a reload does not lose it. */
const key = (owner: string) => `nexus:composer:draft:${owner}`;

export function readComposerDraft(owner: string): Record<string, string> {
  try {
    const saved: unknown = JSON.parse(window.sessionStorage.getItem(key(owner)) || '{}');
    if (!saved || typeof saved !== 'object') return {};
    return Object.fromEntries(
      Object.entries(saved).filter(
        (entry): entry is [string, string] => typeof entry[1] === 'string',
      ),
    );
  } catch {
    return {};
  }
}

/** Empty fields are not kept; with none left, the record is removed. */
export function saveComposerDraft(owner: string, fields: Record<string, string>): void {
  const filled = Object.entries(fields).filter(([, text]) => text.trim());
  try {
    if (filled.length) {
      window.sessionStorage.setItem(key(owner), JSON.stringify(Object.fromEntries(filled)));
    } else {
      window.sessionStorage.removeItem(key(owner));
    }
  } catch {
    // Without storage the text still works, it just does not survive a reload.
  }
}
