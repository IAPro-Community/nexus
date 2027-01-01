import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Select, Spinner, Switch } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import { LocalTranscriptionCard } from './LocalTranscriptionCard';
import { useVoiceSettings } from './useVoiceSettings';
import { VoiceProviderFields } from './VoiceProviderFields';
import styles from './VoiceSettings.module.scss';

const LANGUAGES = [
  { value: 'pt', label: 'Português' },
  { value: 'en', label: 'English' },
  { value: 'es', label: 'Español' },
];

export const VoiceSettings: React.FC = () => {
  const { t } = useTranslation();
  const voice = useVoiceSettings();
  const { draft, providers, error } = voice;
  const [localInUse, setLocalInUse] = useState(false);
  const failure = error ? (
    <div>
      <InlineAlert tone="danger" title={t('voice.settings.failed')}>
        {error}
      </InlineAlert>
    </div>
  ) : null;

  if (!draft)
    return (
      <SettingsCard title={t('voice.settings.title')}>
        {failure}
        <div>
          {error ? (
            <Button onClick={() => void voice.load()}>{t('settings.tryAgain')}</Button>
          ) : (
            <Spinner />
          )}
        </div>
      </SettingsCard>
    );

  return (
    <>
      <SettingsCard title={t('voice.settings.title')} hint={t('voice.settings.privacy')}>
        <Switch
          checked={draft.enabled}
          onChange={(enabled) => voice.edit({ enabled })}
          label={t('voice.settings.enable')}
          description={t('voice.settings.enableHint')}
        />
        <Switch
          checked={draft.terminal_enabled}
          onChange={(terminal_enabled) => voice.edit({ terminal_enabled })}
          label={t('voice.settings.terminal')}
          description={t('voice.settings.terminalHint')}
        />
        <Switch
          checked={draft.nexus_control_enabled}
          onChange={(nexus_control_enabled) => voice.edit({ nexus_control_enabled })}
          label={t('voice.settings.control')}
          description={t('voice.settings.controlHint')}
        />
        <SettingsRow label={t('voice.settings.language')}>
          <Select
            aria-label={t('voice.settings.language')}
            value={draft.language || ''}
            onChange={(language) => voice.edit({ language })}
            options={[{ value: '', label: t('voice.settings.automatic') }, ...LANGUAGES]}
          />
        </SettingsRow>
        <SettingsRow label={t('voice.settings.limit')}>
          <Select
            aria-label={t('voice.settings.limit')}
            value={String(draft.max_capture_seconds)}
            onChange={(value) => voice.edit({ max_capture_seconds: Number(value) })}
            options={[30, 60, 90, 120].map((seconds) => ({
              value: String(seconds),
              label: t('voice.settings.seconds', { seconds }),
            }))}
          />
        </SettingsRow>
      </SettingsCard>
      <SettingsCard
        title={t('voice.settings.providers')}
        hint={t('voice.settings.providersHint')}
        busy={voice.saving}
      >
        {localInUse ? (
          <div>
            <InlineAlert tone="info">{t('voice.local.othersIdle')}</InlineAlert>
          </div>
        ) : null}
        <Switch
          checked={draft.automatic_fallback}
          onChange={(automatic_fallback) => voice.edit({ automatic_fallback })}
          label={t('voice.settings.fallback')}
          description={t('voice.settings.fallbackHint')}
        />
        {providers.map((provider, index) => (
          <VoiceProviderFields
            key={provider.id}
            provider={provider}
            position={index + 1}
            total={providers.length}
            apiKey={voice.keys[provider.id]}
            onEdit={(patch) => voice.editProvider(provider.id, patch)}
            onKey={(patch) => voice.editKey(provider.id, patch)}
            onMove={(delta) => voice.moveProvider(provider.id, delta)}
          />
        ))}
        {failure}
        <div className={styles.actions}>
          <span role="status">{voice.saved ? t('voice.settings.saved') : ''}</span>
          <Button tone="brand" onClick={() => void voice.save()} disabled={voice.saving}>
            {voice.saving ? t('voice.settings.saving') : t('voice.settings.save')}
          </Button>
        </div>
      </SettingsCard>
      <LocalTranscriptionCard initial={draft.local} onInUse={setLocalInUse} />
    </>
  );
};
