// Read-only system diagnostics panel inside Settings > Diagnostics (alongside
// SystemDiagnosticsCard). Intentionally internal diagnostics rather than a
// user-facing product feature announcement in featureAnnouncements.ts.
import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, InlineAlert } from '../../design-system';
import {
  OPTIONAL_FEATURE_KEYS,
  useOptionalFeatures,
  type OptionalFeatureKey,
} from '../../app/composerFlowFlag';
import { SettingsCard } from '../../shared/SettingsCard';
import styles from './OptionalFeaturesPanel.module.scss';

const FEATURE_LABEL_KEYS: Record<OptionalFeatureKey, { titleKey: string; descKey: string }> = {
  COMPOSER: {
    titleKey: 'settings.features.composerTitle',
    descKey: 'settings.features.composerDesc',
  },
  FLOW: {
    titleKey: 'settings.features.flowTitle',
    descKey: 'settings.features.flowDesc',
  },
  MISSIONS: {
    titleKey: 'settings.features.missionsTitle',
    descKey: 'settings.features.missionsDesc',
  },
  PARALLEL_CHALLENGE: {
    titleKey: 'settings.features.parallelChallengeTitle',
    descKey: 'settings.features.parallelChallengeDesc',
  },
  COMPARISON_LAB: {
    titleKey: 'settings.features.comparisonLabTitle',
    descKey: 'settings.features.comparisonLabDesc',
  },
  VOICE_ACTIONS: {
    titleKey: 'settings.features.voiceActionsTitle',
    descKey: 'settings.features.voiceActionsDesc',
  },
  NEX_PROACTIVITY: {
    titleKey: 'settings.features.nexProactivityTitle',
    descKey: 'settings.features.nexProactivityDesc',
  },
  DESIGN_INSPECT: {
    titleKey: 'settings.features.designInspectTitle',
    descKey: 'settings.features.designInspectDesc',
  },
  VISUAL_DIFF: {
    titleKey: 'settings.features.visualDiffTitle',
    descKey: 'settings.features.visualDiffDesc',
  },
  SMART_LAYOUTS: {
    titleKey: 'settings.features.smartLayoutsTitle',
    descKey: 'settings.features.smartLayoutsDesc',
  },
  DEVICE_PREVIEW: {
    titleKey: 'settings.features.devicePreviewTitle',
    descKey: 'settings.features.devicePreviewDesc',
  },
};

export const OptionalFeaturesPanel: React.FC<{
  snapshot?: ReturnType<typeof useOptionalFeatures>;
}> = ({ snapshot }) => {
  const { t } = useTranslation();
  const storeFeatures = useOptionalFeatures();
  const features = snapshot ?? storeFeatures;

  return (
    <SettingsCard
      title={t('settings.features.title')}
      hint={t('settings.features.subtitle')}
      badge={
        features.OPTIONAL_FEATURES_ENABLED ? null : (
          <Badge>{t('settings.features.coreDirectMode')}</Badge>
        )
      }
    >
      {!features.OPTIONAL_FEATURES_ENABLED ? (
        <div>
          <InlineAlert tone="info" title={t('settings.features.howToEnableTitle')}>
            {t('settings.features.howToEnableDesc')}
          </InlineAlert>
        </div>
      ) : null}
      <ul className={styles.features} aria-label={t('settings.features.listAria')}>
        {OPTIONAL_FEATURE_KEYS.map((key) => (
          <li key={key} data-testid={`feature-flag-${key}`}>
            <div>
              <strong>{t(FEATURE_LABEL_KEYS[key].titleKey)}</strong>
              <p>{t(FEATURE_LABEL_KEYS[key].descKey)}</p>
              <code>{`NEXUS_FEATURE_${key}=true`}</code>
            </div>
            <Badge tone={features.FLAGS[key] ? 'success' : 'default'}>
              {t(features.FLAGS[key] ? 'settings.features.active' : 'settings.features.inactive')}
            </Badge>
          </li>
        ))}
      </ul>
    </SettingsCard>
  );
};
