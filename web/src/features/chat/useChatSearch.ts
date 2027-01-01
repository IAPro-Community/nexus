import { useEffect, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { nexus, type WorkspaceChatSession } from '../../nexus/api';

/** Conversations whose messages contain the words; titles are matched on screen. */
export function useChatSearch(projectId: string, words: string) {
  const [found, setFound] = useState<{ key: string; list: WorkspaceChatSession[] }>({
    key: '',
    list: [],
  });
  const key = words.length > 1 ? `${projectId}:${words}` : '';

  useEffect(() => {
    if (!key) return undefined;
    let active = true;
    const timer = window.setTimeout(() => {
      void nexus
        .listWorkspaceChatSessions(projectId, { q: words })
        .then((list) => {
          if (active) setFound({ key, list: asArray<WorkspaceChatSession>(list) });
        })
        // The titles are still searched; the next letter asks again.
        .catch(() => {});
    }, 300);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [key, projectId, words]);

  return {
    matches: key && found.key === key ? found.list : [],
    searching: Boolean(key) && found.key !== key,
  };
}
