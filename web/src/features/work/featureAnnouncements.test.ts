import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { en, es, ptBR } from '../../i18n/resources';
import {
  announcementTargetForSurface,
  announcementsForSurface,
  announcementStorageKey,
  announcementTourIndex,
  featureAnnouncements,
  isAnnouncementUnread,
} from './featureAnnouncements';
import { featureTourSteps } from './featureTourDefinitions';

const folder = dirname(fileURLToPath(import.meta.url));
const sourcePaths = [
  'ComposerStart.tsx',
  'ComposerSurface.tsx',
  'ComposerSession.tsx',
  'ComposerHeader.tsx',
  'ComposerDestinations.tsx',
  'ComposerReadOnlyHistory.tsx',
  'DirectSessionLauncher.tsx',
  'FlowRunsHistorySurface.tsx',
  'FlowDraftEditor.tsx',
  'FlowNewPlan.tsx',
  'FlowPlanList.tsx',
  'FlowRunSurface.tsx',
  'FlowRunHeader.tsx',
  'ComparisonLabPanel.tsx',
  '../overview/DecisionsCard.tsx',
  '../usage/UsageSurface.tsx',
  '../usage/UsageBalancingPanel.tsx',
  '../usage/AccountsArea.tsx',
  '../usage/AccountLimitRow.tsx',
  '../usage/AccountRowMenu.tsx',
  '../usage/HostAccountsSection.tsx',
  '../usage/UsageAreaTabs.tsx',
  '../usage/ManagerAccountsPanel.tsx',
  '../usage/ManagerOverviewPanel.tsx',
  '../usage/ManagerReportsPanel.tsx',
  '../agents/AgentsSurface.tsx',
  '../agents/AgentsToolbar.tsx',
  '../browser/BrowserStudioLinks.tsx',
  '../agents/AgentRosterTable.tsx',
  '../agents/AgentRowMenu.tsx',
  '../../workspace/terminals/TerminalsToolbar.tsx',
  '../../nexus/AgentTerminal.tsx',
  '../../components/AttentionReply.tsx',
  '../mobile/AgentInbox.tsx',
  '../mobile/PhoneTerminalScreen.tsx',
  '../browser/BrowserSurface.tsx',
  '../../notifications/FocusQueueSection.tsx',
  '../projects/ProjectManagerSurface.tsx',
  '../projects/ProjectsTable.tsx',
  '../projects/toolImport/ToolImportButton.tsx',
  '../settings/remote/RemoteConnectionCard.tsx',
  '../settings/remote/RemoteDevicesCard.tsx',
  '../settings/remote/RemotePushCard.tsx',
  '../settings/remote/RemoteRecoveryCard.tsx',
  '../chat/ChatSurface.tsx',
  '../chat/ChatThread.tsx',
  '../chat/ChatTeamProposalCard.tsx',
  '../settings/NotificationCategorySettings.tsx',
  '../settings/FeatureSwitches.tsx',
  '../settings/SettingsNav.tsx',
  '../sessions/SessionsSurface.tsx',
  '../outputs/OutputsSurface.tsx',
  '../maestro/MaestroSurface.tsx',
  '../sessions/SessionsTable.tsx',
  '../settings/extensions/ExtensionSettings.tsx',
  '../settings/GeneralSettings.tsx',
  '../../workspace/WorkspaceSnapshotsControl.tsx',
  '../settings/VersionsCard.tsx',
  '../voice/LocalTranscriptionCard.tsx',
];
const uiSources = sourcePaths.map((path) => readFileSync(join(folder, path), 'utf8')).join('\n');

describe('release-aware contextual feature discovery', () => {
  it('has stable and unique revisioned feature identities', () => {
    expect(featureAnnouncements.length).toBeGreaterThan(0);
    expect(new Set(featureAnnouncements.map((item) => item.id)).size).toBe(
      featureAnnouncements.length,
    );
    for (const item of featureAnnouncements) {
      expect(item.id).toMatch(/^[a-z0-9-]+$/);
      expect(Number.isSafeInteger(item.revision) && item.revision > 0).toBe(true);
      expect(item.surfaces.length).toBeGreaterThan(0);
      expect(item.title).toMatch(/^discovery\./);
      expect(item.summary).toMatch(/^discovery\./);
      expect(item.target).toMatch(/^\[data-tour="[a-z0-9-]+"\]$/);
    }
  });

  it('announces workspace auto-restore as an explicit opt-in setting', () => {
    expect(
      featureAnnouncements.find((entry) => entry.id === 'workspace-auto-restore'),
    ).toMatchObject({
      revision: 2,
      openSurface: 'settings-general',
      surfaces: ['settings'],
      target: '[data-tour="workspace-auto-restore"]',
      tourStep: 'workspace-auto-restore',
    });
    expect(en.discovery.workspaceAutoRestoreBody).toMatch(/off by default/i);
    expect(ptBR.discovery.workspaceAutoRestoreBody).toMatch(/desativada por padrão/i);
    expect(es.discovery.workspaceAutoRestoreBody).toMatch(/desactivada por defecto/i);
  });

  it('announces the home page and side menu on the decisions they lead to', () => {
    expect(
      featureAnnouncements.find((entry) => entry.id === 'home-decisions-and-side-menu'),
    ).toMatchObject({
      openSurface: 'overview',
      surfaces: ['overview'],
      target: '[data-tour="overview-decisions"]',
      tourStep: 'home-decisions',
    });
  });

  it('opens account resets in the existing resources tour', () => {
    expect(featureAnnouncements.find((entry) => entry.id === 'quota-resets')).toMatchObject({
      revision: 1,
      openSurface: 'resources',
      tourStep: 'quota-resets',
      target: '[data-tour="quota-resets"]',
    });
  });

  it('opens the feature controls in their own Settings section', () => {
    expect(featureAnnouncements.find((entry) => entry.id === 'feature-switches')).toMatchObject({
      revision: 2,
      openSurface: 'settings-features',
      surfaces: ['settings'],
      target: '[data-tour="feature-switches"]',
      tourStep: 'feature-switches',
    });
  });

  it('does not announce controls absent from a surface', () => {
    const items = announcementsForSurface(
      'flow-editor',
      (selector) => selector === '[data-tour="flow-canvas"]',
    );
    expect(items.every((item) => item.target === '[data-tour="flow-canvas"]')).toBe(true);
    expect(announcementsForSurface('composer-start', () => false)).toHaveLength(0);
  });

  it('only targets existing controls and matching guided steps', () => {
    for (const item of featureAnnouncements) {
      for (const surface of item.surfaces) {
        const target = announcementTargetForSurface(item, surface);
        const selector = target.match(/data-tour="([^"]+)"/)?.[1] || '';
        const targetIsConditionalMonitoringControl =
          selector === 'usage-monitoring-policy' &&
          uiSources.includes("data-tour={canControl ? 'usage-monitoring-policy' : undefined}");
        expect(
          uiSources.includes(`data-tour="${selector}"`) || targetIsConditionalMonitoringControl,
          item.id,
        ).toBe(true);
        expect(
          featureTourSteps[surface].some(
            (step) => step.target === target && step.id === item.tourStep,
          ),
          item.id,
        ).toBe(true);
      }
    }
  });

  it('localizes every notice in the three supported languages', () => {
    const translations: Record<string, string>[] = [en.discovery, es.discovery, ptBR.discovery];
    expect(translations).toHaveLength(3);
    for (const item of featureAnnouncements) {
      for (const key of [item.title, item.summary]) {
        const token = key.replace('discovery.', '');
        for (const translation of translations) {
          expect(typeof translation[token], key).toBe('string');
          expect(translation[token].trim().length, key).toBeGreaterThan(0);
        }
      }
    }
  });

  it('does not reannounce an acknowledged revision, but reannounces a newer one', () => {
    const item = featureAnnouncements[0];
    expect(isAnnouncementUnread(item, null)).toBe(true);
    expect(isAnnouncementUnread(item, String(item.revision))).toBe(false);
    expect(isAnnouncementUnread(item, String(item.revision + 1))).toBe(false);
    expect(
      isAnnouncementUnread({ ...item, revision: item.revision + 1 }, String(item.revision)),
    ).toBe(true);
    expect(isAnnouncementUnread(item, 'invalid')).toBe(true);
  });

  it('stores acknowledgements by feature identity, not by project', () => {
    const key = announcementStorageKey(featureAnnouncements[0].id);
    expect(key).not.toContain('project:');
    expect(key).not.toBe(announcementStorageKey(featureAnnouncements[1].id));
  });

  it('invites previous mobile readers to discover terminal recovery and direct typing', () => {
    const item = featureAnnouncements.find((entry) => entry.id === 'mobile-terminal');
    expect(item).toMatchObject({
      revision: 13,
      openSurface: 'terminals',
      phoneOnly: true,
      tourStep: 'watch-and-type',
    });
    if (item) expect(isAnnouncementUnread(item, '10')).toBe(true);
  });

  it('announces Mission admission recovery in both terminal surfaces', () => {
    expect(
      featureAnnouncements.find((entry) => entry.id === 'terminal-mission-admission-recovery'),
    ).toMatchObject({
      revision: 2,
      openSurface: 'terminals',
      surfaces: ['agent-terminal', 'mobile-terminal'],
      target: '[data-tour="agent-terminal-follow"]',
      targetsBySurface: { 'mobile-terminal': '[data-tour="mobile-terminal"]' },
      tourStep: 'mission-admission-recovery',
      title: 'discovery.terminalMissionRecoveryTitle',
      summary: 'discovery.terminalMissionRecoveryBody',
    });
  });

  it('announces the more specific mobile review outcomes', () => {
    const item = featureAnnouncements.find((entry) => entry.id === 'mobile-start-review');
    expect(item?.revision).toBe(5);
    expect(ptBR.discovery.mobileStartBody).toContain('Uma recusa aparece separada');
    expect(en.discovery.mobileStartBody).toContain('A refusal is shown separately');
    expect(es.discovery.mobileStartBody).toContain('El rechazo se muestra por separado');
    expect(ptBR.discovery.mobileStartBody).toContain('evidência de verificação');
    expect(en.discovery.mobileStartBody).toContain('verification evidence');
    expect(es.discovery.mobileStartBody).toContain('evidencia de verificación');
  });

  it('announces the separately opt-in preventive balancing control', () => {
    const balancing = featureAnnouncements.find((item) => item.id === 'account-balancing-panel');
    expect(balancing?.revision).toBe(3);
    expect(en.usage.balancing.preventiveDescription).toContain('off by default');
    expect(es.usage.balancing.preventiveDescription).toContain('desactivada por defecto');
    expect(ptBR.usage.balancing.preventiveDescription).toContain('desligada por padrão');
  });

  it('announces the updated Manager executive portal revision', () => {
    const manager = featureAnnouncements.find((item) => item.id === 'manager-executive-portal');
    expect(manager?.revision).toBe(10);
    expect(manager?.target).toBe('[data-tour="manager-executive-overview"]');
    expect(manager?.surfaces).toContain('resources');
  });

  it('announces the usage history together with its default local reading', () => {
    const usage = featureAnnouncements.find((item) => item.id === 'manager-usage-history');
    expect(usage?.target).toBe('[data-tour="manager-usage"]');
    expect(featureTourSteps.resources.map((step) => step.id)).toContain(usage?.tourStep);
    expect(ptBR.discovery.managerUsageBody).toContain('ligada por padrão');
    expect(en.discovery.managerUsageBody).toContain('on by default');
    expect(es.discovery.managerUsageBody).toContain('activada por defecto');
  });

  it('opens the relevant step rather than always starting at the beginning', () => {
    const item = featureAnnouncements.find((entry) => entry.id === 'composer-idea-workspace');
    expect(item).toBeDefined();
    const ids = featureTourSteps['composer-start'].map((step) => step.id);
    expect(announcementTourIndex(item!, ids)).toBe(1);
    expect(announcementTourIndex(item!, ['purpose'])).toBe(0);
  });
});
