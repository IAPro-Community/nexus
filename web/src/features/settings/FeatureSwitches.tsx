import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Switch } from '../../design-system';
import {
  OPTIONAL_FEATURE_KEYS,
  applyOptionalFeatureSnapshot,
  isWorkspaceFeature,
  useOptionalFeatures,
  type OptionalFeatureKey,
} from '../../app/composerFlowFlag';
import { nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';

const FEATURE_TEXTS: Record<OptionalFeatureKey, string> = {
  COMPOSER: 'composer',
  FLOW: 'flow',
  MISSIONS: 'missions',
  PARALLEL_CHALLENGE: 'parallelChallenge',
  COMPARISON_LAB: 'comparisonLab',
  VOICE_ACTIONS: 'voiceActions',
  NEX_PROACTIVITY: 'nexProactivity',
  DESIGN_INSPECT: 'designInspect',
  VISUAL_DIFF: 'visualDiff',
  SMART_LAYOUTS: 'smartLayouts',
  DEVICE_PREVIEW: 'devicePreview',
};

/** Every optional feature with its own switch. The server keeps the choice. */
export const FeatureSwitches: React.FC = () => {
  const { t } = useTranslation();
  const { FLAGS, SOURCES, LOADED } = useOptionalFeatures();
  // Saved on the server, waiting for the page to open with it.
  const [waiting, setWaiting] = useState<Partial<Record<OptionalFeatureKey, boolean>>>({});
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const save = async (key: OptionalFeatureKey, enabled: boolean) => {
    if (saving) return;
    setSaving(true);
    setError('');
    try {
      const snapshot = await nexus.setFeature(key, enabled);
      // Tabs and layout are chosen when the page opens. Changing them under an
      // open workspace could save one layout over the other.
      if (isWorkspaceFeature(key)) setWaiting((current) => ({ ...current, [key]: enabled }));
      else applyOptionalFeatureSnapshot(snapshot, Object.keys(waiting) as OptionalFeatureKey[]);
    } catch (e) {
      setError(e instanceof Error ? e.message : t('settings.features.saveError'));
    } finally {
      setSaving(false);
    }
  };

  const needsReload = OPTIONAL_FEATURE_KEYS.some(
    (key) => waiting[key] !== undefined && waiting[key] !== FLAGS[key],
  );

  return (
    <div data-tour="feature-switches">
      <SettingsCard
        title={t('settings.features.title')}
        hint={t('settings.features.subtitle')}
        busy={saving}
      >
        {error || !LOADED ? (
          <div role="alert">
            <InlineAlert tone="danger" title={t('settings.features.saveError')}>
              {error || t('settings.features.loadError')}
            </InlineAlert>
          </div>
        ) : null}
        {needsReload ? (
          <div role="status">
            <InlineAlert tone="info" title={t('settings.features.reloadTitle')}>
              <p>{t('settings.features.reloadBody')}</p>
              <Button onClick={() => window.location.reload()}>
                {t('settings.features.reload')}
              </Button>
            </InlineAlert>
          </div>
        ) : null}
        {LOADED &&
          OPTIONAL_FEATURE_KEYS.map((key) => {
            const locked = SOURCES[key] === 'environment';
            const description = t(`settings.features.${FEATURE_TEXTS[key]}Desc`);
            return (
              <Switch
                key={key}
                checked={waiting[key] ?? FLAGS[key]}
                disabled={locked}
                onChange={(enabled) => void save(key, enabled)}
                label={t(`settings.features.${FEATURE_TEXTS[key]}Title`)}
                description={
                  locked ? `${description} ${t('settings.features.locked')}` : description
                }
              />
            );
          })}
      </SettingsCard>
    </div>
  );
};
