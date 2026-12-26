import React from 'react';
import { ArrowDown, ArrowUp } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, IconButton, Input, Switch } from '../../design-system';
import type { KeyEdit } from './useVoiceSettings';
import { observedVoiceMinutes, voiceProviderStatus, type VoiceProviderView } from './voiceModel';
import styles from './VoiceSettings.module.scss';

export const VoiceProviderFields: React.FC<{
  provider: VoiceProviderView;
  position: number;
  total: number;
  apiKey?: KeyEdit;
  onEdit: (patch: Partial<VoiceProviderView>) => void;
  onKey: (patch: Partial<KeyEdit>) => void;
  onMove: (delta: -1 | 1) => void;
}> = ({ provider, position, total, apiKey, onEdit, onKey, onMove }) => {
  const { t } = useTranslation();
  const name = provider.label;
  const keyHint = apiKey?.remove
    ? t('voice.settings.keyWillGo')
    : provider.has_api_key
      ? t('voice.settings.keyKept')
      : provider.api_key_env
        ? t('voice.settings.keyFromEnv', { name: provider.api_key_env })
        : t('voice.settings.keyMissing');

  return (
    <section className={styles.provider} aria-label={name}>
      <header>
        <strong>
          {position}. {name}
        </strong>
        <Badge tone={provider.enabled && provider.configured ? 'success' : 'default'}>
          {t(voiceProviderStatus(provider), { status: provider.usage?.last_status })}
        </Badge>
        <span className={styles.move}>
          <IconButton
            label={t('voice.settings.moveUp', { name })}
            disabled={position === 1}
            onClick={() => onMove(-1)}
          >
            <ArrowUp size={14} aria-hidden="true" />
          </IconButton>
          <IconButton
            label={t('voice.settings.moveDown', { name })}
            disabled={position === total}
            onClick={() => onMove(1)}
          >
            <ArrowDown size={14} aria-hidden="true" />
          </IconButton>
        </span>
      </header>
      <Switch
        checked={provider.enabled}
        onChange={(enabled) => onEdit({ enabled })}
        label={t('voice.settings.useProvider', { name })}
      />
      <div className={styles.fields}>
        <label>
          <span>{t('voice.settings.model')}</span>
          <Input value={provider.model} onChange={(model) => onEdit({ model })} />
        </label>
        {provider.kind === 'cloudflare' ? (
          <label>
            <span>Cloudflare Account ID</span>
            <Input
              value={provider.account_id || ''}
              placeholder={provider.account_id_env || 'CLOUDFLARE_ACCOUNT_ID'}
              onChange={(account_id) => onEdit({ account_id })}
            />
          </label>
        ) : null}
        <label>
          <span>{t('voice.settings.apiKey')}</span>
          <Input
            type="password"
            autoComplete="off"
            value={apiKey?.value || ''}
            placeholder={keyHint}
            onChange={(value) => onKey(value ? { value, remove: false } : { value })}
          />
        </label>
        {provider.has_api_key ? (
          <Button onClick={() => onKey({ value: '', remove: !apiKey?.remove })}>
            {apiKey?.remove ? t('voice.settings.keepKey') : t('voice.settings.removeKey')}
          </Button>
        ) : null}
      </div>
      <p>
        {t('voice.settings.usage', {
          requests: provider.usage?.requests || 0,
          minutes: observedVoiceMinutes(provider.usage),
          failures: provider.usage?.failures || 0,
        })}
      </p>
    </section>
  );
};
