import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog, InlineAlert, Switch } from '../../design-system';
import {
  OPTIONAL_FEATURE_KEYS,
  applyOptionalFeatureSnapshot,
  isWorkspaceFeature,
  loadOptionalFeatures,
  optionalFeatureValue,
  rememberWorkspaceFeatureBaseline,
  setPendingWorkspaceFeature,
  useOptionalFeatures,
  type OptionalFeatureKey,
} from '../../app/composerFlowFlag';
import { NexusAPIError, nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';

const FEATURE_TEXTS: Record<OptionalFeatureKey, string> = {
  COMPOSER: 'composer',
  FLOW: 'flow',
  MISSIONS: 'missions',
  PARALLEL_CHALLENGE: 'parallelChallenge',
  COMPARISON_LAB: 'comparisonLab',
  VOICE_ACTIONS: 'voiceActions',
  DESIGN_INSPECT: 'designInspect',
  VISUAL_DIFF: 'visualDiff',
  SMART_LAYOUTS: 'smartLayouts',
  DEVICE_PREVIEW: 'devicePreview',
};

/** Features no screen of the web app uses: a switch here would change nothing. */
const WITHOUT_SCREEN = new Set<OptionalFeatureKey>(['PARALLEL_CHALLENGE']);

/** Every optional feature with its own switch. The server keeps the choice. */
export const FeatureSwitches: React.FC = () => {
  const { t } = useTranslation();
  const { FLAGS, SOURCES, LOADED, PENDING, SETTINGS_ERROR, MISSIONS_HELD } = useOptionalFeatures();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [confirmMissions, setConfirmMissions] = useState(false);
  const [confirmReset, setConfirmReset] = useState(false);

  const save = async (key: OptionalFeatureKey, enabled: boolean, confirmPendingWork = false) => {
    if (saving) return;
    setSaving(true);
    setError('');
    try {
      const snapshot = confirmPendingWork
        ? await nexus.setFeature(key, enabled, { confirmPendingWork: true })
        : await nexus.setFeature(key, enabled);
      // Tabs and layout are chosen when the page opens. Changing them under an
      // open workspace could save one layout over the other.
      if (isWorkspaceFeature(key)) setPendingWorkspaceFeature(key, enabled, snapshot);
      else applyOptionalFeatureSnapshot(snapshot);
    } catch (cause) {
      if (
        key === 'MISSIONS' &&
        enabled &&
        !confirmPendingWork &&
        cause instanceof NexusAPIError &&
        cause.code === 'PENDING_MISSION_WORK'
      ) {
        setConfirmMissions(true);
        return;
      }
      // Turning Missions off takes effect before the server pauses its workers.
      // Re-read after a partial failure so the switch reflects server authority.
      if (key === 'MISSIONS') {
        rememberWorkspaceFeatureBaseline(key);
        const snapshot = await loadOptionalFeatures();
        const serverEnabled = optionalFeatureValue(snapshot, key);
        if (serverEnabled !== null) setPendingWorkspaceFeature(key, serverEnabled, snapshot);
      }
      if (cause instanceof NexusAPIError && cause.code === 'MISSION_PAUSE_INCOMPLETE') {
        setError(t('settings.features.missionsPauseIncomplete'));
        return;
      }
      if (cause instanceof NexusAPIError && cause.code === 'MISSION_RECOVERY_FAILED') {
        setError(t('settings.features.missionsRecoveryFailed'));
        return;
      }
      setError(t('settings.features.saveErrorBody'));
    } finally {
      setSaving(false);
    }
  };

  const needsReload = OPTIONAL_FEATURE_KEYS.some(
    (key) => PENDING[key] !== undefined && PENDING[key] !== FLAGS[key],
  );

  const resetCorruptSettings = async () => {
    setSaving(true);
    setError('');
    try {
      const snapshot = await nexus.resetFeatures();
      applyOptionalFeatureSnapshot(null);
      applyOptionalFeatureSnapshot(snapshot);
    } catch (cause) {
      await loadOptionalFeatures();
      if (cause instanceof NexusAPIError && cause.code === 'MISSION_PAUSE_INCOMPLETE') {
        setError(t('settings.features.missionsPauseIncomplete'));
      } else {
        setError(t('settings.features.saveErrorBody'));
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <div data-tour="feature-switches">
      <SettingsCard
        title={t('settings.features.title')}
        hint={t('settings.features.subtitle')}
        busy={saving}
      >
        {SETTINGS_ERROR ? (
          <div role="alert">
            <InlineAlert tone="danger" title={t('settings.features.loadErrorTitle')}>
              <p>{error || t('settings.features.corruptSettingsBody')}</p>
              <Button disabled={saving} onClick={() => setConfirmReset(true)}>
                {t('settings.features.resetCorruptSettings')}
              </Button>
            </InlineAlert>
          </div>
        ) : !LOADED ? (
          <div role="alert">
            <InlineAlert tone="danger" title={t('settings.features.loadErrorTitle')}>
              <p>{t('settings.features.loadErrorBody')}</p>
              <Button disabled={saving} onClick={() => void loadOptionalFeatures()}>
                {t('settings.features.retryLoad')}
              </Button>
            </InlineAlert>
          </div>
        ) : error ? (
          <div role="alert">
            <InlineAlert tone="danger" title={t('settings.features.saveError')}>
              {error}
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
        {MISSIONS_HELD && LOADED && !SETTINGS_ERROR ? (
          <div role="status">
            <InlineAlert tone="warning" title={t('settings.features.missionsHeldTitle')}>
              <p>{t('settings.features.missionsHeldBody')}</p>
            </InlineAlert>
          </div>
        ) : null}
        {LOADED &&
          !SETTINGS_ERROR &&
          OPTIONAL_FEATURE_KEYS.filter((key) => !WITHOUT_SCREEN.has(key)).map((key) => {
            const locked = SOURCES[key] === 'environment';
            const description = t(`settings.features.${FEATURE_TEXTS[key]}Desc`);
            return (
              <Switch
                key={key}
                checked={PENDING[key] ?? FLAGS[key]}
                disabled={locked || saving}
                onChange={(enabled) => void save(key, enabled)}
                label={t(`settings.features.${FEATURE_TEXTS[key]}Title`)}
                description={
                  locked ? `${description} ${t('settings.features.locked')}` : description
                }
              />
            );
          })}
      </SettingsCard>
      <ConfirmDialog
        open={confirmMissions}
        title={t('settings.features.missionsEnableConfirmTitle')}
        description={t('settings.features.missionsEnableConfirmBody')}
        confirmLabel={t('settings.features.missionsEnableConfirm')}
        tone="warning"
        onConfirm={() => {
          setConfirmMissions(false);
          void save('MISSIONS', true, true);
        }}
        onCancel={() => setConfirmMissions(false)}
      />
      <ConfirmDialog
        open={confirmReset}
        title={t('settings.features.resetCorruptSettingsTitle')}
        description={t('settings.features.resetCorruptSettingsBody')}
        confirmLabel={t('settings.features.resetCorruptSettings')}
        tone="warning"
        onConfirm={() => {
          setConfirmReset(false);
          void resetCorruptSettings();
        }}
        onCancel={() => setConfirmReset(false)}
      />
    </div>
  );
};
