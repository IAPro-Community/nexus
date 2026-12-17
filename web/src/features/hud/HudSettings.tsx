import React, { useEffect, useState } from 'react';
import { EyeOff, PanelsTopLeft, ShieldCheck } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Card, Segmented, Switch } from '../../design-system';
import {
  loadHudPreferences,
  saveHudPreferences,
  type HudMode,
  type HudPresentationPreferences,
} from './hudModel';

export const HudSettings: React.FC = () => {
  const { t } = useTranslation();
  const [prefs, setPrefs] = useState<HudPresentationPreferences>(() => loadHudPreferences());

  useEffect(() => {
    const sync = () => setPrefs(loadHudPreferences());
    window.addEventListener('nexus:hud-preferences', sync);
    return () => window.removeEventListener('nexus:hud-preferences', sync);
  }, []);

  const patch = (changes: Partial<HudPresentationPreferences>) => {
    const next = { ...prefs, ...changes };
    setPrefs(next);
    saveHudPreferences(next);
  };

  return (
    <>
      <Card className="nx-settings-card">
        <div className="nx-settings-card__title">
          <PanelsTopLeft size={17} />
          <div>
            <strong>Nexus HUD</strong>
            <small>{t('hud.settings.intro')}</small>
          </div>
          <Badge tone="warning">{t('hud.settings.experimental')}</Badge>
        </div>
        <Switch
          checked={prefs.enabled}
          onChange={(enabled) => patch({ enabled })}
          label={t('hud.settings.enable')}
          description={t('hud.settings.enableDescription')}
        />
        <Segmented
          ariaLabel={t('hud.settings.modeLabel')}
          value={prefs.mode}
          onChange={(value) => patch({ mode: value as HudMode })}
          options={[
            { value: 'AUTO', label: 'Auto' },
            { value: 'CAPACITY', label: 'Capacity' },
            { value: 'RESOURCE', label: 'Resource' },
            { value: 'AGENT', label: 'Agent' },
            { value: 'MISSION', label: 'Mission' },
            { value: 'ALERT', label: 'Alert' },
            { value: 'MINIMAL', label: 'Minimal' },
          ]}
        />
      </Card>

      <Card className="nx-settings-card">
        <div className="nx-settings-card__title">
          <PanelsTopLeft size={17} />
          <div>
            <strong>{t('hud.settings.positionTitle')}</strong>
            <small>{t('hud.settings.positionDescription')}</small>
          </div>
        </div>
        <Segmented
          ariaLabel={t('hud.settings.surfaceLabel')}
          value={prefs.surfaceMode}
          onChange={(value) => patch({ surfaceMode: value === 'floating' ? 'floating' : 'docked' })}
          options={[
            { value: 'docked', label: 'Dock' },
            { value: 'floating', label: 'Floating' },
          ]}
        />
        {prefs.surfaceMode === 'docked' ? (
          <Segmented
            ariaLabel={t('hud.settings.dockLabel')}
            value={prefs.dock}
            onChange={(value) => patch({ dock: value === 'top' ? 'top' : 'bottom' })}
            options={[
              { value: 'top', label: t('hud.settings.dockTop') },
              { value: 'bottom', label: t('hud.settings.dockBottom') },
            ]}
          />
        ) : null}
      </Card>

      <Card className="nx-settings-card">
        <div className="nx-settings-card__title">
          <ShieldCheck size={17} />
          <div>
            <strong>{t('hud.settings.contentTitle')}</strong>
            <small>{t('hud.settings.contentDescription')}</small>
          </div>
        </div>
        <Switch
          checked={prefs.showCapacity}
          onChange={(showCapacity) => patch({ showCapacity })}
          label="Capacity"
        />
        <Switch
          checked={prefs.showRecommendation}
          onChange={(showRecommendation) => patch({ showRecommendation })}
          label="ResourceScheduler"
        />
        <Switch
          checked={prefs.showAgents}
          onChange={(showAgents) => patch({ showAgents })}
          label="Agents"
        />
        <Switch
          checked={prefs.showMissions}
          onChange={(showMissions) => patch({ showMissions })}
          label="Missions"
        />
        <Switch
          checked={prefs.showCost}
          onChange={(showCost) => patch({ showCost })}
          label="Cost Intelligence"
        />
        <Switch
          checked={prefs.mascotMotion}
          onChange={(mascotMotion) => patch({ mascotMotion })}
          label={t('hud.mascot.motion')}
          description={t('hud.mascot.motionDescription')}
        />
      </Card>

      <Card className="nx-settings-card">
        <div className="nx-settings-card__title">
          <EyeOff size={17} />
          <div>
            <strong>{t('hud.settings.privacyTitle')}</strong>
            <small>{t('hud.settings.privacyDescription')}</small>
          </div>
        </div>
        <Switch
          checked={prefs.privacyMode}
          onChange={(privacyMode) => patch({ privacyMode })}
          label={t('hud.settings.privacyEnable')}
          description={t('hud.settings.privacyHint')}
        />
      </Card>
    </>
  );
};
