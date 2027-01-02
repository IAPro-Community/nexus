/* Nexus product API client (projects, agents, layouts, config). */

import { repeatable } from './repeatable';
import {
  Project,
  Agent,
  AgentMode,
  ExecutionRole,
  RuntimeExecutionRoleView,
  AgentProjectionPlanView,
  AgentProjectionApplyView,
  AgentProjectionDiscovery,
  AgentProjectionActivation,
  AgentProjectionEnforcement,
  AgentProjectionVerification,
  AgentDetail,
  RuntimeSession,
  AgentConfig,
  ConfigImpact,
  AgentRevision,
  MaestroCatalog,
  MaestroAdvice,
  MaestroStatus,
  SkillSyncPreview,
  NexusSystemInfo,
  ProviderAccount,
  ResourceAllocation,
  ProviderInfo,
  RegisteredProfile,
  HostSessionImportResult,
} from '../types';
import { request, setCSRFToken } from '../api';
let featureWriteChain: Promise<void> = Promise.resolve();
import type { ManagerProviderResource } from '../typeDefs/usage';
import { normalizeWorkPlan } from './workPlan';
import { missionAttentionQueryPath, type MissionAttentionFilter } from './missionAttentionModel';

export type SystemDoctorCheck = {
  id: string;
  status: 'PASS' | 'WARN' | 'FAIL' | 'SKIPPED' | string;
  summary: string;
  remediation?: string;
};

export type SystemDoctorReport = {
  schema: string;
  generated_at: string;
  version: string;
  os: string;
  arch: string;
  checks: SystemDoctorCheck[];
  providers: Record<
    string,
    { installed: boolean; version?: string; binary_path?: string; error?: string }
  >;
  credentials: { status: string; mechanism: string; reason?: string };
};

export type AgentObservation = {
  schema_version: number;
  agent_id: string;
  project_id: string;
  runtime_id?: string;
  generation_id?: string;
  provider?: string;
  process_state: 'UNKNOWN' | 'LIVE' | 'NOT_LIVE';
  runtime_state?: string;
  agent_state: 'unknown' | 'working' | 'blocked' | 'idle' | 'done' | 'error';
  signal_source: string;
  reason_code: string;
  attention_revision: number;
  observed_at?: string;
};

export type DurableActivityEvent = import('../app/activityModel').DurableActivityEvent;

export type NexusErrorPayload = {
  error?: string;
  code?: string;
  [key: string]: unknown;
};

export type AccountPreferences = {
  automatic_fallback: boolean;
  binding_min_remaining: number;
  switch_at_used_percent: number;
  preventive_switching: boolean;
};

export type ProfileMonitoringPolicy = {
  version: number;
  enabled: boolean;
  revision: number;
  updated_at?: string;
  updated_by?: string;
  history: Array<{
    revision: number;
    enabled: boolean;
    actor: string;
    changed_at: string;
  }>;
};

export type ProjectDeleteMode = 'detach' | 'stop_agents';

export type ProjectLiveAgentInfo = {
  id: string;
  name: string;
  provider?: string;
  profile?: string;
  runtime_id: string;
  status?: string;
};

export type ProjectDeleteResult = {
  status: string;
  project_id: string;
  mode: string;
  stopped_agents?: string[];
  detached_agents?: string[];
};

export function setNexusCSRF(token: string) {
  setCSRFToken(token);
}

export { NexusRequestError as NexusAPIError } from '../api';

/** A paired remote device as listed by GET /api/v1/remote/devices. */
export interface RemoteDevice {
  device_id: string;
  label: string;
  kind: string;
  paired_at: string;
  last_seen_at: string;
  expires_at: string;
}

/** Agents opened in Nexus that need a look, from GET /api/v1/agents/summary. */
export interface AgentSummary {
  /** Agents that wait for an answer. */
  waiting: RuntimeSession[];
  /** Missions that wait for a decision. */
  missions: number;
  /** Project route for each mission, newest first. */
  mission_targets: MissionTarget[];
  /** Ended their work and did not start again; newest first. */
  finished: FinishedAgent[];
  /** The tightest account in use, only when it is running low. */
  account?: LowAccount;
}

export interface MissionTarget {
  mission_id: string;
  project_id: string;
}

export interface FinishedAgent {
  key: string;
  runtime_id: string;
  /** Whether the runtime session host is still live. */
  runtime_open: boolean;
  /** Provider for a finished runtime that is no longer in the active list. */
  provider_id?: string;
  project_id: string;
  project_name: string;
  title: string;
  failed: boolean;
  finished_at: string;
}

export interface LowAccount {
  provider: string;
  profile: string;
  /** Absent when the provider blocks the account without giving a number. */
  remaining_percent?: number;
  reset_at?: string;
}

/** Web Push state exposed by GET /api/v1/push/state. */
export interface PushState {
  enabled: boolean;
  public_key: string;
  subscriptions: number;
  role?: 'controller' | 'viewer';
  /** This session came through Nexus Connect. */
  connect_device?: boolean;
  /** That phone already gets the notifications at the fixed address. */
  connect_subscribed?: boolean;
}

/** A browser push subscription serialized for the Nexus store. */
export interface PushSubscriptionPayload {
  endpoint: string;
  keys: { p256dh: string; auth: string };
  language?: string;
  include_question?: boolean;
  /** Yes and No on the notice; only counts together with include_question. */
  answer_from_notice?: boolean;
}

export type WorkspaceChatSession = {
  id: string;
  project_id: string;
  title: string;
  provider: string;
  profile?: string;
  model?: string;
  execution_mode?: 'SAFE' | 'YOLO' | string;
  /** The external Maestro classifies each message before the agent gets it. */
  via_maestro?: boolean;
  status: 'READY' | 'BLOCKED' | string;
  created_at: string;
  updated_at: string;
  /** In-flight run of this thread, when one is QUEUED/RUNNING. */
  active_run?: WorkspaceChatRunView;
  /** The part of a message a search found. */
  snippet?: string;
};

export type SearchDirectory = {
  agents: {
    id: string;
    name: string;
    role?: string;
    status: string;
    project_id: string;
    project_name: string;
  }[];
  conversations: {
    id: string;
    title: string;
    project_id: string;
    project_name: string;
    updated_at: string;
  }[];
};

export type WorkspaceChatResolvedResource = {
  provider: string;
  profile: string;
  model?: string;
  display_name?: string;
  source: 'explicit_profile' | 'explicit_provider' | 'scheduler' | 'none' | string;
  eligible: boolean;
  execution_mode: 'SAFE' | 'YOLO' | string;
  reason?: string;
  /** Absent while the Maestro experiment is off on the server. */
  maestro?: 'ready' | 'unavailable' | string;
  /** Model names worth offering for this account. */
  models?: string[] | null;
  /** Accounts that can run this turn when chosen by hand. */
  alternatives?: { provider: string; profile: string }[] | null;
};

export type WorkspaceChatTurn = {
  id: string;
  session_id: string;
  sequence: number;
  role: 'USER' | 'ASSISTANT' | 'SYSTEM' | string;
  content: string;
  kind?: string;
  payload_json?: string;
  created_at: string;
};

export type WorkspaceChatPromotionStep = {
  id: string;
  title: string;
  goal: string;
  role?: string;
  dependencies?: string[];
  status: 'PENDING' | 'RUNNING' | 'DONE' | 'FAILED' | 'SKIPPED' | string;
  provider?: string;
  profile?: string;
  output?: string;
  error?: string;
};

export type WorkspaceChatPromotion = {
  id: string;
  session_id: string;
  project_id: string;
  goal: string;
  prefer_provider?: string;
  steps?: WorkspaceChatPromotionStep[];
  status: 'PREPARED' | 'RUNNING' | 'COMPLETED' | 'PARTIAL' | 'FAILED' | 'CANCELED' | string;
  error?: string;
  synthesis?: string;
  created_at: string;
  updated_at: string;
};

export type WorkspaceChatPromotionProposal = {
  title: string;
  description: string;
  archetype?: string;
  reasoning?: string;
  steps: Array<{
    id: string;
    title: string;
    goal: string;
    role?: string;
    dependencies?: string[];
    permissions?: string;
  }>;
  limits?: Record<string, string>;
  cost?: { known: boolean; note?: string };
};

export type WorkspaceChatRunView = {
  id: string;
  session_id: string;
  user_turn_id: string;
  seq: number;
  status: 'QUEUED' | 'RUNNING' | 'COMPLETED' | 'FAILED' | 'CANCELLED' | string;
  agent_id?: string;
  provider?: string;
  profile?: string;
  model?: string;
  execution_mode?: 'SAFE' | 'YOLO' | string;
  runtime_id?: string;
  error?: string;
  /** What a turn without a terminal printed so far; only while it runs. */
  progress?: string;
  created_at: string;
  updated_at: string;
};

export const nexus = {
  /** `q` also looks inside the messages; `limit` brings older conversations. */
  listWorkspaceChatSessions: (projectId: string, options?: { q?: string; limit?: number }) => {
    const query = new URLSearchParams();
    if (options?.q) query.set('q', options.q);
    if (options?.limit) query.set('limit', String(options.limit));
    return request<WorkspaceChatSession[]>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions${query.size ? `?${query}` : ''}`,
    );
  },
  createWorkspaceChatSession: (
    projectId: string,
    title?: string,
    provider?: string,
    controls?: {
      profile?: string;
      model?: string;
      execution_mode?: string;
      via_maestro?: boolean;
    },
  ) => {
    const body = {
      title,
      provider,
      ...(controls?.profile ? { profile: controls.profile } : {}),
      ...(controls?.model ? { model: controls.model } : {}),
      ...(controls?.execution_mode ? { execution_mode: controls.execution_mode } : {}),
      ...(controls?.via_maestro ? { via_maestro: true } : {}),
    };
    return repeatable(JSON.stringify(['chat', projectId, body]), (requestId) =>
      request<WorkspaceChatSession>(`/api/v1/projects/${projectId}/workspace-chat/sessions`, {
        method: 'POST',
        body: JSON.stringify({ ...body, request_id: requestId }),
      }),
    );
  },
  getWorkspaceChatSession: (projectId: string, sessionId: string) =>
    request<WorkspaceChatSession>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}`,
    ),
  renameWorkspaceChatSession: (projectId: string, sessionId: string, title: string) =>
    request<WorkspaceChatSession>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}`,
      { method: 'PATCH', body: JSON.stringify({ title }) },
    ),
  updateWorkspaceChatSessionControls: (
    projectId: string,
    sessionId: string,
    controls: {
      provider?: string;
      profile?: string;
      model?: string;
      execution_mode?: 'SAFE' | 'YOLO';
      via_maestro?: boolean;
    },
  ) =>
    request<WorkspaceChatSession>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}`,
      { method: 'PATCH', body: JSON.stringify(controls) },
    ),
  resolveWorkspaceChatResource: (
    projectId: string,
    sessionId: string,
    controls: {
      provider?: string;
      profile?: string;
      model?: string;
      execution_mode?: 'SAFE' | 'YOLO';
      content?: string;
    },
  ) =>
    request<WorkspaceChatResolvedResource>(
      sessionId
        ? `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/resolve`
        : `/api/v1/projects/${projectId}/workspace-chat/resolve`,
      { method: 'POST', body: JSON.stringify(controls) },
    ),
  deleteWorkspaceChatSession: (projectId: string, sessionId: string) =>
    request<{ deleted: boolean }>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}`,
      { method: 'DELETE' },
    ),
  listWorkspaceChatTurns: (projectId: string, sessionId: string) =>
    request<WorkspaceChatTurn[]>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/turns`,
    ),
  appendWorkspaceChatTurn: (projectId: string, sessionId: string, content: string) =>
    request<WorkspaceChatTurn>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/turns`,
      { method: 'POST', body: JSON.stringify({ content }) },
    ),
  /** Names of the agents and conversations of every project. */
  searchDirectory: () => request<SearchDirectory>('/api/v1/search/directory'),
  startWorkspaceChatRun: (
    projectId: string,
    sessionId: string,
    content: string,
    idempotencyKey: string,
    preferProvider?: string,
    signal?: AbortSignal,
    executionMode?: string,
    controls?: {
      preferProfile?: string;
      preferModel?: string;
      attachmentIds?: string[];
      viaMaestro?: boolean;
    },
  ) =>
    request<WorkspaceChatRunView>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/run`,
      {
        method: 'POST',
        body: JSON.stringify({
          content,
          idempotency_key: idempotencyKey,
          // Empty means "automatic"; leaving it out means "as saved".
          prefer_provider: preferProvider,
          prefer_profile: controls?.preferProfile,
          prefer_model: controls?.preferModel,
          ...(controls?.attachmentIds?.length ? { attachment_ids: controls.attachmentIds } : {}),
          ...(executionMode ? { execution_mode: executionMode } : {}),
          via_maestro: controls?.viaMaestro,
        }),
        signal,
      },
    ),
  /** A second opinion: another agent reads the changes and answers. */
  consultAgent: (
    projectId: string,
    body: {
      requester_agent_id: string;
      target_agent_id: string;
      question: string;
      worktree: string;
      title: string;
    },
  ) =>
    repeatable(JSON.stringify(['consult', projectId, body]), (requestId) =>
      request<WorkspaceChatRunView>(`/api/v1/projects/${projectId}/consultations`, {
        method: 'POST',
        body: JSON.stringify({ ...body, request_id: requestId }),
      }),
    ),
  getWorkspaceChatRun: (projectId: string, sessionId: string, runId: string) =>
    request<WorkspaceChatRunView>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/runs/${runId}`,
    ),
  cancelWorkspaceChatRun: (projectId: string, sessionId: string, runId: string) =>
    request<WorkspaceChatRunView>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/runs/${runId}/cancel`,
      { method: 'POST', body: JSON.stringify({}) },
    ),
  proposeWorkspaceChatTeam: (
    projectId: string,
    sessionId: string,
    goal: string,
    idempotencyKey: string,
    preferProvider?: string,
  ) =>
    request<{ promotion: WorkspaceChatPromotion; proposal: WorkspaceChatPromotionProposal }>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/promote`,
      {
        method: 'POST',
        body: JSON.stringify({
          goal,
          idempotency_key: idempotencyKey,
          ...(preferProvider ? { prefer_provider: preferProvider } : {}),
        }),
      },
    ),
  approveWorkspaceChatTeam: (
    projectId: string,
    sessionId: string,
    promotionId: string,
    goal: string,
  ) =>
    request<WorkspaceChatPromotion>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/promote/${promotionId}/approve`,
      { method: 'POST', body: JSON.stringify({ goal }) },
    ),
  cancelWorkspaceChatTeam: (projectId: string, sessionId: string, promotionId: string) =>
    request<WorkspaceChatPromotion>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/promote/${promotionId}/cancel`,
      { method: 'POST', body: JSON.stringify({}) },
    ),
  getWorkspaceChatTeamPromotion: (projectId: string, sessionId: string, promotionId: string) =>
    request<WorkspaceChatPromotion>(
      `/api/v1/projects/${projectId}/workspace-chat/sessions/${sessionId}/promote/${promotionId}`,
    ),
  // Chat no longer depends on the Maestro Bridge: the prepare endpoint stays
  // server-side only for tooling; the web client sends turns through /run.
  listProviderInstallations: () => request<ProviderInfo[]>('/api/v1/providers'),
  /** Runs the vendor's installer in a project terminal; the command is fixed server-side. */
  installProvider: (provider: string, projectId: string) =>
    request<{ runtime: RuntimeSession }>(
      `/api/v1/providers/${encodeURIComponent(provider)}/install`,
      { method: 'POST', body: JSON.stringify({ project_id: projectId, confirm: true }) },
    ),
  registerProvider: (provider: string, profile?: string) =>
    request<{
      profile: RegisteredProfile;
      state: string;
      auth_source?: {
        origin?: string;
        linked_at?: string;
        account_id_hash?: string;
        plan?: string;
      } | null;
    }>('/api/v1/providers', {
      method: 'POST',
      body: JSON.stringify({ provider, profile }),
    }),
  importHostSessions: () =>
    request<{ results: HostSessionImportResult[] }>('/api/v1/profiles/import-host-sessions', {
      method: 'POST',
      body: '{}',
    }),
  requestDesktopCommand: (action: string) =>
    request<{ status: string; action: string }>('/api/v1/desktop/commands', {
      method: 'POST',
      body: JSON.stringify({ action }),
    }),
  listProjects: () => request<Project[]>('/api/v1/projects'),
  listProjectSummaries: () =>
    request<import('../types').ProjectAgentSummary[]>('/api/v1/projects/summaries'),
  createProject: (path: string, name?: string) =>
    request<Project>('/api/v1/projects', { method: 'POST', body: JSON.stringify({ path, name }) }),
  getProject: (id: string) =>
    request<{ project: Project; layout: string; revision?: number }>(`/api/v1/projects/${id}`),
  updateProject: (id: string, data: Partial<Project>) =>
    request<Project>(`/api/v1/projects/${id}`, { method: 'PATCH', body: JSON.stringify(data) }),
  deleteProject: (id: string, options?: { mode?: ProjectDeleteMode }) => {
    const query = options?.mode ? `?mode=${encodeURIComponent(options.mode)}` : '';
    return request<ProjectDeleteResult>(`/api/v1/projects/${id}${query}`, { method: 'DELETE' });
  },
  getLayout: (projectId: string) =>
    request<{ layout: string; revision?: number; record?: unknown }>(
      `/api/v1/projects/${projectId}/layout`,
    ),
  getContextReadiness: (projectId: string) =>
    request<import('../types').ContextReadiness>(`/api/v1/projects/${projectId}/context`),
  prepareContext: (projectId: string, createContext = false) =>
    request<import('../types').ContextReadiness>(`/api/v1/projects/${projectId}/context/prepare`, {
      method: 'POST',
      body: JSON.stringify({ create_context: createContext }),
    }),
  getProjectIntelligence: (projectId: string) =>
    request<import('../types').ProjectIntelligenceView>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/project-intelligence`,
    ),
  requestProjectIntelligenceScan: (projectId: string) =>
    request<import('../types').ProjectIntelligenceScan>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/project-intelligence/scans`,
      { method: 'POST', body: '{}' },
    ),
  listComposerSessions: (projectId: string) =>
    request<import('../types').ComposerSession[]>(
      `/api/v1/projects/${projectId}/composer-sessions`,
    ),
  listComposerSkillCatalog: (projectId: string, query = '') => {
    const suffix = query.trim() ? `?q=${encodeURIComponent(query.trim())}` : '';
    return request<import('../types').ComposerSkillCatalogItem[]>(
      `/api/v1/projects/${projectId}/skills${suffix}`,
    );
  },
  createComposerSessionWithMode: (
    projectId: string,
    goal: string,
    inputMode: 'IDEA' | 'EXISTING_PROMPT',
    sourcePrompt?: string,
    interviewMode: 'QUICK' | 'STANDARD' | 'DEEP' = 'STANDARD',
    signal?: AbortSignal,
  ) =>
    request<import('../types').ComposerSessionView>(
      `/api/v1/projects/${projectId}/composer-sessions`,
      {
        method: 'POST',
        body: JSON.stringify({
          goal,
          input_mode: inputMode,
          interview_mode: interviewMode,
          source_prompt: sourcePrompt || '',
        }),
        signal,
      },
    ),
  getComposerSession: (id: string) =>
    request<import('../types').ComposerSessionView>(`/api/v1/composer-sessions/${id}`),
  deleteComposerSession: (id: string, expectedRevision: number) =>
    request<{ deleted: boolean }>(
      `/api/v1/composer-sessions/${encodeURIComponent(id)}?expected_revision=${expectedRevision}`,
      { method: 'DELETE' },
    ),
  addComposerTurn: (
    id: string,
    content: string,
    expectedRevision?: number,
    attachments?: Array<{
      id: string;
      name?: string;
      mimeType?: string;
      url?: string;
      size?: number;
    }>,
    signal?: AbortSignal,
  ) =>
    request<import('../types').ComposerSessionView>(`/api/v1/composer-sessions/${id}/turns`, {
      method: 'POST',
      body: JSON.stringify({
        content,
        expected_revision: expectedRevision,
        attachments: attachments || undefined,
      }),
      signal,
    }),
  uploadRuntimeAttachment: async (runtimeId: string, file: File, signal?: AbortSignal) => {
    const { getCSRFToken, getDesktopAuthToken, getDesktopBaseUrl, NexusRequestError } =
      await import('../api');
    const headers: Record<string, string> = { Accept: 'application/json' };
    const csrf = getCSRFToken();
    if (csrf) headers['X-CSRF-Token'] = csrf;
    const auth = getDesktopAuthToken();
    if (auth) headers['Authorization'] = `Bearer ${auth}`;
    const form = new FormData();
    form.append('file', file);
    const base = getDesktopBaseUrl();
    const path = `/api/v1/runtimes/${encodeURIComponent(runtimeId)}/attachments`;
    const res = await fetch(base ? `${base}${path}` : path, {
      method: 'POST',
      headers,
      body: form,
      signal,
      credentials: 'include',
    });
    if (!res.ok) {
      const errBody = (await res.json().catch(() => ({ error: res.statusText }))) as {
        error?: string;
      };
      throw new NexusRequestError(res.status, errBody, errBody.error || `HTTP ${res.status}`);
    }
    return res.json() as Promise<{
      id: string;
      name: string;
      path: string;
      mime_type: string;
      size_bytes: number;
      kind: 'image' | 'text';
    }>;
  },
  uploadComposerAttachment: async (sessionId: string, file: File, signal?: AbortSignal) => {
    const { getCSRFToken, getDesktopAuthToken, getDesktopBaseUrl, NexusRequestError } =
      await import('../api');
    const headers: Record<string, string> = { Accept: 'application/json' };
    const csrf = getCSRFToken();
    if (csrf) headers['X-CSRF-Token'] = csrf;
    const auth = getDesktopAuthToken();
    if (auth) headers['Authorization'] = `Bearer ${auth}`;
    const form = new FormData();
    form.append('file', file);
    const base = getDesktopBaseUrl();
    const path = `/api/v1/composer-sessions/${sessionId}/attachments`;
    const res = await fetch(base ? `${base}${path}` : path, {
      method: 'POST',
      headers,
      body: form,
      signal,
      credentials: 'include',
    });
    if (!res.ok) {
      const errBody = (await res.json().catch(() => ({ error: res.statusText }))) as {
        error?: string;
      };
      throw new NexusRequestError(res.status, errBody, errBody.error || `HTTP ${res.status}`);
    }
    return res.json() as Promise<{
      id: string;
      name: string;
      mime_type: string;
      size: number;
    }>;
  },
  updateComposerSkillState: (id: string, skillId: string, state: string) =>
    request<import('../types').ComposerSessionView>(
      `/api/v1/composer-sessions/${id}/skills/${encodeURIComponent(skillId)}`,
      { method: 'PATCH', body: JSON.stringify({ state }) },
    ),
  selectComposerSkill: (id: string, skillId: string) =>
    request<import('../types').ComposerSessionView>(`/api/v1/composer-sessions/${id}/skills`, {
      method: 'POST',
      body: JSON.stringify({ skill_id: skillId }),
    }),
  finalizeComposerSession: (id: string, skillIds: string[] = [], confirmGaps = false) =>
    request<import('../types').PromptArtifact>(`/api/v1/composer-sessions/${id}/finalize`, {
      method: 'POST',
      body: JSON.stringify({ skill_ids: skillIds, confirm_gaps: confirmGaps }),
    }),
  refineComposerArtifact: (id: string, refinementGoal?: string) =>
    request<import('../types').PromptArtifact>(`/api/v1/composer-sessions/${id}/refine`, {
      method: 'POST',
      body: JSON.stringify({ goal: refinementGoal || '' }),
    }),
  resolveComposerUnknown: (
    id: string,
    unknownId: string,
    answer: string,
    status: string,
    expectedRevision?: number,
  ) =>
    request<import('../types').ComposerSessionView>(
      `/api/v1/composer-sessions/${id}/unknowns/${encodeURIComponent(unknownId)}/resolve`,
      {
        method: 'POST',
        body: JSON.stringify({ answer, status, expected_revision: expectedRevision }),
      },
    ),
  attachComposerContext: (id: string, path: string, expectedRevision?: number) =>
    request<import('../types').ComposerSessionView>(`/api/v1/composer-sessions/${id}/context`, {
      method: 'POST',
      body: JSON.stringify({ path, expected_revision: expectedRevision }),
    }),
  detachComposerContext: (id: string, path: string, expectedRevision?: number) =>
    request<import('../types').ComposerSessionView>(
      `/api/v1/composer-sessions/${id}/context/remove`,
      {
        method: 'POST',
        body: JSON.stringify({ path, expected_revision: expectedRevision }),
      },
    ),
  materializePromptArtifact: async (id: string, owner?: 'MAESTRO') =>
    normalizeWorkPlan(
      await request<import('../types').WorkPlan>(
        `/api/v1/prompt-artifacts/${id}/flow${owner === 'MAESTRO' ? '?execution_owner=MAESTRO' : ''}`,
        {
          method: 'POST',
        },
      ),
    ),
  saveLayout: (projectId: string, layout: string, revision?: number) =>
    request<{ status: string; revision?: number; layout?: string }>(
      `/api/v1/projects/${projectId}/layout`,
      {
        method: 'PUT',
        body: JSON.stringify({ layout, revision }),
      },
    ),

  listAgentModes: () => request<AgentMode[]>('/api/v1/agent-modes'),
  listExecutionRoles: () => request<ExecutionRole[]>('/api/v1/execution-roles'),
  getRuntimeExecutionRole: (runtimeId: string) =>
    request<RuntimeExecutionRoleView>(
      `/api/v1/runtimes/${encodeURIComponent(runtimeId)}/execution-role`,
    ),
  setRuntimeExecutionRole: (runtimeId: string, roleId: string) =>
    request<RuntimeExecutionRoleView>(
      `/api/v1/runtimes/${encodeURIComponent(runtimeId)}/execution-role`,
      {
        method: 'POST',
        body: JSON.stringify({ role_id: roleId }),
      },
    ),
  planAgentProjection: (runtimeId: string) =>
    request<AgentProjectionPlanView>('/api/v1/agent-projections/plan', {
      method: 'POST',
      body: JSON.stringify({ runtime_id: runtimeId }),
    }),
  applyAgentProjection: (runtimeId: string) =>
    request<AgentProjectionApplyView>('/api/v1/agent-projections/apply', {
      method: 'POST',
      body: JSON.stringify({ runtime_id: runtimeId }),
    }),
  probeAgentProjectionDiscovery: (runtimeId: string) =>
    request<AgentProjectionDiscovery>('/api/v1/agent-projections/discovery', {
      method: 'POST',
      body: JSON.stringify({ runtime_id: runtimeId }),
    }),
  probeAgentProjectionActivation: (runtimeId: string, confirmExternalExecution = false) =>
    request<AgentProjectionActivation>('/api/v1/agent-projections/activation', {
      method: 'POST',
      body: JSON.stringify({
        runtime_id: runtimeId,
        confirm_external_execution: confirmExternalExecution,
      }),
    }),
  probeAgentProjectionEnforcement: (runtimeId: string, confirmExternalExecution = false) =>
    request<AgentProjectionEnforcement>('/api/v1/agent-projections/enforcement', {
      method: 'POST',
      body: JSON.stringify({
        runtime_id: runtimeId,
        confirm_external_execution: confirmExternalExecution,
      }),
    }),
  verifyAgentProjection: (receiptId: string) =>
    request<AgentProjectionVerification>(
      `/api/v1/agent-projections/${encodeURIComponent(receiptId)}/verify`,
      { method: 'POST', body: '{}' },
    ),
  removeAgentProjection: (receiptId: string) =>
    request<{ status: string }>(`/api/v1/agent-projections/${encodeURIComponent(receiptId)}`, {
      method: 'DELETE',
    }),
  listAgents: (projectId: string) => request<Agent[]>(`/api/v1/projects/${projectId}/agents`),
  listAgentGroups: (projectId: string) =>
    request<import('../types').AgentGroup[]>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/agent-groups`,
    ),
  getChallengeComparison: (projectId: string, groupId: string) =>
    request<import('../types').ChallengeView>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/agent-groups/${encodeURIComponent(groupId)}/comparison`,
    ),
  createAgentGroup: (
    projectId: string,
    group: Pick<import('../types').AgentGroup, 'name' | 'task' | 'worktree' | 'feature'>,
  ) =>
    request<import('../types').AgentGroup>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/agent-groups`,
      {
        method: 'POST',
        body: JSON.stringify(group),
      },
    ),
  updateAgentGroup: (projectId: string, group: import('../types').AgentGroup) =>
    request<import('../types').AgentGroup>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/agent-groups/${encodeURIComponent(group.id)}`,
      {
        method: 'PUT',
        body: JSON.stringify({
          name: group.name,
          task: group.task,
          worktree: group.worktree,
          feature: group.feature,
          agent_ids: group.agent_ids,
        }),
      },
    ),
  deleteAgentGroup: (projectId: string, groupId: string) =>
    request<{ status: string }>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/agent-groups/${encodeURIComponent(groupId)}`,
      { method: 'DELETE' },
    ),
  createAgent: (projectId: string, name: string, role?: string) =>
    repeatable(JSON.stringify(['agent', projectId, name, role]), (requestId) =>
      request<Agent>(`/api/v1/projects/${projectId}/agents`, {
        method: 'POST',
        body: JSON.stringify({ name, role, request_id: requestId }),
      }),
    ),
  getAgent: (id: string) => request<AgentDetail>(`/api/v1/agents/${id}`),
  getAgentObservation: (projectId: string, agentId: string) =>
    request<AgentObservation>(
      `/api/v1/agents/${encodeURIComponent(agentId)}/explain?project_id=${encodeURIComponent(projectId)}`,
    ),
  waitForAgentState: (
    projectId: string,
    agentId: string,
    until: Exclude<AgentObservation['agent_state'], 'unknown'>,
    waitMs = 0,
    afterRevision = 0,
    afterGeneration = '',
    signal?: AbortSignal,
  ) =>
    request<{
      matched: boolean;
      timed_out: boolean;
      generation_changed: boolean;
      observation: AgentObservation;
    }>(
      `/api/v1/agents/${encodeURIComponent(agentId)}/wait?project_id=${encodeURIComponent(projectId)}&until=${encodeURIComponent(until)}&wait_ms=${Math.max(0, Math.min(15000, Math.trunc(waitMs)))}&after_revision=${Math.max(0, Math.trunc(afterRevision))}&after_generation=${encodeURIComponent(afterGeneration)}`,
      { signal },
    ),
  getRuntimeHealth: (runtimeId: string) =>
    request<import('../types').RuntimeHealth>(
      `/api/v1/runtimes/${encodeURIComponent(runtimeId)}/health`,
    ),
  getDirectorAgent: (projectId: string, agentId: string) =>
    request<import('../types').DirectorAgentProjection>(
      `/api/v1/agents/${encodeURIComponent(agentId)}/director?project_id=${encodeURIComponent(projectId)}`,
    ),
  // Director CANCEL: the panel's one verified mutation (verified agent stop).
  cancelDirectorAgent: (projectId: string, agentId: string) =>
    request<{ status: string; agent_id: string }>(
      `/api/v1/agents/${encodeURIComponent(agentId)}/director?project_id=${encodeURIComponent(projectId)}`,
      { method: 'POST', body: JSON.stringify({ action: 'CANCEL' }) },
    ),
  getDirectorFleet: (projectId: string) =>
    request<import('../types').DirectorFleetProjection>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/director`,
    ),
  deleteAgent: (id: string) =>
    request<{ status: string }>(`/api/v1/agents/${id}`, { method: 'DELETE' }),
  startAgent: (id: string) =>
    request<{ runtime: RuntimeSession }>(`/api/v1/agents/${id}/start`, {
      method: 'POST',
      body: '{}',
    }),
  stopAgent: (id: string) =>
    request<{ status: string }>(`/api/v1/agents/${id}/stop`, { method: 'POST', body: '{}' }),
  recoverAgent: (id: string) =>
    request<{ runtime: RuntimeSession }>(`/api/v1/agents/${id}/recover`, {
      method: 'POST',
      body: '{}',
    }),
  askAgent: (
    id: string,
    prompt: string,
    startIfNeeded = false,
    skillIds?: string[],
    prepared?: { projectId: string; contextFingerprintId: string },
    /** Same ID on a repeat: the computer delivers it at most once. */
    requestId?: string,
  ) => {
    const body: Record<string, unknown> = { prompt, start_if_needed: startIfNeeded };
    if (skillIds && skillIds.length > 0) {
      body.skill_ids = skillIds;
      body.scope = 'NEXT_PROMPT';
    }
    if (prepared) {
      body.project_id = prepared.projectId;
      body.context_fingerprint_id = prepared.contextFingerprintId;
    }
    const send = (key: string) =>
      request<{ agent_id: string; runtime_id: string; started: boolean; accepted: boolean }>(
        `/api/v1/agents/${id}/ask`,
        { method: 'POST', body: JSON.stringify({ ...body, request_id: key }) },
      );
    // A screen that keeps the text across reloads keeps its own ID with it.
    return requestId
      ? send(requestId)
      : repeatable(JSON.stringify(['ask', id, body]), send, { refuseReplay: true });
  },
  startProjectShell: (
    projectId: string,
    options?: {
      slot_id?: string;
      title?: string;
      cwd?: string;
      startup_command?: string;
      restore_snapshot?: boolean;
    },
  ) =>
    request<{ runtime: RuntimeSession; restored_cwd?: string }>(
      `/api/v1/projects/${projectId}/shell`,
      {
        method: 'POST',
        body: JSON.stringify(options || {}),
      },
    ),

  // Agent config (Gate 3)
  getAgentConfig: (id: string) =>
    request<{ config: AgentConfig; revision: string; revisions: AgentRevision[] }>(
      `/api/v1/agents/${id}/config`,
    ),
  applyAgentConfig: (id: string, config: AgentConfig) =>
    request<{ impact: ConfigImpact }>(`/api/v1/agents/${id}/config/apply`, {
      method: 'POST',
      body: JSON.stringify(config),
    }),
  previewAgentConfig: (id: string, config: AgentConfig) =>
    request<{ impact: ConfigImpact }>(`/api/v1/agents/${id}/config/impact`, {
      method: 'POST',
      body: JSON.stringify(config),
    }),

  // Resource Scheduler (Gate 5)
  listResources: () =>
    request<{ accounts: ProviderAccount[]; policy: string; can_control?: boolean }>(
      '/api/v1/resources',
    ),
  listManagerResources: () =>
    request<{ accounts: ManagerProviderResource[]; policy: string; can_control?: boolean }>(
      '/api/v1/resources',
    ),
  refreshResources: (provider?: string, profile?: string) =>
    request<{
      accounts: ProviderAccount[];
      policy: string;
      refreshed?: boolean;
      can_control?: boolean;
    }>('/api/v1/resources/refresh', {
      method: 'POST',
      body: JSON.stringify({ provider, profile }),
    }),
  setDefaultProfile: (provider: string, profile: string) =>
    request<{ status: string; provider: string; profile: string }>('/api/v1/profiles/default', {
      method: 'POST',
      body: JSON.stringify({ provider, profile }),
    }),
  getProfileMonitoringPolicy: (provider: string, profile: string) =>
    request<ProfileMonitoringPolicy>(
      `/api/v1/profiles/monitoring?provider=${encodeURIComponent(provider)}&profile=${encodeURIComponent(profile)}`,
    ),
  setProfileMonitoringPolicy: (
    provider: string,
    profile: string,
    enabled: boolean,
    expectedRevision: number,
  ) =>
    request<ProfileMonitoringPolicy>('/api/v1/profiles/monitoring', {
      method: 'PUT',
      body: JSON.stringify({
        provider,
        profile,
        enabled,
        expected_revision: expectedRevision,
      }),
    }),
  deleteProfile: (provider: string, profile: string) =>
    request<{ status: string; deleted: boolean }>(
      `/api/v1/profiles?provider=${encodeURIComponent(provider)}&profile=${encodeURIComponent(profile)}`,
      {
        method: 'DELETE',
      },
    ),
  getAccountPreferences: () => request<AccountPreferences>('/api/v1/accounts/preferences'),
  setAccountPreferences: (prefs: Partial<AccountPreferences>) =>
    request<AccountPreferences>('/api/v1/accounts/preferences', {
      method: 'PUT',
      body: JSON.stringify(prefs),
    }),
  // Includes provider-scoped terminal runtimes that dashboards normally hide.
  getAllRuntimes: () => request<RuntimeSession[]>('/api/v1/runtimes?scope=all'),
  logoutProfile: (provider: string, profile: string) =>
    request<{ status: string; logged_out: boolean; error?: string }>('/api/v1/profiles/logout', {
      method: 'POST',
      body: JSON.stringify({ provider, profile }),
    }),
  selectResource: (agentId: string, provider: string, profile: string, policy = 'MANUAL') =>
    request<ResourceAllocation>('/api/v1/resources/select', {
      method: 'POST',
      body: JSON.stringify({ provider, profile, policy, agent_id: agentId }),
    }),

  // Maestro Assist (Gate 6)
  setFeature: (
    feature: string,
    enabled: boolean,
    options: { resumePendingSchedules?: boolean; confirmPendingWork?: boolean } = {},
  ) => {
    const write = featureWriteChain.then(() =>
      request<unknown>('/api/v1/system/features', {
        method: 'PUT',
        body: JSON.stringify({
          feature,
          enabled,
          ...(options.resumePendingSchedules ? { resume_pending_schedules: true } : {}),
          ...(options.confirmPendingWork ? { confirm_pending_work: true } : {}),
        }),
      }),
    );
    featureWriteChain = write.then(
      () => undefined,
      () => undefined,
    );
    return write;
  },
  resetFeatures: () => {
    const write = featureWriteChain.then(() =>
      request<unknown>('/api/v1/system/features', { method: 'DELETE' }),
    );
    featureWriteChain = write.then(
      () => undefined,
      () => undefined,
    );
    return write;
  },
  getMaestroStatus: () => request<MaestroStatus>('/api/v1/maestro'),
  getMaestroCatalog: () => request<MaestroCatalog>('/api/v1/maestro/catalog'),
  previewMaestroSync: () =>
    request<SkillSyncPreview>('/api/v1/maestro/sync/preview', {
      method: 'POST',
      body: '{}',
    }),
  applyMaestroSync: (preview: SkillSyncPreview) =>
    request<SkillSyncPreview>('/api/v1/maestro/sync', {
      method: 'POST',
      body: JSON.stringify(preview),
    }),
  getMaestroAdvice: (projectId: string, agentId?: string, intent?: string) =>
    request<MaestroAdvice>('/api/v1/maestro/advice', {
      method: 'POST',
      body: JSON.stringify({ project_id: projectId, agent_id: agentId, intent }),
    }),

  // System Updates
  getSystemInfo: () => request<NexusSystemInfo>('/api/v1/system/info'),
  // Shared SDK owner client transport: authenticated, CSRF-aware, no retry.
  remoteOwnerRequest: (path: string, init: RequestInit) => request<unknown>(path, init),
  getSystemDoctor: () => request<SystemDoctorReport>('/api/v1/system/doctor'),
  getSystemUpdates: (options?: { refresh?: boolean }) =>
    request<{
      nexus_version: string;
      nexus_commit?: string;
      nexus_build_date?: string;
      nexus_latest_version?: string;
      nexus_latest_sha?: string;
      nexus_update_available?: boolean;
      nexus_update_status?:
        'up_to_date' | 'update_available' | 'channel_not_published' | 'unavailable';
      nexus_update_error?: string;
      nexus_update_instruction?: string;
      nexus_installer_url?: string;
      nexus_release_url?: string;
      nexus_installation_method?: string;
      nexus_allows_self_update?: boolean;
      channel?: string;
      installation_method?: string;
      allows_self_update?: boolean;
      maestro_version: string;
      maestro_version_status?: 'detected' | 'missing' | 'incompatible';
      /** Newest release this Nexus supports, not always the newest published. */
      maestro_latest_version?: string;
      maestro_minimum_version?: string;
      /** npm, which carries Maestro, exists on this computer. */
      maestro_installable?: boolean;
      maestro_available: boolean;
      update_available: boolean;
    }>(`/api/v1/system/updates${options?.refresh ? '?refresh=1' : ''}`),
  performSystemUpdate: () =>
    request<{
      nexus_updated: boolean;
      nexus_version: string;
      maestro_updated: boolean;
      maestro_version: string;
      maestro_error?: string;
      maestro_error_detail?: string;
      error?: string;
    }>('/api/v1/maestro/update', {
      method: 'POST',
      body: JSON.stringify({ product: 'maestro', target_version: 'compatible', confirmed: true }),
    }),

  // OS Filesystem & Desktop Launchers
  browseFS: (path?: string, includeEntryMetadata = false) => {
    const params = new URLSearchParams();
    if (path) params.set('path', path);
    if (includeEntryMetadata) params.set('details', 'full');
    const query = params.toString();
    return request<import('../types').FSBrowseResult>(
      `/api/v1/fs/browse${query ? `?${query}` : ''}`,
    );
  },
  scanFS: (root?: string) =>
    request<import('../types').FSScanResult[]>(
      `/api/v1/fs/scan${root ? `?root=${encodeURIComponent(root)}` : ''}`,
    ),
  toolImport: (signal?: AbortSignal) =>
    request<import('../types').ToolPreview>('/api/v1/tool-import', { signal }),
  toolImportConversations: (path: string, signal?: AbortSignal) =>
    request<{ conversations: import('../types').ToolConversation[] | null }>(
      `/api/v1/tool-import/conversations?path=${encodeURIComponent(path)}`,
      { signal },
    ),
  bringFromTool: (items: import('../types').ToolImportItem[], signal?: AbortSignal) =>
    request<{ items: import('../types').ToolImportResult[] | null }>('/api/v1/tool-import', {
      method: 'POST',
      body: JSON.stringify({ items }),
      signal,
    }),
  inspectFS: (path: string) =>
    request<import('../types').FSInspectResult>(
      `/api/v1/fs/inspect?path=${encodeURIComponent(path)}`,
    ),
  mkdirFS: (path: string) =>
    request<{ path: string; status: string }>('/api/v1/fs/mkdir', {
      method: 'POST',
      body: JSON.stringify({ path }),
    }),
  openProjectInOS: (projectId: string, action: 'filemanager' | 'terminal' | 'editor') =>
    request<{ status: string; action: string; path: string }>(
      `/api/v1/projects/${projectId}/open-os`,
      {
        method: 'POST',
        body: JSON.stringify({ action }),
      },
    ),
  getProjectBranches: (projectId: string, options?: { summary?: boolean }) =>
    request<import('../types').GitBranchesResult>(
      `/api/v1/projects/${projectId}/git/branches${options?.summary ? '?summary=1' : ''}`,
    ),
  gitIndex: (
    projectId: string,
    action: 'stage' | 'unstage' | 'commit',
    paths?: string[],
    message?: string,
    worktree?: string,
    reviewedIndex?: { head: string; fingerprint: string },
  ) =>
    request<{ status: string; action: string; branch: string }>(
      `/api/v1/projects/${projectId}/git/index`,
      {
        method: 'POST',
        body: JSON.stringify({
          action,
          ...(paths && paths.length ? { paths } : {}),
          ...(message ? { message } : {}),
          ...(worktree ? { worktree } : {}),
          ...(reviewedIndex
            ? {
                expected_head: reviewedIndex.head,
                expected_fingerprint: reviewedIndex.fingerprint,
              }
            : {}),
        }),
      },
    ),
  getProjectGitDiff: (
    projectId: string,
    worktree?: string,
    scope: import('../types').GitDiffScope = 'all',
  ) => {
    const params: string[] = [];
    if (worktree) params.push(`worktree=${encodeURIComponent(worktree)}`);
    if (scope !== 'all') params.push(`scope=${scope}`);
    const query = params.length ? `?${params.join('&')}` : '';
    return request<import('../types').GitDiffResult>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/git/diff${query}`,
    );
  },
  getProjectChangeCollisions: (projectId: string) =>
    request<import('../types').ChangeCollisionsReport>(
      `/api/v1/projects/${projectId}/change-collisions`,
    ),
  getProjectReleaseDesk: (projectId: string, base?: string) =>
    request<import('../types').ReleaseDeskReport>(
      `/api/v1/projects/${projectId}/release-desk${base ? `?base=${encodeURIComponent(base)}` : ''}`,
    ),
  listProjectShares: (projectId: string) =>
    request<{ grants: import('../types').ObservationShareGrant[] }>(
      `/api/v1/projects/${projectId}/shares`,
    ),
  createProjectShare: (projectId: string, body: { agent_id?: string; ttl_seconds?: number }) =>
    request<import('../types').ObservationShareGrant>(`/api/v1/projects/${projectId}/shares`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  revokeProjectShare: (projectId: string, grantId: string) =>
    request<{ status: string; id: string }>(
      `/api/v1/projects/${projectId}/shares/${encodeURIComponent(grantId)}`,
      {
        method: 'DELETE',
      },
    ),
  checkoutProjectBranch: (projectId: string, branch: string, create = false) =>
    request<import('../types').GitCheckoutResult>(`/api/v1/projects/${projectId}/git/checkout`, {
      method: 'POST',
      body: JSON.stringify({ branch, create }),
    }),

  // Nexus Intelligence (optional; Direct mode never requires it)
  getIntelligence: (projectId?: string) =>
    request<import('../types').IntelligenceStatus>(
      `/api/v1/intelligence${projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''}`,
    ),
  probeIntelligence: (projectId?: string, init?: RequestInit) =>
    request<{ ok: boolean; provider?: string; error?: string; detail?: string }>(
      `/api/v1/intelligence/probe${projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''}`,
      { method: 'POST', body: '{}', ...init },
    ),
  updateIntelligence: (
    data: Omit<import('../types').IntelligenceStatus, 'available' | 'error'>,
    projectId?: string,
  ) =>
    request<import('../types').IntelligenceStatus>(
      `/api/v1/intelligence${projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''}`,
      { method: 'PUT', body: JSON.stringify(data) },
    ),
  listIntelligenceMemories: (projectId?: string) =>
    request<{ memories: import('../types').IntelligenceMemory[] }>(
      `/api/v1/intelligence/memories${projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''}`,
    ).then((res) => res.memories || []),
  upsertIntelligenceMemory: (body: {
    scope: string;
    project_id?: string;
    key: string;
    value: string;
    source?: string;
    force?: boolean;
  }) =>
    request<import('../types').IntelligenceMemory>(`/api/v1/intelligence/memories`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  deleteIntelligenceMemory: (scope: string, id: string, projectId?: string) =>
    request<{ status: string }>(
      `/api/v1/intelligence/memories/${encodeURIComponent(scope)}/${encodeURIComponent(id)}${
        projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''
      }`,
      { method: 'DELETE' },
    ),
  getClarification: (id: string) =>
    request<import('../types').ClarificationCheckpoint>(`/api/v1/clarifications/${id}`),
  resolveClarification: async (id: string, answers: Record<string, string>, init?: RequestInit) => {
    const result = await request<{
      plan: import('../types').WorkPlan;
      clarification: import('../types').ClarificationCheckpoint;
    }>(`/api/v1/clarifications/${id}/resolve`, {
      method: 'POST',
      body: JSON.stringify({ answers }),
      ...init,
    });
    return { ...result, plan: normalizeWorkPlan(result.plan) };
  },

  // WorkPlans & Autonomous Mission Runner (Phase D, E, F, H)
  getPlans: async (projectId: string) => {
    const plans = await request<import('../types').WorkPlan[] | null>(
      `/api/v1/projects/${projectId}/plans`,
    );
    return Array.isArray(plans) ? plans.map(normalizeWorkPlan) : [];
  },
  deletePlan: (planId: string, expectedRevision: number) =>
    request<{ deleted: boolean }>(
      `/api/v1/plans/${encodeURIComponent(planId)}?expected_revision=${expectedRevision}`,
      { method: 'DELETE' },
    ),
  createPlan: async (
    projectId: string,
    data: {
      title?: string;
      description?: string;
      goal?: string;
      auto_plan?: boolean;
      phases?: import('../types').PlanPhase[];
      facts?: Record<string, string>;
    },
    init?: RequestInit,
  ) =>
    normalizeWorkPlan(
      await request<import('../types').WorkPlan>(`/api/v1/projects/${projectId}/plans`, {
        method: 'POST',
        body: JSON.stringify(data),
        ...init,
      }),
    ),
  getPlan: async (planId: string) => {
    const detail = await request<{
      plan: import('../types').WorkPlan;
      revisions: import('../types').PlanRevision[];
    }>(`/api/v1/plans/${planId}`);
    return { ...detail, plan: normalizeWorkPlan(detail.plan) };
  },
  updatePlan: async (
    planId: string,
    plan: import('../types').WorkPlan,
    change_summary?: string,
  ) => {
    const result = await request<{
      plan: import('../types').WorkPlan;
      revision: import('../types').PlanRevision;
    }>(`/api/v1/plans/${planId}`, {
      method: 'PUT',
      body: JSON.stringify({ plan, change_summary }),
    });
    return { ...result, plan: normalizeWorkPlan(result.plan) };
  },
  restorePlanRevision: async (planId: string, revision: number) => {
    const result = await request<{
      plan: import('../types').WorkPlan;
      revision: import('../types').PlanRevision;
    }>(`/api/v1/plans/${planId}/restore`, {
      method: 'POST',
      body: JSON.stringify({ revision }),
    });
    return { ...result, plan: normalizeWorkPlan(result.plan) };
  },
  diffPlanRevisions: (planId: string, from: number, to: number) =>
    request<import('../types').PlanRevisionDiff>(
      `/api/v1/plans/${planId}/diff?from=${from}&to=${to}`,
    ),
  getFlowLeader: (planId: string) =>
    request<import('../types').FlowLeaderPolicy>(`/api/v1/plans/${planId}/leader`),
  setFlowLeader: (planId: string, leader: import('../types').FlowLeaderPolicy) =>
    request<{
      plan: import('../types').WorkPlan;
      leader: import('../types').FlowLeaderPolicy;
    }>(`/api/v1/plans/${planId}/leader`, { method: 'PUT', body: JSON.stringify(leader) }),
  previewPlanExecution: (planId: string) =>
    request<import('../types').PlanExecutionPreview>(`/api/v1/plans/${planId}/execution-preview`, {
      method: 'POST',
    }),
  previewMaestroComposition: (projectId: string, artifactId: string) =>
    request<import('../types').MaestroComposePreviewResult>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/compose-preview`,
      {
        method: 'POST',
        body: JSON.stringify({
          artifact_id: artifactId,
          model: 'default',
          approved_model_use: true,
        }),
      },
    ),
  previewMaestroRouting: (
    projectId: string,
    artifactId: string,
    proposal: {
      tasks: Array<{
        id: string;
        title: string;
        objective: string;
        dependsOn: string[];
        acceptanceCriteria: string[];
        requiredCapabilities: string[];
      }>;
    },
    assignments: import('../types').MaestroWorkAssignmentInput[],
    review?: { plan_id: string; revision: number; max_cost_usd: number },
  ) =>
    request<import('../types').MaestroRoutePreviewResult>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/route-preview`,
      {
        method: 'POST',
        body: JSON.stringify({
          artifact_id: artifactId,
          proposal,
          assignments,
          ...review,
        }),
      },
    ),
  // Durable admission into the Maestro queue. The ACK is a queued submission
  // receipt; dispatch stays Maestro-owned (`maestro runs worker`).
  submitMaestroRun: (
    projectId: string,
    body: {
      artifact_id: string;
      plan_id: string;
      assignments: import('../types').MaestroWorkAssignmentInput[];
      revision: number;
      confirmation_token: string;
      approved_model_use: true;
      max_cost_usd: number;
    },
  ) =>
    request<import('../types').MaestroRunAck>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/runs`,
      {
        method: 'POST',
        body: JSON.stringify({
          ...body,
          assignments: body.assignments.map(
            ({ taskId, providerId, worktreePath, model, sandbox }) => ({
              task_id: taskId,
              provider_id: providerId,
              worktree_path: worktreePath,
              model,
              sandbox,
            }),
          ),
        }),
      },
    ),
  listMaestroSubmissions: (
    projectId: string,
    query: { cursor?: string; limit?: number; offset?: number } = {},
  ) => {
    const params = new URLSearchParams();
    if (query.cursor) params.set('cursor', query.cursor);
    if (query.limit !== undefined) params.set('limit', String(query.limit));
    if (query.offset !== undefined) params.set('offset', String(query.offset));
    const suffix = params.toString() ? `?${params.toString()}` : '';
    return request<import('../types').MaestroSubmissionSnapshot>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/submissions${suffix}`,
    );
  },
  cancelMaestroSubmission: (projectId: string, submissionId: string) =>
    request<import('../types').MaestroSubmissionStatusRow>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/submissions/cancel`,
      { method: 'POST', body: JSON.stringify({ submission_id: submissionId }) },
    ),
  // Observational receipt import: measured usage from terminal Maestro
  // submissions into the cost ledger. Takes no parameters; the ledger dedupes
  // by (source, invocation_id), so repeated calls never double count.
  importMaestroSubmissionUsage: (projectId: string) =>
    request<{ imported: number; skipped: number; conflicts: number }>(
      `/api/v1/projects/${encodeURIComponent(projectId)}/maestro/submissions/import-usage`,
      { method: 'POST', body: JSON.stringify({}) },
    ),
  preflightFlow: (planId: string) =>
    request<import('../types').FlowPreflightReport>(`/api/v1/plans/${planId}/preflight`, {
      method: 'POST',
    }),
  compilePackagePrompt: (planId: string, packageId: string, phaseId?: string) =>
    request<{ compiled_prompt: string; package_id: string }>(`/api/v1/plans/${planId}/compile`, {
      method: 'POST',
      body: JSON.stringify({ package_id: packageId, phase_id: phaseId }),
    }),
  runPlan: (
    planId: string,
    planRevision: number,
    agentId?: string,
    maxRetries?: number,
    costConfirmationToken?: string,
    executionPreviewToken?: string,
  ) =>
    request<import('../types').MissionRun>(`/api/v1/plans/${planId}/run`, {
      method: 'POST',
      body: JSON.stringify({
        agent_id: agentId,
        plan_revision: planRevision,
        max_retries: maxRetries,
        autonomous: true,
        cost_confirmation_token: costConfirmationToken,
        execution_preview_token: executionPreviewToken,
      }),
    }),
  getRuns: () => request<import('../types').MissionRun[]>('/api/v1/runs'),
  getComparisons: (projectId: string) =>
    request<import('../types').ComparisonLab[]>(
      `/api/v1/comparisons?project_id=${encodeURIComponent(projectId)}`,
    ),
  createComparison: (projectId: string, runAId: string, runBId: string) =>
    request<import('../types').ComparisonLab>('/api/v1/comparisons', {
      method: 'POST',
      body: JSON.stringify({ project_id: projectId, run_a_id: runAId, run_b_id: runBId }),
    }),
  getComparisonCampaigns: (projectId: string) =>
    request<import('../types').ComparisonCampaignView[]>(
      `/api/v1/comparison-campaigns?project_id=${encodeURIComponent(projectId)}`,
    ),
  createComparisonCampaign: (body: import('../types').CreateComparisonCampaignRequest) =>
    request<import('../types').ComparisonCampaignView>('/api/v1/comparison-campaigns', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  launchComparisonCampaign: (
    id: string,
    body: import('../types').LaunchComparisonCampaignRequest,
  ) =>
    request<import('../types').ComparisonCampaignView>(
      `/api/v1/comparison-campaigns/${encodeURIComponent(id)}/launch`,
      { method: 'POST', body: JSON.stringify(body) },
    ),
  getComparisonCampaign: (id: string) =>
    request<import('../types').ComparisonCampaignView>(
      `/api/v1/comparison-campaigns/${encodeURIComponent(id)}`,
    ),
  decideComparison: (
    comparisonId: string,
    decision: 'SELECT_A' | 'SELECT_B' | 'REJECT_BOTH',
    reason: string,
  ) =>
    request<import('../types').ComparisonLab>(
      `/api/v1/comparisons/${encodeURIComponent(comparisonId)}/decision`,
      { method: 'POST', body: JSON.stringify({ decision, reason }) },
    ),
  getRun: (runId: string) => request<import('../types').MissionRun>(`/api/v1/runs/${runId}`),
  requestMissionPlanningReview: (runId: string, reason: string) =>
    request<import('../types').ComposerSessionView>(`/api/v1/runs/${runId}/planning-review`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    }),
  getRunCoordination: (runId: string) =>
    request<import('../types').CoordinationRequest[]>(`/api/v1/runs/${runId}/coordination`),
  submitRunCoordination: (
    runId: string,
    requestBody: {
      request_id: string;
      source_package_id: string;
      source_agent_id?: string;
      operation: import('../types').CoordinationOperation;
      subject: string;
      objective?: string;
      preferred_role?: string;
      preferred_provider?: string;
      required_capabilities?: string[];
      artifact_refs?: string[];
      materialize?: boolean;
    },
  ) =>
    request<import('../types').RunCoordinationResult>(`/api/v1/runs/${runId}/coordination`, {
      method: 'POST',
      body: JSON.stringify(requestBody),
    }),
  materializeRunCoordination: (runId: string, requestId: string) =>
    request<import('../types').RunCoordinationResult>(
      `/api/v1/runs/${runId}/coordination-materialize`,
      {
        method: 'POST',
        body: JSON.stringify({ request_id: requestId }),
      },
    ),
  resolveRunCoordination: (
    runId: string,
    requestId: string,
    status: import('../types').CoordinationStatus,
    options?: { resolutionSummary?: string; resultReceiptId?: string },
  ) =>
    request<import('../types').CoordinationRequest>(`/api/v1/runs/${runId}/coordination-resolve`, {
      method: 'POST',
      body: JSON.stringify({
        request_id: requestId,
        status,
        resolution_summary: options?.resolutionSummary,
        result_receipt_id: options?.resultReceiptId,
      }),
    }),
  getRunEvidence: (runId: string) =>
    request<import('../types').FlowRunEvidence>(`/api/v1/runs/${runId}/evidence`),
  getRunEvidenceBundle: (runId: string) =>
    request<import('../types').MissionEvidenceBundle>(`/api/v1/runs/${runId}/evidence-bundle`),
  pauseRun: (runId: string, reason?: string) =>
    request<import('../types').MissionRun>(`/api/v1/runs/${runId}/pause`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    }),
  takeControlRun: (runId: string, reason?: string) =>
    request<import('../types').MissionRun>(`/api/v1/runs/${runId}/take-control`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    }),
  resumeRun: (runId: string) =>
    request<import('../types').MissionRun>(`/api/v1/runs/${runId}/resume`, { method: 'POST' }),
  returnToMission: (runId: string) =>
    request<import('../types').MissionRun>(`/api/v1/runs/${runId}/return-to-mission`, {
      method: 'POST',
    }),
  cancelRun: (runId: string, reason?: string) =>
    request<import('../types').MissionRun>(`/api/v1/runs/${runId}/cancel`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    }),
  getSchedules: (projectId: string) =>
    request<import('../types').MissionSchedule[]>(
      `/api/v1/schedules?project_id=${encodeURIComponent(projectId)}`,
    ),
  schedulePlan: (
    planId: string,
    mode: 'AT' | 'AFTER_RUN' | 'WHEN_RESOURCES',
    options?: {
      scheduledFor?: string;
      afterRunId?: string;
      agentId?: string;
      planRevision?: number;
    },
  ) =>
    request<import('../types').MissionSchedule>('/api/v1/schedules', {
      method: 'POST',
      body: JSON.stringify({
        plan_id: planId,
        plan_revision: options?.planRevision,
        mode,
        scheduled_for: options?.scheduledFor,
        after_run_id: options?.afterRunId,
        agent_id: options?.agentId,
      }),
    }),
  cancelSchedule: (scheduleId: string) =>
    request<{ canceled: boolean }>('/api/v1/schedules', {
      method: 'POST',
      body: JSON.stringify({ cancel_id: scheduleId }),
    }),
  recommendResources: (
    requirements: {
      task_kind: string;
      role: string;
      current_provider?: string;
      prefer_provider?: string;
      domains?: string[];
      estimated_complexity?: string;
      source?: string;
    },
    policy?: string,
    workspace?: string,
  ) =>
    request<import('../types').RecommendationResult>('/api/v1/resources/recommend', {
      method: 'POST',
      body: JSON.stringify({ requirements, policy, workspace }),
    }),

  // Voice accessibility: provider settings remain server-side and multipart audio
  // never exposes provider credentials to the browser.
  getVoiceSettings: () =>
    request<import('../features/voice/voiceModel').VoiceSettingsView>('/api/v1/voice/settings'),
  putVoiceSettings: (settings: import('../features/voice/voiceModel').VoiceSettingsUpdate) =>
    request<import('../features/voice/voiceModel').VoiceSettingsView>('/api/v1/voice/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    }),
  installLocalVoice: () =>
    request<import('../features/voice/voiceModel').LocalTranscription>('/api/v1/voice/local', {
      method: 'POST',
    }),
  removeLocalVoice: () =>
    request<import('../features/voice/voiceModel').LocalTranscription>('/api/v1/voice/local', {
      method: 'DELETE',
    }),
  transcribeVoice: (form: FormData, signal?: AbortSignal) =>
    request<import('../features/voice/voiceModel').VoiceTranscribeResult>(
      '/api/v1/voice/transcribe',
      { method: 'POST', body: form, signal },
    ),

  getManagerReport: (days: 7 | 30 | 90) =>
    request<import('../features/usage/managerReportModel').ManagerReport>(
      `/api/v1/manager/report?days=${days}`,
    ),
  listManagerMetrics: () =>
    request<import('../types').ManagerWindowMetric[]>('/api/v1/manager/metrics'),
  getManagerUsage: (days: 7 | 30 | 90) =>
    request<import('../types').ManagerUsageReport>(`/api/v1/manager/usage?days=${days}`),
  listManagerAssignments: () =>
    request<import('../types').ManagerAssignment[]>('/api/v1/manager/assignments'),
  listManagerHistory: () =>
    request<import('../types').ManagerAssignmentHistory[]>('/api/v1/manager/history'),
  listManualSubscriptions: () =>
    request<import('../types').ManagerManualSubscription[]>('/api/v1/manager/subscriptions'),
  listManualSubscriptionHistory: () =>
    request<import('../types').ManagerManualSubscriptionHistory[]>(
      '/api/v1/manager/subscriptions/history',
    ),
  saveManualSubscription: (subscription: import('../types').ManagerManualSubscription) =>
    request<import('../types').ManagerManualSubscription>('/api/v1/manager/subscriptions', {
      method: 'PUT',
      body: JSON.stringify(subscription),
    }),
  linkManualSubscription: (body: {
    id: string;
    revision: number;
    provider: string;
    profile: string;
    scope_key: string;
    assignment_revision: number;
  }) =>
    request<{ linked: boolean }>('/api/v1/manager/subscriptions/link', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  saveManagerAssignment: (
    provider: string,
    profile: string,
    assignment: import('../types').ManagerAssignment,
  ) =>
    request<import('../types').ManagerAssignment>('/api/v1/manager/assignments', {
      method: 'PUT',
      body: JSON.stringify({ provider, profile, ...assignment }),
    }),

  // Capacity Monitor (revival T6)
  resets: (payload?: import('../typeDefs/resets').ResetRequest) =>
    request<import('../typeDefs/resets').ResetView>(
      '/api/v1/capacity/resets',
      payload ? { method: 'POST', body: JSON.stringify(payload) } : undefined,
    ),
  getCapacityStatus: () => request<import('../types').CapacityStatus>('/api/v1/capacity/status'),
  getPublicServiceStatus: () =>
    request<import('../types').PublicServiceStatus[]>('/api/v1/providers/public-status'),
  getCapacityHistory: (limit?: number) =>
    request<import('../types').CapacityHistoryEvent[]>(
      `/api/v1/capacity/history?limit=${encodeURIComponent(String(limit ?? 50))}`,
    ),
  getCapacityPreferences: () =>
    request<import('../types').CapacityPreferences>('/api/v1/capacity/preferences'),
  putCapacityPreferences: (prefs: import('../types').CapacityPreferences) =>
    request<import('../types').CapacityPreferences>('/api/v1/capacity/preferences', {
      method: 'PUT',
      body: JSON.stringify(prefs),
    }),
  patchNotificationCategories: (
    patch: Partial<
      Pick<
        import('../types').CapacityPreferences,
        | 'notify_action_required'
        | 'notify_auth_permission'
        | 'notify_critical_failure'
        | 'notify_quota_exhausted'
        | 'notify_quota_low'
        | 'notify_completion_recovery'
        | 'notify_runtime_connection'
      >
    >,
  ) =>
    request<import('../types').CapacityPreferences>('/api/v1/capacity/preferences', {
      method: 'PATCH',
      body: JSON.stringify(patch),
    }),
  ackCapacityAlert: (fingerprint: string) =>
    request<import('../types').CapacityAlertState>('/api/v1/capacity/ack', {
      method: 'POST',
      body: JSON.stringify({ fingerprint }),
    }),
  snoozeCapacityAlert: (fingerprint: string, until?: string) =>
    request<import('../types').CapacityAlertState>('/api/v1/capacity/snooze', {
      method: 'POST',
      body: JSON.stringify({ fingerprint, until: until ?? '' }),
    }),

  // Local Cost Intelligence. Unknown token/cost evidence stays absent rather
  // than being coerced to zero.
  getCostAnalytics: (days: 7 | 30 | 90 = 7, projectId?: string) => {
    const params = new URLSearchParams({ days: String(days) });
    if (projectId) params.set('project_id', projectId);
    return request<import('../types').CostAnalyticsReport>(
      `/api/v1/cost/analytics?${params.toString()}`,
    );
  },
  getCostSummary: (days = 7, projectId?: string) => {
    const params = new URLSearchParams({ days: String(days) });
    if (projectId) params.set('project_id', projectId);
    return request<import('../types').CostSummary>(`/api/v1/cost/summary?${params.toString()}`);
  },
  getLocalUsage: () => request<import('../types').LocalUsageStatus>('/api/v1/usage/local'),
  setLocalUsageEnabled: (enabled: boolean) =>
    request<import('../types').LocalUsageStatus>('/api/v1/usage/local', {
      method: 'PUT',
      body: JSON.stringify({ enabled }),
    }),
  clearLocalUsage: () =>
    request<import('../types').LocalUsageStatus>('/api/v1/usage/local', { method: 'DELETE' }),
  getCostPreferences: () => request<import('../types').CostPreferences>('/api/v1/cost/preferences'),
  putCostPreferences: (prefs: import('../types').CostPreferences) =>
    request<import('../types').CostPreferences>('/api/v1/cost/preferences', {
      method: 'PUT',
      body: JSON.stringify(prefs),
    }),
  getCostObservations: (options?: {
    limit?: number;
    days?: number;
    projectId?: string;
    missionRunId?: string;
    agentId?: string;
    provider?: string;
    profile?: string;
  }) => {
    const params = new URLSearchParams();
    if (options?.limit) params.set('limit', String(options.limit));
    if (options?.days) params.set('days', String(options.days));
    if (options?.projectId) params.set('project_id', options.projectId);
    if (options?.missionRunId) params.set('mission_run_id', options.missionRunId);
    if (options?.agentId) params.set('agent_id', options.agentId);
    if (options?.provider) params.set('provider', options.provider);
    if (options?.profile) params.set('profile', options.profile);
    const qs = params.toString();
    return request<import('../types').CostObservation[]>(
      `/api/v1/cost/observations${qs ? `?${qs}` : ''}`,
    );
  },
  // Tunnel / Remote Access
  getTunnelStatus: () => request<import('../types').TunnelStatus>('/api/v1/tunnel/status'),
  startTunnel: () =>
    request<import('../types').TunnelStatus>('/api/v1/tunnel/start', { method: 'POST' }),
  stopTunnel: () =>
    request<import('../types').TunnelStatus>('/api/v1/tunnel/stop', { method: 'POST' }),
  setTunnelPreferences: (preferences: { auto_connect?: boolean; keep_awake?: boolean }) =>
    request<{ auto_connect: boolean; keep_awake: boolean }>('/api/v1/tunnel/preferences', {
      method: 'PUT',
      body: JSON.stringify(preferences),
    }),
  saveNamedTunnelConfig: (body: { hostname: string; token?: string }) =>
    request<{
      named_tunnel_configured: boolean;
      named_hostname: string;
      named_tunnel_source: 'saved';
    }>('/api/v1/tunnel/named-config', {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  deleteNamedTunnelConfig: () =>
    request<{ named_tunnel_configured: boolean }>('/api/v1/tunnel/named-config', {
      method: 'DELETE',
    }),
  getSystemServiceStatus: () =>
    request<import('../types').SystemServiceStatus>('/api/v1/system/service'),
  createTunnelInvite: (role: 'controller' | 'viewer' | 'manager' = 'controller') =>
    request<{
      url: string;
      bootstrap_url: string;
      access_code: string;
      role: 'controller' | 'viewer' | 'manager';
      expires_in_seconds: number;
    }>('/api/v1/tunnel/invite', { method: 'POST', body: JSON.stringify({ role }) }),
  listRemoteDevices: () => request<{ devices: RemoteDevice[] }>('/api/v1/remote/devices'),
  revokeRemoteDevice: (deviceId: string) =>
    request<{ revoked: string }>(
      `/api/v1/remote/devices?device_id=${encodeURIComponent(deviceId)}`,
      { method: 'DELETE' },
    ),
  /** What the phone shows above its agent list. */
  agentSummary: (signal?: AbortSignal) =>
    request<AgentSummary>('/api/v1/agents/summary', { signal }),
  pushState: () => request<PushState>('/api/v1/push/state'),
  /** How many requests wait for the user; the number on the app icon. */
  pushWaiting: () => request<{ waiting: number }>('/api/v1/push/waiting'),
  subscribePush: (subscription: PushSubscriptionPayload) =>
    request<{ subscribed: boolean; subscriptions: number }>('/api/v1/push/subscribe', {
      method: 'POST',
      body: JSON.stringify(subscription),
    }),
  unsubscribePush: (endpoint: string) =>
    request<{ subscribed: boolean; subscriptions: number }>('/api/v1/push/unsubscribe', {
      method: 'POST',
      body: JSON.stringify({ endpoint }),
    }),
  sendPushTest: () =>
    request<{ attempted: number; delivered: number; pruned: number }>('/api/v1/push/test', {
      method: 'POST',
    }),

  // Attention Center
  getAttention: (filter?: MissionAttentionFilter) =>
    request<import('../types').AttentionGroup>(missionAttentionQueryPath(filter)),
  resolveIntervention: (
    runId: string,
    interventionId: string,
    version: number,
    optionId: string,
    resolvedBy?: string,
  ) =>
    request<import('../types').MissionRun>(`/api/v1/runs/${runId}/resolve-intervention`, {
      method: 'POST',
      body: JSON.stringify({
        intervention_id: interventionId,
        version,
        option_id: optionId,
        resolved_by: resolvedBy,
      }),
    }),

  // Telemetry & Historical Audit
  getTelemetryStats: (days = 7) =>
    request<import('../types').TelemetryStats>(`/api/v1/telemetry/stats?days=${days}`),
  getTelemetryHistory: (limit = 50, provider?: string) => {
    const params = new URLSearchParams();
    if (limit) params.set('limit', String(limit));
    if (provider) params.set('provider', provider);
    const qs = params.toString();
    return request<import('../types').TelemetryHistoryEvent[]>(
      `/api/v1/telemetry/history${qs ? `?${qs}` : ''}`,
    );
  },
};

export const nexusApi = nexus;
