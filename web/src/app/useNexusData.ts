import { useCallback, useEffect, useRef, useState } from 'react';
import { api, NexusRequestError } from '../api';
import { onProjectsChanged } from '../shared/projectsChanged';
import type { ProjectsProblem } from '../features/projects/ProjectsUnavailable';
import { nexus, type SearchDirectory } from '../nexus/api';
import { asArray } from '../lib/safeArray';
import type {
  Agent,
  EventRecord,
  ProfileInfo,
  Project,
  ProviderInfo,
  ForegroundAgent,
  RuntimeSession,
  Workspace,
} from '../types';

/** Runtime/event cadence: sessions react to agent work in progress. */
export const FAST_POLL_MS = 5000;
/** Metadata cadence: projects, workspaces and profiles. */
export const METADATA_POLL_MS = 30000;
/** Provider binary discovery cadence: installed CLIs rarely change mid-session. */
export const PROVIDERS_POLL_MS = 300000;

function sameProjectSnapshot(a: Project[], b: Project[]): boolean {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i += 1) {
    const left = a[i];
    const right = b[i];
    if (
      left.id !== right.id ||
      left.name !== right.name ||
      left.canonical_path !== right.canonical_path ||
      left.default_branch !== right.default_branch ||
      left.last_opened_at !== right.last_opened_at ||
      left.updated_at !== right.updated_at
    ) {
      return false;
    }
  }
  return true;
}

function sameForegroundAgent(a?: ForegroundAgent, b?: ForegroundAgent): boolean {
  return (
    a?.provider_id === b?.provider_id &&
    a?.started_at === b?.started_at &&
    a?.provider_session_id === b?.provider_session_id &&
    a?.login === b?.login
  );
}

function sameRuntimeSnapshot(a: RuntimeSession[], b: RuntimeSession[]): boolean {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i += 1) {
    const left = a[i];
    const right = b[i];
    if (
      left.runtime_id !== right.runtime_id ||
      left.agent_id !== right.agent_id ||
      left.state !== right.state ||
      left.attention_kind !== right.attention_kind ||
      left.attention_reason !== right.attention_reason ||
      left.attention_context !== right.attention_context ||
      left.attention_fingerprint !== right.attention_fingerprint ||
      left.attention_generation !== right.attention_generation ||
      left.attention_revision !== right.attention_revision ||
      left.attention_submitted_revision !== right.attention_submitted_revision ||
      left.prompt_kind !== right.prompt_kind ||
      left.project_id !== right.project_id ||
      left.project_name !== right.project_name ||
      left.title !== right.title ||
      left.dynamic_title !== right.dynamic_title ||
      left.provider_id !== right.provider_id ||
      left.profile_id !== right.profile_id ||
      !sameForegroundAgent(left.foreground_agent, right.foreground_agent)
    ) {
      return false;
    }
  }
  return true;
}

function sameEventSnapshot(a: EventRecord[], b: EventRecord[]): boolean {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i += 1) {
    const left = a[i];
    const right = b[i];
    if (
      left.id !== right.id ||
      left.type !== right.type ||
      left.timestamp !== right.timestamp ||
      left.summary !== right.summary
    ) {
      return false;
    }
  }
  return true;
}

function sameIdList<T extends { id?: string }>(a: T[], b: T[], pick: (item: T) => string): boolean {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i += 1) {
    if (pick(a[i]) !== pick(b[i])) return false;
  }
  return true;
}

/**
 * Shared promise wrapper for the two polling lanes: concurrent callers reuse the
 * request already in flight, and the slot is cleared once it settles so the
 * next tick starts a fresh one.
 */
const runDeduped = <T>(
  slot: { current: Promise<T> | null },
  task: () => Promise<T>,
): Promise<T> => {
  if (slot.current) return slot.current;
  const request = task().finally(() => {
    slot.current = null;
  });
  slot.current = request;
  return request;
};

/** How far the list of agents can be trusted right now. */
export interface RuntimeReading {
  /** `stale`: the last read failed; what is shown is what was known before. */
  state: 'loading' | 'ready' | 'stale';
  /** When the list was last read successfully; 0 means never. */
  at: number;
}

const EMPTY_DIRECTORY: SearchDirectory = { agents: [], conversations: [] };

export function useNexusData() {
  const [projects, setProjects] = useState<Project[]>([]);
  const [agents, setAgents] = useState<Agent[]>([]);
  const agentsRef = useRef(agents);
  agentsRef.current = agents;
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [runtimes, setRuntimes] = useState<RuntimeSession[]>([]);
  const runtimesRef = useRef(runtimes);
  runtimesRef.current = runtimes;
  const [reading, setReading] = useState<RuntimeReading>({ state: 'loading', at: 0 });
  const [directory, setDirectory] = useState<SearchDirectory>(EMPTY_DIRECTORY);
  const directoryJson = useRef('');
  const directoryInFlight = useRef<Promise<void> | null>(null);
  const [providers, setProviders] = useState<ProviderInfo[]>([]);
  const [profiles, setProfiles] = useState<ProfileInfo[]>([]);
  const [events, setEvents] = useState<EventRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  // Separate from `error`: the fast lane clears that one every few seconds.
  const [projectsProblem, setProjectsProblem] = useState<{
    kind: ProjectsProblem;
    detail: string;
  } | null>(null);
  const fastInFlight = useRef<Promise<{ runtimes: RuntimeSession[] }> | null>(null);
  const metadataInFlight = useRef<Promise<void> | null>(null);
  const providersInFlight = useRef<Promise<void> | null>(null);

  // Fast lane (5s): runtime/session state and the event feed change while an
  // agent works, so they stay on the short cadence.
  const refreshFast = useCallback(() => {
    return runDeduped(fastInFlight, async () => {
      try {
        // The event feed is history: failing to read it must not hide who waits.
        const eventRequest = api.getEvents().then(
          (list) => {
            const nextEvents = asArray<EventRecord>(list);
            setEvents((current) => (sameEventSnapshot(current, nextEvents) ? current : nextEvents));
          },
          () => undefined,
        );
        const nextRuntimes = asArray<RuntimeSession>(await api.getRuntimes());
        setRuntimes((current) =>
          sameRuntimeSnapshot(current, nextRuntimes) ? current : nextRuntimes,
        );
        setReading({ state: 'ready', at: Date.now() });
        setError('');
        await eventRequest;
        return { runtimes: nextRuntimes };
      } catch (cause) {
        setError(cause instanceof Error ? cause.message : 'Unable to load Nexus data');
        setReading((current) => ({ ...current, state: 'stale' }));
        // A failed read says nothing about the agents: keep what was known.
        return { runtimes: runtimesRef.current };
      }
      // Only the metadata lane ends the initial load. This lane usually
      // answers first; ending the load here exposed an empty project list,
      // and the root route then redirected to /projects for good.
    });
  }, []);

  const refreshDirectory = useCallback(() => {
    return runDeduped(directoryInFlight, async () => {
      try {
        const next = await nexus.searchDirectory();
        const value = {
          agents: asArray<SearchDirectory['agents'][number]>(next?.agents),
          conversations: asArray<SearchDirectory['conversations'][number]>(next?.conversations),
        };
        const json = JSON.stringify(value);
        if (json === directoryJson.current) return;
        directoryJson.current = json;
        setDirectory(value);
      } catch {
        // Names already known stay valid; the terminal title covers the rest.
      }
    });
  }, []);

  // Metadata lane (30s): projects, workspaces and profiles. Provider binary
  // discovery is decoupled onto PROVIDERS_POLL_MS to avoid background probe churn.
  const refreshMetadata = useCallback(() => {
    void refreshDirectory();
    return runDeduped(metadataInFlight, async () => {
      try {
        const [projectList, details] = await Promise.allSettled([
          nexus.listProjects(),
          Promise.all([api.getWorkspaces(), api.getProfiles()]),
        ]);
        // Projects stand on their own: a failure in the details must not make
        // a populated installation look empty.
        if (projectList.status === 'rejected') {
          const cause: unknown = projectList.reason;
          setProjectsProblem({
            kind:
              cause instanceof NexusRequestError && cause.code === 'DATABASE_UNAVAILABLE'
                ? 'database'
                : 'unreachable',
            detail: cause instanceof Error ? cause.message : '',
          });
          throw cause;
        }
        const nextProjects = asArray<Project>(projectList.value);
        setProjectsProblem(null);
        setProjects((current) =>
          sameProjectSnapshot(current, nextProjects) ? current : nextProjects,
        );
        if (details.status === 'rejected') throw details.reason;
        const [workspaceList, profileList] = details.value;
        const nextWorkspaces = asArray<Workspace>(workspaceList);
        const nextProfiles = asArray<ProfileInfo>(profileList);

        setWorkspaces((current) =>
          sameIdList(current, nextWorkspaces, (item) => item.id || '') ? current : nextWorkspaces,
        );
        setProfiles((current) => {
          if (current.length !== nextProfiles.length) return nextProfiles;
          for (let i = 0; i < current.length; i += 1) {
            if (
              current[i].name !== nextProfiles[i].name ||
              current[i].provider !== nextProfiles[i].provider ||
              current[i].authenticated !== nextProfiles[i].authenticated
            ) {
              return nextProfiles;
            }
          }
          return current;
        });
        setError('');
      } catch (cause) {
        setError(cause instanceof Error ? cause.message : 'Unable to load Nexus data');
      } finally {
        setLoading(false);
      }
    });
  }, [refreshDirectory]);

  const refreshProviders = useCallback(() => {
    return runDeduped(providersInFlight, async () => {
      try {
        const providerList = await api.getProviders();
        const nextProviders = asArray<ProviderInfo>(providerList);
        setProviders((current) =>
          sameIdList(current, nextProviders, (item) => item.id || '') ? current : nextProviders,
        );
      } catch (cause) {
        setError(cause instanceof Error ? cause.message : 'Unable to load Nexus data');
      }
    });
  }, []);

  // Public entry point used by user actions (create/remove project, login,
  // explicit reloads): all lanes run in parallel and the fast result is
  // returned, so callers keep the previous `{ runtimes }` contract.
  const refreshGlobal = useCallback(async () => {
    const [, , runtimes] = await Promise.all([
      refreshMetadata(),
      refreshProviders(),
      refreshFast(),
    ]);
    return runtimes;
  }, [refreshFast, refreshMetadata, refreshProviders]);

  const refreshAgents = useCallback(async (projectId?: string | null) => {
    if (!projectId) {
      setAgents([]);
      return;
    }
    try {
      const list = await nexus.listAgents(projectId);
      const next = Array.isArray(list) ? list : [];
      const current = agentsRef.current;
      let changed = current.length !== next.length;
      if (!changed) {
        for (let i = 0; i < current.length; i += 1) {
          if (
            current[i].id !== next[i].id ||
            current[i].status !== next[i].status ||
            current[i].name !== next[i].name
          ) {
            changed = true;
            break;
          }
        }
      }
      if (changed) {
        setAgents(next);
        window.dispatchEvent(new CustomEvent('nexus:agents-changed', { detail: { projectId } }));
      }
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Unable to load Agents');
    }
  }, []);

  useEffect(() => {
    void refreshGlobal();
    const refreshWhenVisible = () => {
      if (!document.hidden) void refreshFast();
    };
    const refreshMetadataWhenVisible = () => {
      if (!document.hidden) void refreshMetadata();
    };
    const refreshProvidersWhenVisible = () => {
      if (!document.hidden) void refreshProviders();
    };
    const fastTimer = window.setInterval(refreshWhenVisible, FAST_POLL_MS);
    const metadataTimer = window.setInterval(refreshMetadataWhenVisible, METADATA_POLL_MS);
    const providersTimer = window.setInterval(refreshProvidersWhenVisible, PROVIDERS_POLL_MS);
    document.addEventListener('visibilitychange', refreshWhenVisible);
    document.addEventListener('visibilitychange', refreshMetadataWhenVisible);
    const stopListening = onProjectsChanged(() => void refreshMetadata());
    return () => {
      stopListening();
      window.clearInterval(fastTimer);
      window.clearInterval(metadataTimer);
      window.clearInterval(providersTimer);
      document.removeEventListener('visibilitychange', refreshWhenVisible);
      document.removeEventListener('visibilitychange', refreshMetadataWhenVisible);
    };
  }, [refreshFast, refreshGlobal, refreshMetadata, refreshProviders]);

  // An agent created elsewhere gets its name now, not at the next slow read.
  const unnamed = useRef(new Set<string>());
  useEffect(() => {
    const known = new Set(directory.agents.map((agent) => agent.id));
    const missing = runtimes
      .map((runtime) => runtime.agent_id)
      .filter((id): id is string => Boolean(id && !known.has(id) && !unnamed.current.has(id)));
    if (missing.length === 0) return;
    // Asked once per agent: internal workers never get an entry.
    missing.forEach((id) => unnamed.current.add(id));
    void refreshDirectory();
  }, [directory, refreshDirectory, runtimes]);

  return {
    projects,
    setProjects,
    agents,
    setAgents,
    workspaces,
    runtimes,
    reading,
    directory,
    refreshDirectory,
    providers,
    profiles,
    events,
    loading,
    error,
    projectsProblem,
    refreshMetadata,
    refreshGlobal,
    refreshAgents,
  };
}
