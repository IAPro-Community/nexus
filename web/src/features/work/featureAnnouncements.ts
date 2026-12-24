import type { FeatureTourSurface } from './featureTourDefinitions';

/**
 * Product discovery catalog, bundled with the actual application version.
 *
 * A feature is announced only in a surface where its target exists. Entries
 * must be added in the same PR as the feature; there is no remote tracking
 * pixel, runtime release service or inference from git commit titles.
 *
 * Increment revision when a material change should be announced again.
 */
export interface FeatureAnnouncement {
  id: string;
  revision: number;
  surfaces: readonly FeatureTourSurface[];
  /** Route kind accepted by the shared Nexus shell. */
  openSurface: string;
  target: string;
  title: string;
  summary: string;
  /** Optional tour step id, within the current surface. */
  tourStep?: string;
  /** Exists only in the phone layout; never offered on a computer. */
  phoneOnly?: boolean;
}

export const featureAnnouncements: readonly FeatureAnnouncement[] = [
  {
    id: 'manager-usage-history',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="manager-usage"]',
    title: 'discovery.managerUsageTitle',
    summary: 'discovery.managerUsageBody',
    tourStep: 'manager-usage',
  },
  {
    id: 'manager-executive-portal',
    revision: 9,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="manager-executive-overview"]',
    title: 'discovery.managerExecutiveTitle',
    summary: 'discovery.managerExecutiveBody',
    tourStep: 'manager-executive-overview',
  },
  {
    id: 'chat-team-collaboration',
    revision: 1,
    surfaces: ['chat'],
    openSurface: 'chat',
    target: '[data-tour="chat-team-proposal"]',
    title: 'discovery.chatTeamTitle',
    summary: 'discovery.chatTeamBody',
    tourStep: 'team-proposal',
  },
  {
    id: 'composer-idea-workspace',
    revision: 1,
    surfaces: ['composer-start'],
    openSurface: 'work',
    target: '[data-tour="composer-goal"]',
    title: 'discovery.composerWorkspaceTitle',
    summary: 'discovery.composerWorkspaceBody',
    tourStep: 'goal',
  },
  {
    id: 'composer-decision-inspector',
    revision: 1,
    surfaces: ['composer-session'],
    openSurface: 'work',
    target: '[data-tour="composer-inspector"]',
    title: 'discovery.composerInspectorTitle',
    summary: 'discovery.composerInspectorBody',
    tourStep: 'inspector',
  },
  {
    id: 'composer-offline-recovery',
    revision: 1,
    surfaces: ['composer-offline'],
    openSurface: 'work',
    target: '[data-tour="composer-offline-provider"]',
    title: 'discovery.composerOfflineTitle',
    summary: 'discovery.composerOfflineBody',
    tourStep: 'provider',
  },
  {
    id: 'direct-session-safe-cancel',
    revision: 1,
    surfaces: ['direct-session'],
    openSurface: 'work',
    target: '[data-tour="direct-session-cancel"]',
    title: 'discovery.directSessionCancelTitle',
    summary: 'discovery.directSessionCancelBody',
    tourStep: 'cancel',
  },
  {
    id: 'flow-review-journey',
    revision: 1,
    surfaces: ['flow-library'],
    openSurface: 'missions',
    target: '[data-tour="flow-tracks"]',
    title: 'discovery.flowJourneyTitle',
    summary: 'discovery.flowJourneyBody',
    tourStep: 'tracks',
  },
  {
    id: 'flow-pipeline-graph',
    revision: 1,
    surfaces: ['flow-editor'],
    openSurface: 'missions',
    target: '[data-tour="flow-canvas"]',
    title: 'discovery.flowGraphTitle',
    summary: 'discovery.flowGraphBody',
    tourStep: 'canvas',
  },
  {
    id: 'flow-maestro-durable-runs',
    revision: 1,
    surfaces: ['flow-editor'],
    openSurface: 'missions',
    target: '[data-tour="flow-maestro-missions"]',
    title: 'discovery.flowMaestroRunsTitle',
    summary: 'discovery.flowMaestroRunsBody',
    tourStep: 'maestro-missions',
  },
  {
    id: 'flow-mission-evidence',
    revision: 1,
    surfaces: ['flow-run'],
    openSurface: 'missions',
    target: '[data-tour="flow-run-status"]',
    title: 'discovery.flowEvidenceTitle',
    summary: 'discovery.flowEvidenceBody',
    tourStep: 'status',
  },
  {
    id: 'flow-comparison-lab',
    revision: 2,
    surfaces: ['flow-library'],
    openSurface: 'missions',
    target: '[data-tour="flow-comparison-entry"]',
    title: 'discovery.flowComparisonTitle',
    summary: 'discovery.flowComparisonBody',
    tourStep: 'comparison',
  },
  {
    id: 'manager-manual-subscriptions',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-manager-manual"]',
    title: 'discovery.managerManualTitle',
    summary: 'discovery.managerManualBody',
    tourStep: 'manager-manual',
  },
  {
    id: 'manager-allocation-history',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-manager-history"]',
    title: 'discovery.managerHistoryTitle',
    summary: 'discovery.managerHistoryBody',
    tourStep: 'manager-history',
  },
  {
    id: 'provider-host-session-connect',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-provider-discovery"]',
    title: 'discovery.providerDiscoveryTitle',
    summary: 'discovery.providerDiscoveryBody',
    tourStep: 'provider-discovery',
  },
  {
    id: 'usage-observed-windows',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-observed-windows"]',
    title: 'discovery.usageObservedWindowsTitle',
    summary: 'discovery.usageObservedWindowsBody',
    tourStep: 'usage-observed-windows',
  },
  {
    id: 'usage-monitoring-policy',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-monitoring-policy"]',
    title: 'discovery.usageMonitoringTitle',
    summary: 'discovery.usageMonitoringBody',
    tourStep: 'usage-monitoring-policy',
  },
  {
    id: 'usage-manager-report-coverage',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-manager-heatmap"]',
    title: 'discovery.managerCoverageTitle',
    summary: 'discovery.managerCoverageBody',
    tourStep: 'manager-coverage',
  },
  {
    id: 'usage-manager-cost-evidence',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-manager-cost"]',
    title: 'discovery.managerCostTitle',
    summary: 'discovery.managerCostBody',
    tourStep: 'manager-cost',
  },
  {
    id: 'usage-areas-and-diagnostics',
    revision: 1,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-diagnostics"]',
    title: 'discovery.usageDiagnosticsTitle',
    summary: 'discovery.usageDiagnosticsBody',
    tourStep: 'usage-diagnostics',
  },
  {
    id: 'account-balancing-panel',
    revision: 2,
    surfaces: ['resources'],
    openSurface: 'resources',
    target: '[data-tour="usage-balancing"]',
    title: 'discovery.accountBalancingTitle',
    summary: 'discovery.accountBalancingBody',
    tourStep: 'account-balancing',
  },
  {
    id: 'agent-terminal-follow',
    revision: 1,
    surfaces: ['agent-terminal'],
    openSurface: 'work',
    target: '[data-tour="agent-terminal-follow"]',
    title: 'discovery.agentTerminalFollowTitle',
    summary: 'discovery.agentTerminalFollowBody',
    tourStep: 'follow',
  },
  {
    id: 'notification-category-preferences',
    revision: 1,
    surfaces: ['settings'],
    openSurface: 'settings-notifications',
    target: '[data-tour="notification-category-settings"]',
    title: 'discovery.notificationCategoriesTitle',
    summary: 'discovery.notificationCategoriesBody',
    tourStep: 'notification-categories',
  },
  {
    id: 'agent-structured-attention-choice',
    revision: 1,
    surfaces: ['agent-terminal'],
    openSurface: 'work',
    target: '[data-tour="attention-structured-choice"]',
    title: 'discovery.agentAttentionChoiceTitle',
    summary: 'discovery.agentAttentionChoiceBody',
    tourStep: 'attention-choice',
  },
  {
    id: 'browser-design-inspect',
    revision: 1,
    surfaces: ['browser-inspector'],
    openSurface: 'terminals',
    target: '[data-tour="browser-inspector-entry"]',
    title: 'discovery.browserInspectTitle',
    summary: 'discovery.browserInspectBody',
    tourStep: 'selected-element',
  },
  {
    id: 'browser-visual-diff',
    revision: 1,
    surfaces: ['browser-inspector'],
    openSurface: 'terminals',
    target: '[data-tour="browser-visual-diff-tab"]',
    title: 'discovery.browserVisualDiffTitle',
    summary: 'discovery.browserVisualDiffBody',
    tourStep: 'visual-diff',
  },
  {
    id: 'workspace-sharing-viewer-grants',
    revision: 1,
    surfaces: ['projects'],
    openSurface: 'projects',
    target: '[data-tour="workspace-sharing-card"]',
    title: 'discovery.workspaceSharingTitle',
    summary: 'discovery.workspaceSharingBody',
    tourStep: 'workspace-sharing',
  },
  {
    id: 'workspace-named-snapshots',
    revision: 1,
    surfaces: ['workspace'],
    openSurface: 'terminals',
    target: '[data-tour="workspace-snapshots"]',
    title: 'discovery.workspaceSnapshotsTitle',
    summary: 'discovery.workspaceSnapshotsBody',
    tourStep: 'snapshots',
  },
  {
    id: 'agent-lifecycle-timeline',
    revision: 1,
    surfaces: ['agents'],
    openSurface: 'agents',
    target: '[data-tour="agent-timeline-entry"]',
    title: 'discovery.agentTimelineTitle',
    summary: 'discovery.agentTimelineBody',
    tourStep: 'timeline',
  },
  {
    id: 'agent-groups-task-worktree-feature',
    revision: 1,
    surfaces: ['agents'],
    openSurface: 'agents',
    target: '[data-tour="agent-groups"]',
    title: 'discovery.agentGroupsTitle',
    summary: 'discovery.agentGroupsBody',
    tourStep: 'groups',
  },
  {
    id: 'focus-queue',
    revision: 1,
    surfaces: ['notifications'],
    openSurface: 'work',
    target: '[data-tour="focus-queue"]',
    title: 'discovery.focusQueueTitle',
    summary: 'discovery.focusQueueBody',
    tourStep: 'queue',
  },
  {
    id: 'remote-access-sdk',
    revision: 4,
    surfaces: ['settings'],
    openSurface: 'settings',
    target: '[data-tour="remote-tunnel-card"]',
    title: 'discovery.remoteSdkTitle',
    summary: 'discovery.remoteSdkSummary',
    tourStep: 'remote-sdk',
  },
  {
    id: 'remote-access-stable-url',
    revision: 3,
    surfaces: ['settings'],
    openSurface: 'settings',
    target: '[data-tour="remote-tunnel-card"]',
    title: 'discovery.remoteStableUrlTitle',
    summary: 'discovery.remoteStableUrlBody',
    tourStep: 'remote-stable-url',
  },
  {
    id: 'remote-access-scoped-invitations',
    revision: 1,
    surfaces: ['settings'],
    openSurface: 'settings',
    target: '[data-tour="remote-devices-card"]',
    title: 'discovery.remoteRoleTitle',
    summary: 'discovery.remoteRoleBody',
    tourStep: 'remote-role',
  },
  {
    id: 'remote-access-push-notifications',
    revision: 1,
    surfaces: ['settings'],
    openSurface: 'settings',
    target: '[data-tour="remote-push-card"]',
    title: 'discovery.remotePushTitle',
    summary: 'discovery.remotePushBody',
    tourStep: 'remote-push',
  },
  {
    id: 'agents-git-diff-review',
    revision: 2,
    surfaces: ['agents'],
    openSurface: 'agents',
    target: '[data-tour="project-diff-review"]',
    title: 'discovery.agentsDiffReviewTitle',
    summary: 'discovery.agentsDiffReviewBody',
    tourStep: 'diff-review',
  },
  {
    id: 'mobile-agent-inbox',
    revision: 1,
    surfaces: ['mobile'],
    openSurface: 'mobile-agents',
    target: '[data-tour="mobile-agent-inbox"]',
    title: 'discovery.mobileInboxTitle',
    summary: 'discovery.mobileInboxBody',
    tourStep: 'agent-inbox',
    phoneOnly: true,
  },
] as const;

export const announcementStorageKey = (id: string) => `iapro:nexus:feature-announcement:v1:${id}`;

export function announcementsForSurface(
  surface: FeatureTourSurface,
  isPresent: (selector: string) => boolean = () => true,
): FeatureAnnouncement[] {
  return featureAnnouncements.filter(
    (item) => item.surfaces.includes(surface) && isPresent(item.target),
  );
}

export function isAnnouncementUnread(
  item: FeatureAnnouncement,
  storedRevision: string | null,
): boolean {
  const previous = Number(storedRevision);
  return storedRevision === null || !Number.isSafeInteger(previous) || previous < item.revision;
}

export function announcementTourIndex(
  item: FeatureAnnouncement,
  stepIds: readonly string[],
): number {
  const result = stepIds.indexOf(item.tourStep || '');
  return result < 0 ? 0 : result;
}
