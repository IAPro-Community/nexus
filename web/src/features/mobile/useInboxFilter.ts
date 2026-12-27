import { useState } from 'react';
import { NO_FILTER, type AgentInboxFilter } from './agentInboxModel';

const KEY = 'iapro:nexus:mobile-inbox-filter:v1';

function read(): AgentInboxFilter {
  try {
    const saved = JSON.parse(window.sessionStorage.getItem(KEY) || '{}') as AgentInboxFilter;
    return { ...NO_FILTER, ...saved };
  } catch {
    return NO_FILTER;
  }
}

/** Survives opening a terminal and coming back; a new visit starts clean. */
export function useInboxFilter() {
  const [filter, setFilter] = useState(read);
  const change = (patch: Partial<AgentInboxFilter>) => {
    const next = { ...filter, ...patch };
    setFilter(next);
    try {
      window.sessionStorage.setItem(KEY, JSON.stringify(next));
    } catch {
      // Private mode: the filter lasts while the screen is open.
    }
  };
  return { filter, change, clear: () => change(NO_FILTER) };
}
