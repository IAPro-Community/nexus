import { useEffect, useState } from 'react';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import type { ToolConversation } from '../../../types';

export type FolderConversations = ToolConversation[] | 'failed' | undefined;

/** Folders read at the same time: each one reads many files of this computer. */
const AT_ONCE = 2;

/**
 * Reads the conversations of each folder, in the order given. What was read
 * stays, so changing the tool on screen only asks for what is missing.
 */
export function useFolderConversations(paths: string[]): Record<string, FolderConversations> {
  const [known, setKnown] = useState<Record<string, FolderConversations>>({});
  const missing = paths.filter((path) => !(path in known));
  const next = missing.slice(0, AT_ONCE).join('\n');
  useEffect(() => {
    if (!next) return;
    const leaving = new AbortController();
    const read = async (path: string) => {
      let found: FolderConversations = 'failed';
      try {
        const answer = await nexus.toolImportConversations(path, leaving.signal);
        found = asArray<ToolConversation>(answer.conversations);
      } catch {
        // The folder itself can still be brought.
      }
      return [path, found] as const;
    };
    void Promise.all(next.split('\n').map(read)).then((entries) => {
      if (!leaving.signal.aborted) {
        setKnown((current) => ({ ...current, ...Object.fromEntries(entries) }));
      }
    });
    return () => leaving.abort();
  }, [next]);
  return known;
}
