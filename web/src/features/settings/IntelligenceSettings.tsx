import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Input, Segmented, Spinner } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import type { IntelligenceMode } from '../../types';
import { FieldGroup } from './FieldGroup';
import { IntelligenceMemoriesPanel } from './IntelligenceMemoriesPanel';
import { IntelligenceProviderCombo } from './IntelligenceProviderCombo';
import styles from './SettingsForm.module.scss';
import { useIntelligence } from './useIntelligence';

export const IntelligenceSettings: React.FC = () => {
  const { t } = useTranslation();
  const { stored, draft, profiles, busy, error, probe, changed, edit, load, save, test } =
    useIntelligence();

  const state = () => {
    if (!stored) return '';
    if (changed) return t('settings.intelligence.unsaved');
    if (stored.mode === 'OFF') return t('settings.intelligence.offHint');
    if (!stored.available) return stored.error || t('settings.intelligence.notReady');
    return probe ? '' : t('settings.intelligence.untested');
  };

  return (
    <>
      <SettingsCard
        title={t('settings.intelligence.title')}
        hint={t('settings.intelligence.hint')}
        busy={busy !== ''}
      >
        {error ? (
          <div>
            <InlineAlert tone="danger" title={t('settings.intelligence.failed')}>
              {error}
            </InlineAlert>
          </div>
        ) : null}
        {!stored ? (
          <div>
            {error ? (
              <Button onClick={() => void load()}>{t('settings.tryAgain')}</Button>
            ) : (
              <Spinner />
            )}
          </div>
        ) : (
          <>
            <SettingsRow label={t('settings.intelligence.source')} hint={state()}>
              <Segmented
                ariaLabel={t('settings.intelligence.source')}
                value={draft.mode}
                onChange={(mode) => edit({ mode: mode as IntelligenceMode })}
                options={[
                  { value: 'OFF', label: t('settings.intelligence.off') },
                  { value: 'CLI', label: t('settings.intelligence.cli') },
                  { value: 'OPENAI_COMPATIBLE', label: t('settings.intelligence.api') },
                ]}
              />
            </SettingsRow>
            {draft.mode === 'CLI' ? (
              <div>
                <IntelligenceProviderCombo
                  accounts={profiles}
                  provider={draft.provider}
                  profile={draft.profile}
                  model={draft.model}
                  onChange={(next) => edit({ ...next, model: next.model ?? draft.model })}
                />
              </div>
            ) : null}
            {draft.mode !== 'OFF' ? (
              <FieldGroup title={t('settings.intelligence.connection')}>
                {draft.mode === 'OPENAI_COMPATIBLE' ? (
                  <>
                    <label>
                      <span>{t('settings.intelligence.baseUrl')}</span>
                      <Input
                        value={draft.base_url || ''}
                        onChange={(base_url) => edit({ base_url })}
                        placeholder="https://"
                      />
                    </label>
                    {/* A key file is refused by the server: a remote caller could
                        point base_url at themselves and read the local file
                        through the test. Keys come from environment variables. */}
                    <label>
                      <span>{t('settings.intelligence.keyEnv')}</span>
                      <Input
                        value={draft.api_key_env || ''}
                        onChange={(api_key_env) => edit({ api_key_env })}
                        placeholder="OPENAI_API_KEY"
                        mono
                      />
                    </label>
                  </>
                ) : null}
                <label>
                  <span>{t('settings.intelligence.model')}</span>
                  <Input
                    value={draft.model || ''}
                    onChange={(model) => edit({ model })}
                    placeholder={t('settings.intelligence.modelDefault')}
                  />
                </label>
              </FieldGroup>
            ) : null}
            {probe ? (
              <div>
                <InlineAlert
                  tone={probe.ok ? 'success' : 'danger'}
                  title={t(
                    probe.ok ? 'settings.intelligence.testOk' : 'settings.intelligence.testFailed',
                  )}
                >
                  {probe.ok ? t('settings.intelligence.testOkDetail') : probe.detail}
                </InlineAlert>
              </div>
            ) : null}
            <div className={styles.actions}>
              <Button
                disabled={busy !== '' || changed || draft.mode === 'OFF'}
                onClick={() => void test()}
              >
                {busy === 'testing'
                  ? t('settings.intelligence.testing')
                  : t('settings.intelligence.test')}
              </Button>
              <Button tone="brand" onClick={() => void save()} disabled={busy !== '' || !changed}>
                {busy === 'saving'
                  ? t('settings.intelligence.saving')
                  : t('settings.intelligence.save')}
              </Button>
            </div>
          </>
        )}
      </SettingsCard>
      <IntelligenceMemoriesPanel />
    </>
  );
};
