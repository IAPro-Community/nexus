import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { nexus } from '../../nexus/api';
import type { Agent, AgentDetail, RuntimeSession } from '../../types';

const SETTLE_MS = 2500;

/** Reads the stored sessions of each agent and says how many did not answer. */
export function useAgentSessions(agents: Agent[], runtimes: RuntimeSession[]) {
  const [details, setDetails] = useState<AgentDetail[]>([]);
  const [missing, setMissing] = useState(0);
  const [loading, setLoading] = useState(true);
  const request = useRef(0);

  const ids = useMemo(() => agents.map((agent) => agent.id), [agents]);
  // Agents and runtimes are polled: read again only when a session began or ended.
  const signature = [
    ...agents.map((agent) =>
      [agent.id, agent.status, agent.current_revision_id, agent.last_started_at].join(':'),
    ),
    ...runtimes
      .filter((runtime) => runtime.agent_id && ids.includes(runtime.agent_id))
      .map((runtime) => `${runtime.runtime_id}:${runtime.state}`)
      .sort(),
  ].join('|');

  const idsRef = useRef(ids);
  idsRef.current = ids;

  const reload = useCallback(async () => {
    const current = ++request.current;
    setLoading(true);
    const answers = await Promise.all(
      idsRef.current.map((id) => nexus.getAgent(id).catch(() => null)),
    );
    if (current !== request.current) return;
    const received = answers.filter((detail): detail is AgentDetail => Boolean(detail));
    setDetails(received);
    setMissing(answers.length - received.length);
    setLoading(false);
  }, []);

  const seen = useRef<string | null>(null);
  useEffect(() => {
    const changed = seen.current !== null && seen.current !== signature;
    seen.current = signature;
    void reload();
    if (!changed) return undefined;
    // The server writes the end only after it confirms that the process died.
    const timer = window.setTimeout(() => void reload(), SETTLE_MS);
    return () => window.clearTimeout(timer);
  }, [reload, signature]);

  useEffect(
    () => () => {
      request.current += 1;
    },
    [],
  );

  return { details, missing, loading, reload };
}
