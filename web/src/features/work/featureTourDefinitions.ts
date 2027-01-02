import type { TourStep } from '../../app/tour/tour';

/**
 * Tours describe existing controls only. Missing targets are skipped by the
 * shared product-tour component, including empty projects and offline AI.
 */
export type FeatureTourSurface =
  | 'composer-start'
  | 'composer-session'
  | 'composer-offline'
  | 'direct-session'
  | 'flow-library'
  | 'flow-editor'
  | 'flow-run'
  | 'resources'
  | 'agents'
  | 'agent-terminal'
  | 'terminals'
  | 'browser-inspector'
  | 'notifications'
  | 'projects'
  | 'workspace'
  | 'overview'
  | 'mobile'
  | 'mobile-terminal'
  | 'chat'
  | 'sessions'
  | 'outputs'
  | 'maestro'
  | 'settings';

export const featureTourSteps: Record<FeatureTourSurface, TourStep[]> = {
  'composer-start': [
    {
      id: 'purpose',
      target: '[data-tour="composer-purpose"]',
      title: 'tour.composerPurposeTitle',
      body: 'tour.composerPurposeBody',
    },
    {
      id: 'goal',
      target: '[data-tour="composer-goal"]',
      title: 'tour.composerGoalTitle',
      body: 'tour.composerGoalBody',
    },
    {
      id: 'mode',
      target: '[data-tour="composer-mode"]',
      title: 'tour.composerModeTitle',
      body: 'tour.composerModeBody',
    },
    {
      id: 'depth',
      target: '[data-tour="composer-depth"]',
      title: 'tour.composerDepthTitle',
      body: 'tour.composerDepthBody',
    },
    {
      id: 'history',
      target: '[data-tour="composer-history"]',
      title: 'tour.composerHistoryTitle',
      body: 'tour.composerHistoryBody',
    },
  ],
  'composer-session': [
    {
      id: 'session',
      target: '[data-tour="composer-session"]',
      title: 'tour.composerSessionTitle',
      body: 'tour.composerSessionBody',
    },
    {
      id: 'conversation',
      target: '[data-tour="composer-conversation"]',
      title: 'tour.composerConversationTitle',
      body: 'tour.composerConversationBody',
    },
    {
      id: 'inspector',
      target: '[data-tour="composer-inspector"]',
      title: 'tour.composerInspectorTitle',
      body: 'tour.composerInspectorBody',
    },
    {
      id: 'maestro-plan',
      target: '[data-tour="composer-maestro-plan"]',
      title: 'tour.maestroPlanTitle',
      body: 'tour.maestroPlanBody',
    },
  ],
  'composer-offline': [
    {
      id: 'provider',
      target: '[data-tour="composer-offline-provider"]',
      title: 'tour.composerOfflineTitle',
      body: 'tour.composerOfflineBody',
    },
    {
      id: 'history',
      target: '[data-tour="composer-offline-history"]',
      title: 'tour.composerHistoryTitle',
      body: 'tour.composerHistoryBody',
    },
  ],
  'direct-session': [
    {
      id: 'cancel',
      target: '[data-tour="direct-session-cancel"]',
      title: 'tour.directSessionCancelTitle',
      body: 'tour.directSessionCancelBody',
    },
  ],
  'flow-library': [
    {
      id: 'tracks',
      target: '[data-tour="flow-tracks"]',
      title: 'tour.flowTracksTitle',
      body: 'tour.flowTracksBody',
    },
    {
      id: 'new',
      target: '[data-tour="flow-new"]',
      title: 'tour.flowNewTitle',
      body: 'tour.flowNewBody',
    },
    {
      id: 'drafts',
      target: '[data-tour="flow-drafts"]',
      title: 'tour.flowDraftsTitle',
      body: 'tour.flowDraftsBody',
    },
    {
      id: 'comparison',
      target: '[data-tour="flow-comparison-entry"]',
      title: 'tour.flowComparisonTitle',
      body: 'tour.flowComparisonBody',
    },
  ],
  'flow-run': [
    {
      id: 'status',
      target: '[data-tour="flow-run-status"]',
      title: 'tour.flowRunStatusTitle',
      body: 'tour.flowRunStatusBody',
    },
    {
      id: 'evidence',
      target: '[data-tour="flow-run-steps"]',
      title: 'tour.flowRunStepsTitle',
      body: 'tour.flowRunStepsBody',
    },
    {
      id: 'actions',
      target: '[data-tour="flow-run-actions"]',
      title: 'tour.flowRunActionsTitle',
      body: 'tour.flowRunActionsBody',
    },
  ],
  'flow-editor': [
    {
      id: 'goal',
      target: '[data-tour="flow-goal"]',
      title: 'tour.flowGoalTitle',
      body: 'tour.flowGoalBody',
    },
    {
      id: 'handoff',
      target: '[data-tour="flow-handoff"]',
      title: 'tour.flowHandoffTitle',
      body: 'tour.flowHandoffBody',
    },
    {
      id: 'views',
      target: '[data-tour="flow-views"]',
      title: 'tour.flowViewsTitle',
      body: 'tour.flowViewsBody',
    },
    {
      id: 'canvas',
      target: '[data-tour="flow-canvas"]',
      title: 'tour.flowCanvasTitle',
      body: 'tour.flowCanvasBody',
    },
    {
      id: 'maestro-missions',
      target: '[data-tour="flow-maestro-missions"]',
      title: 'tour.flowMaestroMissionsTitle',
      body: 'tour.flowMaestroMissionsBody',
    },
  ],
  resources: [
    {
      id: 'manager-executive-overview',
      target: '[data-tour="manager-executive-overview"]',
      title: 'tour.managerExecutiveOverviewTitle',
      body: 'tour.managerExecutiveOverviewBody',
    },
    {
      id: 'manager-usage',
      target: '[data-tour="manager-usage"]',
      title: 'tour.managerUsageTitle',
      body: 'tour.managerUsageBody',
    },
    {
      id: 'usage-observed-windows',
      target: '[data-tour="usage-observed-windows"]',
      title: 'tour.usageObservedWindowsTitle',
      body: 'tour.usageObservedWindowsBody',
    },
    {
      id: 'usage-entry-order',
      target: '[data-tour="usage-entry-order"]',
      title: 'tour.accountEntryOrderTitle',
      body: 'tour.accountEntryOrderBody',
    },
    {
      id: 'usage-monitoring-policy',
      target: '[data-tour="usage-monitoring-policy"]',
      title: 'tour.usageMonitoringTitle',
      body: 'tour.usageMonitoringBody',
    },
    {
      id: 'quota-resets',
      target: '[data-tour="quota-resets"]',
      title: 'tour.resetsTitle',
      body: 'tour.resetsBody',
    },
    {
      id: 'manager-coverage',
      target: '[data-tour="usage-manager-heatmap"]',
      title: 'tour.managerCoverageTitle',
      body: 'tour.managerCoverageBody',
    },
    {
      id: 'manager-cost',
      target: '[data-tour="usage-manager-cost"]',
      title: 'tour.managerCostTitle',
      body: 'tour.managerCostBody',
    },
    {
      id: 'manager-manual',
      target: '[data-tour="usage-manager-manual"]',
      title: 'tour.managerManualTitle',
      body: 'tour.managerManualBody',
    },
    {
      id: 'manager-history',
      target: '[data-tour="usage-manager-history"]',
      title: 'tour.managerHistoryTitle',
      body: 'tour.managerHistoryBody',
    },
    {
      id: 'provider-discovery',
      target: '[data-tour="usage-provider-discovery"]',
      title: 'tour.providerDiscoveryTitle',
      body: 'tour.providerDiscoveryBody',
    },
    {
      id: 'usage-diagnostics',
      target: '[data-tour="usage-diagnostics"]',
      title: 'tour.usageDiagnosticsTitle',
      body: 'tour.usageDiagnosticsBody',
    },
    {
      id: 'account-balancing',
      target: '[data-tour="usage-balancing"]',
      title: 'tour.accountBalancingTitle',
      body: 'tour.accountBalancingBody',
    },
  ],
  agents: [
    {
      id: 'roster',
      target: '[data-tour="agent-roster"]',
      title: 'tour.agentRosterTitle',
      body: 'tour.agentRosterBody',
    },
    {
      id: 'inspector-window',
      target: '[data-tour="agent-roster"]',
      title: 'tour.agentInspectorTitle',
      body: 'tour.agentInspectorBody',
    },
    {
      id: 'runtime-health',
      target: '[data-tour="agent-roster"]',
      title: 'tour.runtimeHealthTitle',
      body: 'tour.runtimeHealthBody',
    },
    {
      id: 'timeline',
      target: '[data-tour="agent-timeline-entry"]',
      title: 'tour.agentTimelineTitle',
      body: 'tour.agentTimelineBody',
    },
    {
      id: 'parallel-challenge',
      target: '[data-tour="parallel-challenge"]',
      title: 'tour.parallelChallengeTitle',
      body: 'tour.parallelChallengeBody',
    },
    {
      id: 'groups',
      target: '[data-tour="agent-groups"]',
      title: 'tour.agentGroupsTitle',
      body: 'tour.agentGroupsBody',
    },
    {
      id: 'diff-review',
      target: '[data-tour="project-diff-review"]',
      title: 'tour.agentDiffReviewTitle',
      body: 'tour.agentDiffReviewBody',
    },
  ],
  'agent-terminal': [
    {
      id: 'attention-choice',
      target: '[data-tour="attention-structured-choice"]',
      title: 'tour.agentAttentionChoiceTitle',
      body: 'tour.agentAttentionChoiceBody',
    },
    {
      id: 'follow',
      target: '[data-tour="agent-terminal-follow"]',
      title: 'tour.agentTerminalFollowTitle',
      body: 'tour.agentTerminalFollowBody',
    },
    {
      id: 'mission-admission-recovery',
      target: '[data-tour="agent-terminal-follow"]',
      title: 'tour.terminalMissionRecoveryTitle',
      body: 'tour.terminalMissionRecoveryBody',
    },
  ],
  'browser-inspector': [
    {
      id: 'browser-studio-links',
      target: '[data-tour="browser-studio-links"]',
      title: 'tour.browserStudioLinksTitle',
      body: 'tour.browserStudioLinksBody',
    },
    {
      id: 'selected-element',
      target: '[data-tour="browser-inspector-entry"]',
      title: 'tour.browserInspectTitle',
      body: 'tour.browserInspectBody',
    },
    {
      id: 'visual-diff',
      target: '[data-tour="browser-visual-diff-tab"]',
      title: 'tour.browserVisualDiffTitle',
      body: 'tour.browserVisualDiffBody',
    },
  ],
  notifications: [
    {
      id: 'queue',
      target: '[data-tour="focus-queue"]',
      title: 'tour.focusQueueTitle',
      body: 'tour.focusQueueBody',
    },
  ],
  maestro: [
    {
      id: 'maestro-toolbar',
      target: '[data-tour="maestro-toolbar"]',
      title: 'tour.maestroMissionsScreenTitle',
      body: 'tour.maestroMissionsScreenBody',
    },
  ],
  outputs: [
    {
      id: 'outputs-toolbar',
      target: '[data-tour="outputs-toolbar"]',
      title: 'tour.outputsNewestTitle',
      body: 'tour.outputsNewestBody',
    },
  ],
  sessions: [
    {
      id: 'sessions-list',
      target: '[data-tour="sessions-list"]',
      title: 'tour.sessionsListTitle',
      body: 'tour.sessionsListBody',
    },
  ],
  projects: [
    {
      id: 'projects-list',
      target: '[data-tour="projects-list"]',
      title: 'tour.projectsListTitle',
      body: 'tour.projectsListBody',
    },
    {
      id: 'tool-import',
      target: '[data-tour="tool-import"]',
      title: 'tour.toolImportTitle',
      body: 'tour.toolImportBody',
    },
    {
      id: 'workspace-sharing',
      target: '[data-tour="workspace-sharing-card"]',
      title: 'tour.workspaceSharingTitle',
      body: 'tour.workspaceSharingBody',
    },
  ],
  mobile: [
    {
      id: 'agent-inbox',
      target: '[data-tour="mobile-agent-inbox"]',
      title: 'tour.mobileInboxTitle',
      body: 'tour.mobileInboxBody',
    },
    {
      id: 'global-search',
      target: '[data-tour="mobile-search"]',
      title: 'tour.mobileSearchTitle',
      body: 'tour.mobileSearchBody',
    },
    {
      id: 'start-and-review',
      target: '[data-tour="mobile-new-agent"]',
      title: 'tour.mobileStartTitle',
      body: 'tour.mobileStartBody',
    },
  ],
  'mobile-terminal': [
    {
      id: 'watch-and-type',
      target: '[data-tour="mobile-terminal"]',
      title: 'tour.mobileTerminalTitle',
      body: 'tour.mobileTerminalBody',
    },
    {
      id: 'mission-admission-recovery',
      target: '[data-tour="mobile-terminal"]',
      title: 'tour.terminalMissionRecoveryTitle',
      body: 'tour.terminalMissionRecoveryBody',
    },
  ],
  overview: [
    {
      id: 'home-decisions',
      target: '[data-tour="overview-decisions"]',
      title: 'tour.homeDecisionsTitle',
      body: 'tour.homeDecisionsBody',
    },
  ],
  terminals: [
    {
      id: 'layout',
      target: '[data-tour="terminals-layout"]',
      title: 'tour.terminalsLayoutTitle',
      body: 'tour.terminalsLayoutBody',
    },
    {
      id: 'review',
      target: '[data-tour="terminals-review"]',
      title: 'tour.reviewWindowTitle',
      body: 'tour.reviewWindowBody',
    },
    {
      id: 'review-second-opinion',
      target: '[data-tour="terminals-review"]',
      title: 'tour.secondOpinionTitle',
      body: 'tour.secondOpinionBody',
    },
    {
      id: 'running',
      target: '[data-tour="terminals-layout"]',
      title: 'tour.runningHereTitle',
      body: 'tour.runningHereBody',
    },
    {
      id: 'keys',
      target: '[data-tour="terminals-layout"]',
      title: 'tour.terminalKeysTitle',
      body: 'tour.terminalKeysBody',
    },
    {
      id: 'typed-agent',
      target: '[data-tour="terminals-layout"]',
      title: 'tour.typedAgentTitle',
      body: 'tour.typedAgentBody',
    },
  ],
  workspace: [
    {
      id: 'snapshots',
      target: '[data-tour="workspace-snapshots"]',
      title: 'tour.workspaceSnapshotsTitle',
      body: 'tour.workspaceSnapshotsBody',
    },
  ],
  settings: [
    {
      id: 'voice-local',
      target: '[data-tour="voice-local"]',
      title: 'tour.voiceLocalTitle',
      body: 'tour.voiceLocalBody',
    },
    {
      id: 'maestro-version',
      target: '[data-tour="maestro-version"]',
      title: 'tour.maestroInstallTitle',
      body: 'tour.maestroInstallBody',
    },
    {
      id: 'workspace-auto-restore',
      target: '[data-tour="workspace-auto-restore"]',
      title: 'tour.workspaceAutoRestoreTitle',
      body: 'tour.workspaceAutoRestoreBody',
    },
    {
      id: 'settings-sections',
      target: '[data-tour="settings-sections"]',
      title: 'tour.settingsSectionsTitle',
      body: 'tour.settingsSectionsBody',
    },
    {
      id: 'extension-library',
      target: '[data-tour="extension-library"]',
      title: 'tour.extensionsTitle',
      body: 'tour.extensionsBody',
    },
    {
      id: 'remote-stable-url',
      target: '[data-tour="remote-tunnel-card"]',
      title: 'tour.remoteStableUrlTitle',
      body: 'tour.remoteStableUrlBody',
    },
    {
      id: 'remote-sdk',
      target: '[data-tour="remote-tunnel-card"]',
      title: 'tour.remoteSdkTitle',
      body: 'tour.remoteSdkBody',
    },
    {
      id: 'remote-role',
      target: '[data-tour="remote-devices-card"]',
      title: 'tour.remoteRoleTitle',
      body: 'tour.remoteRoleBody',
    },
    {
      id: 'remote-push',
      target: '[data-tour="remote-push-card"]',
      title: 'tour.remotePushTitle',
      body: 'tour.remotePushBody',
    },
    {
      id: 'remote-recovery',
      target: '[data-tour="remote-recovery-card"]',
      title: 'tour.remoteRecoveryTitle',
      body: 'tour.remoteRecoveryBody',
    },
    {
      id: 'notification-categories',
      target: '[data-tour="notification-category-settings"]',
      title: 'tour.notificationCategoriesTitle',
      body: 'tour.notificationCategoriesBody',
    },
    {
      id: 'agent-finished',
      target: '[data-tour="notification-category-settings"]',
      title: 'tour.agentFinishedTitle',
      body: 'tour.agentFinishedBody',
    },
    {
      id: 'feature-switches',
      target: '[data-tour="feature-switches"]',
      title: 'tour.featureSwitchesTitle',
      body: 'tour.featureSwitchesBody',
    },
  ],
  chat: [
    {
      id: 'composer',
      target: '[data-tour="chat-composer"]',
      title: 'tour.chatComposerTitle',
      body: 'tour.chatComposerBody',
    },
    {
      id: 'team-proposal',
      target: '[data-tour="chat-team-proposal"]',
      title: 'tour.chatTeamProposalTitle',
      body: 'tour.chatTeamProposalBody',
    },
    {
      id: 'search',
      target: '[data-tour="chat-search"]',
      title: 'tour.chatSearchTitle',
      body: 'tour.chatSearchBody',
    },
    {
      id: 'dictation',
      target: '[data-tour="chat-composer"]',
      title: 'tour.chatDictationTitle',
      body: 'tour.chatDictationBody',
    },
  ],
};

export const featureTourStorageKey = (projectId: string, surface: FeatureTourSurface) =>
  `iapro:nexus:feature-tour:v1:${encodeURIComponent(projectId)}:${surface}`;

export function parseFeatureTourProgress(raw: string | null, max: number): number {
  const parsed = Number(raw);
  return raw !== null && Number.isSafeInteger(parsed) && parsed >= 0
    ? Math.min(parsed, Math.max(0, max - 1))
    : 0;
}
