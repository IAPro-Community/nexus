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
  prepared_json?: string;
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

export type WorkspaceChatState = {
  latest: WorkspaceChatTurn | null;
  profile: string;
  send_enabled: boolean;
  reason: string;
};

export type WorkspaceChatAdmission = {
  session_id: string;
  turn_id: string;
  runtime_id: string;
  reserved: boolean;
  admission_uncertain?: boolean;
};

const chatPath = (projectId: string, sessionId: string) =>
  `${path(projectId)}/${encodeURIComponent(sessionId)}`;

export const workspaceChatAPI = {
  state: (projectId: string, sessionId: string, signal?: AbortSignal) =>
    request<WorkspaceChatState>(`${chatPath(projectId, sessionId)}/state`, { signal }),
  turn: (projectId: string, sessionId: string, turnId: string, signal?: AbortSignal) =>
    request<WorkspaceChatTurn>(
      `${chatPath(projectId, sessionId)}/turns/${encodeURIComponent(turnId)}`,
      { signal },
    ),
  send: (projectId: string, sessionId: string, turnId: string, profile: string, prompt: string, signal?: AbortSignal) =>
    request<WorkspaceChatAdmission>(`${chatPath(projectId, sessionId)}/send`, {
      method: 'POST',
      signal,
      body: JSON.stringify({ turn_id: turnId, profile, prompt }),
    }),
  cancel: (projectId: string, sessionId: string, turnId: string, signal?: AbortSignal) =>
    request<{ turn_id: string; cancel_requested: boolean }>(
      `${chatPath(projectId, sessionId)}/turns/${encodeURIComponent(turnId)}/cancel`,
      { method: 'POST', signal },
    ),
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
