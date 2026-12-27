import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, InlineAlert, Segmented, Select, Switch } from '../../design-system';
import { nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import {
  loadHudPreferences,
  resolveWebHudStatus,
  saveHudPreferences,
  type HudMode,
  type HudPresentationPreferences,
  type WebHudStatus,
} from './hudModel';

const MODES: readonly HudMode[] = [
  'AUTO',
  'CAPACITY',
  'RESOURCE',
  'AGENT',
  'MISSION',
  'ALERT',
  'MINIMAL',
];
const CONTENT = [
  'showCapacity',
  'showRecommendation',
  'showAgents',
  'showMissions',
  'showCost',
] as const;

export const HudSettings: React.FC = () => {
  const { t } = useTranslation();
  const [prefs, setPrefs] = useState<HudPresentationPreferences>(() => loadHudPreferences());
  const [serverStatus, setServerStatus] = useState<WebHudStatus>('hidden');

  useEffect(() => {
    const sync = () => setPrefs(loadHudPreferences());
    window.addEventListener('nexus:hud-preferences', sync);
    return () => window.removeEventListener('nexus:hud-preferences', sync);
  }, []);

  useEffect(() => {
    if (!prefs.enabled) {
      setServerStatus('hidden');
      return;
    }
    let active = true;
    void nexus
      .getHUDState()
      .then((res) => {
        if (!active) return;
        setServerStatus(resolveWebHudStatus(true, res?.enabled, Boolean(res?.state), false));
      })
      .catch(() => {
        if (active) setServerStatus('unavailable');
      });
    return () => {
      active = false;
    };
  }, [prefs.enabled]);

  const patch = (changes: Partial<HudPresentationPreferences>) => {
    const next = { ...prefs, ...changes };
    setPrefs(next);
    saveHudPreferences(next);
  };

  return (
    <>
      <SettingsCard
        title="Nexus HUD"
        hint={t('hud.settings.intro')}
        badge={<Badge tone="warning">{t('hud.settings.experimental')}</Badge>}
      >
        <Switch
          checked={prefs.enabled}
          onChange={(enabled) => patch({ enabled })}
          label={t('hud.settings.enable')}
          description={t('hud.settings.enableDescription')}
        />
        {prefs.enabled && (serverStatus === 'disabled' || serverStatus === 'unavailable') ? (
          <InlineAlert
            tone="warning"
            title={
              serverStatus === 'disabled'
                ? t('hud.shell.projectionDisabled')
                : t('hud.shell.dataUnavailable')
            }
          >
            {serverStatus === 'disabled'
              ? t('hud.shell.projectionDisabledDetail')
              : t('hud.shell.projectionPendingDetail')}
          </InlineAlert>
        ) : null}
        <SettingsRow label={t('hud.settings.modeLabel')}>
          <Select
            aria-label={t('hud.settings.modeLabel')}
            value={prefs.mode}
            onChange={(value) => patch({ mode: value as HudMode })}
            options={MODES.map((mode) => ({ value: mode, label: t(`hud.settings.mode.${mode}`) }))}
          />
        </SettingsRow>
        <SettingsRow label={t('hud.settings.surfaceLabel')}>
          <Segmented
            ariaLabel={t('hud.settings.surfaceLabel')}
            value={prefs.surfaceMode}
            onChange={(value) =>
              patch({ surfaceMode: value === 'floating' ? 'floating' : 'docked' })
            }
            options={[
              { value: 'docked', label: t('hud.settings.docked') },
              { value: 'floating', label: t('hud.settings.floating') },
            ]}
          />
        </SettingsRow>
        {prefs.surfaceMode === 'docked' ? (
          <SettingsRow label={t('hud.settings.dockLabel')}>
            <Segmented
              ariaLabel={t('hud.settings.dockLabel')}
              value={prefs.dock}
              onChange={(value) => patch({ dock: value === 'top' ? 'top' : 'bottom' })}
              options={[
                { value: 'top', label: t('hud.settings.dockTop') },
                { value: 'bottom', label: t('hud.settings.dockBottom') },
              ]}
            />
          </SettingsRow>
        ) : null}
      </SettingsCard>

      <SettingsCard title={t('hud.settings.contentTitle')}>
        {CONTENT.map((key) => (
          <Switch
            key={key}
            checked={prefs[key]}
            onChange={(checked) => patch({ [key]: checked })}
            label={t(`hud.settings.show.${key}`)}
          />
        ))}
        <Switch
          checked={prefs.mascotMotion}
          onChange={(mascotMotion) => patch({ mascotMotion })}
          label={t('hud.mascot.motion')}
          description={t('hud.mascot.motionDescription')}
        />
        <Switch
          checked={prefs.privacyMode}
          onChange={(privacyMode) => patch({ privacyMode })}
          label={t('hud.settings.privacyEnable')}
          description={t('hud.settings.privacyHint')}
        />
      </SettingsCard>
    </>
  );
};
