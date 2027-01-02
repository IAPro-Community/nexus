import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { en, es, ptBR } from '../../i18n/resources';
import { featureTourSteps } from './featureTourDefinitions';

// Prevent documentation-only tours: all targets must correspond to actual
// UI anchors in the same release source. Browser tests still verify visibility.
const folder = dirname(fileURLToPath(import.meta.url));
const sourceFiles = [
  'ComposerStart.tsx',
  'ComposerHeader.tsx',
  'ComposerSurface.tsx',
  'ComposerSession.tsx',
  'ComposerDestinations.tsx',
  'DirectSessionLauncher.tsx',
  'ComposerReadOnlyHistory.tsx',
  'FlowRunsHistorySurface.tsx',
  'FlowDraftEditor.tsx',
  'FlowNewPlan.tsx',
  'FlowPlanList.tsx',
  'FlowRunSurface.tsx',
  'FlowRunHeader.tsx',
  'ComparisonLabPanel.tsx',
  '../overview/DecisionsCard.tsx',
  '../usage/UsageSurface.tsx',
  '../usage/AccountsArea.tsx',
  '../usage/AccountLimitRow.tsx',
  '../usage/AccountRowMenu.tsx',
  '../usage/HostAccountsSection.tsx',
  '../usage/UsageAreaTabs.tsx',
  '../usage/ManagerAccountsPanel.tsx',
  '../usage/ManagerOverviewPanel.tsx',
  '../usage/ManagerReportsPanel.tsx',
  '../usage/UsageBalancingPanel.tsx',
  '../../workspace/terminals/TerminalsToolbar.tsx',
  '../../nexus/AgentTerminal.tsx',
  '../../components/AttentionReply.tsx',
  '../mobile/AgentInbox.tsx',
  '../mobile/PhoneTerminalScreen.tsx',
  '../browser/BrowserSurface.tsx',
  '../browser/BrowserStudioLinks.tsx',
  '../agents/AgentsSurface.tsx',
  '../agents/AgentsToolbar.tsx',
  '../agents/AgentRosterTable.tsx',
  '../agents/AgentRowMenu.tsx',
  '../../notifications/FocusQueueSection.tsx',
  '../projects/ProjectManagerSurface.tsx',
  '../projects/ProjectsTable.tsx',
  '../projects/toolImport/ToolImportButton.tsx',
  '../settings/VersionsCard.tsx',
  '../voice/LocalTranscriptionCard.tsx',
  '../settings/remote/RemoteConnectionCard.tsx',
  '../settings/remote/RemoteDevicesCard.tsx',
  '../settings/remote/RemotePushCard.tsx',
  '../settings/remote/RemoteRecoveryCard.tsx',
  '../chat/ChatSurface.tsx',
  '../chat/ChatThread.tsx',
  '../chat/ChatTeamProposalCard.tsx',
  '../settings/NotificationCategorySettings.tsx',
  '../settings/FeatureSwitches.tsx',
  '../settings/GeneralSettings.tsx',
  '../settings/SettingsNav.tsx',
  '../sessions/SessionsSurface.tsx',
  '../outputs/OutputsSurface.tsx',
  '../maestro/MaestroSurface.tsx',
  '../sessions/SessionsTable.tsx',
  '../settings/extensions/ExtensionSettings.tsx',
  '../../workspace/WorkspaceSnapshotsControl.tsx',
];
const source = sourceFiles.map((file) => readFileSync(join(folder, file), 'utf8')).join('\n');

describe('Feature tour implementation parity', () => {
  it('only references anchors actually rendered by the feature surfaces', () => {
    for (const [surface, steps] of Object.entries(featureTourSteps)) {
      for (const step of steps) {
        const selector = step.target.match(/^\[data-tour="([^"]+)"\]$/)?.[1];
        expect(selector, `${surface}/${step.id}`).toBeTruthy();
        const hasLiteralAnchor = source.includes(`data-tour="${selector}"`);
        const hasConditionalAnchor = new RegExp(
          String.raw`data-tour=\{[^}]*["']${selector}["'][^}]*\}`,
        ).test(source);
        expect(
          hasLiteralAnchor || hasConditionalAnchor,
          `${surface}/${step.id} is not connected to a DOM element`,
        ).toBe(true);
      }
    }
  });
  it('provides translations for all scoped tour keys in all three locales', () => {
    const tourBlocks: Record<string, string>[] = [en.tour, es.tour, ptBR.tour];
    expect(tourBlocks).toHaveLength(3);
    for (const steps of Object.values(featureTourSteps)) {
      for (const step of steps) {
        for (const name of [step.title, step.body]) {
          const key = name.replace(/^tour\./, '');
          for (const block of tourBlocks) {
            expect(typeof block[key], name).toBe('string');
            expect(block[key].trim().length, name).toBeGreaterThan(0);
          }
        }
      }
    }
  });
});
