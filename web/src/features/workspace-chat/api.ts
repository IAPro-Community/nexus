import { request } from '../../api';

export type WorkspaceChatSession = {
  id: string;
  project_id: string;
  title: string;
  created_at: number;
  updated_at: number;
};

export type WorkspaceChatTurn = {
  sequence: number;
  session_id: string;
  turn_id: string;
  provider: string;
  account_id: string;
  runtime_id: string;
  native_session_id: string;
  prompt: string;
  response: string;
  outcome: 'pending' | 'completed' | 'incomplete' | 'cancelled' | 'unverified';
  stop_reason: string;
  created_at: number;
  finished_at: number;
};

export type PreparedWorkspaceTurn = {
  schemaVersion: 1;
  turnId: string;
  sessionId: string;
  provider: string;
  complexity: string;
  contextBudget: number;
  estimatedSkillTokens: number;
  estimatedContextOverBudget: boolean;
  skills: string[];
  continuationOwner: 'native-provider';
  dispatchAllowed: false;
};

const path = (projectId: string) =>
  `/api/v1/projects/${encodeURIComponent(projectId)}/workspace-chat`;

export const workspaceChatAPI = {
  list: (projectId: string, signal?: AbortSignal) =>
    request<{ sessions: WorkspaceChatSession[] }>(path(projectId), { signal }),
  create: (projectId: string, title: string) =>
    request<WorkspaceChatSession>(path(projectId), {
      method: 'POST',
      body: JSON.stringify({ title }),
    }),
  history: (projectId: string, sessionId: string, after = 0, signal?: AbortSignal) =>
    request<{ turns: WorkspaceChatTurn[]; next_cursor: number }>(
      `${path(projectId)}/${encodeURIComponent(sessionId)}/turns?after=${after}`,
      { signal },
    ),
  prepare: (projectId: string, sessionId: string, prompt: string, signal?: AbortSignal) =>
    request<PreparedWorkspaceTurn>(`${path(projectId)}/prepare`, {
      method: 'POST',
      signal,
      body: JSON.stringify({
        turn_id: crypto.randomUUID(),
        session_id: sessionId,
        provider: 'opencode',
        prompt,
      }),
    }),
};
