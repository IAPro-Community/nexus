import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { HudSettings } from '../hud/HudSettings';
import { VoiceSettings } from '../voice/VoiceSettings';
import { FeatureTour } from '../work/FeatureTour';
import { AppearanceSettings } from './AppearanceSettings';
import { CapacityMonitorSettings } from './CapacityMonitorSettings';
import { CostIntelligenceSettings } from './CostIntelligenceSettings';
import { DiagnosticsSettings } from './DiagnosticsSettings';
import { FeatureSwitches } from './FeatureSwitches';
import { ExtensionSettings } from './extensions/ExtensionSettings';
import { GeneralSettings } from './GeneralSettings';
import { IntelligenceSettings } from './IntelligenceSettings';
import { LocalUsageSettings } from './LocalUsageSettings';
import { NotificationSettings } from './NotificationSettings';
import { PublicProviderStatus } from './PublicProviderStatus';
import { RemoteAccessTab } from './RemoteAccessTab';
import { ResetSettings } from './ResetSettings';
import { SettingsNav } from './SettingsNav';
import {
  SETTINGS_SECTIONS,
  onSettingsSectionRequest,
  pendingSettingsSection,
  type SettingsSection,
} from './settingsSections';
import { useSystemUpdates } from './useSystemUpdates';
import styles from './SettingsSurface.module.scss';

export const SettingsSurface: React.FC<{
  onTour: () => void;
  /** Current project, used to scope feature discovery. */
  projectId?: string;
}> = ({ onTour, projectId = 'global' }) => {
  const { t } = useTranslation();
  const { VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  const updates = useSystemUpdates();
  const [requested, setSection] = useState<SettingsSection>(
    () => pendingSettingsSection() ?? 'appearance',
  );
  useEffect(() => onSettingsSectionRequest(setSection), []);

  const sections = SETTINGS_SECTIONS.filter((id) => id !== 'voice' || VOICE_ACTIONS_ENABLED);
  const section = sections.includes(requested) ? requested : 'appearance';
  // Text typed in these two stays while other sections are consulted.
  const [visited, setVisited] = useState<readonly SettingsSection[]>([]);
  if (!visited.includes(section)) setVisited([...visited, section]);
  const hasUpdate = updates.info?.nexus_update_available || updates.info?.update_available;

  return (
    <div className="nx-surface-scroll" data-feature-tour-scope="settings">
      <h1 className="nx-sr-only">{t('settings.title')}</h1>
      <div className={styles.page}>
        <SettingsNav
          sections={sections}
          active={section}
          notes={hasUpdate ? { general: t('settings.updateAvailable') } : {}}
          onSelect={setSection}
        />
        <div
          className={styles.panel}
          id="settings-panel"
          role="tabpanel"
          aria-labelledby={`settings-tab-${section}`}
          tabIndex={0}
        >
          {section === 'general' && <GeneralSettings updates={updates} onTour={onTour} />}
          {section === 'appearance' && <AppearanceSettings />}
          {section === 'notifications' && <NotificationSettings />}
          {section === 'remote' && <RemoteAccessTab />}
          {section === 'limits' && (
            <>
              <CapacityMonitorSettings />
              <ResetSettings />
              <CostIntelligenceSettings />
              <LocalUsageSettings />
              <PublicProviderStatus />
            </>
          )}
          {section === 'hud' && <HudSettings />}
          {visited.includes('intelligence') && (
            <div className={styles.kept} hidden={section !== 'intelligence'}>
              <IntelligenceSettings />
            </div>
          )}
          {section === 'extensions' && <ExtensionSettings />}
          {section === 'features' && <FeatureSwitches />}
          {visited.includes('voice') && (
            <div className={styles.kept} hidden={section !== 'voice'}>
              <VoiceSettings />
            </div>
          )}
          {section === 'diagnostics' && <DiagnosticsSettings />}
          <FeatureTour projectId={projectId} surface="settings" />
        </div>
      </div>
    </div>
  );
};
