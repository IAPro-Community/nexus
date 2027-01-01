import React, { useEffect, useState } from 'react';
import { Download, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, ConfirmDialog, InlineAlert } from '../../design-system';
import { isLoopbackHostname } from '../../lib/networkHost';
import { nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';
import type { LocalTranscription } from './voiceModel';
import styles from './VoiceSettings.module.scss';

const megabytes = (bytes: number) => Math.round(bytes / 1_000_000);

/** Installs and removes the model that transcribes on this computer. */
export const LocalTranscriptionCard: React.FC<{
  initial?: LocalTranscription;
  onInUse?: (inUse: boolean) => void;
}> = ({ initial, onInUse }) => {
  const { t } = useTranslation();
  const [local, setLocal] = useState(initial);
  const [asking, setAsking] = useState<'install' | 'remove' | null>(null);
  const [error, setError] = useState('');
  const downloading = local?.state === 'downloading';
  const inUse = local?.state === 'ready';

  useEffect(() => onInUse?.(inUse), [inUse, onInUse]);

  useEffect(() => {
    if (!downloading) return;
    const id = window.setInterval(() => {
      void nexus.getVoiceSettings().then(
        (settings) => {
          setLocal(settings.local);
          // The microphones learn that the computer transcribes now.
          if (settings.local?.state === 'ready') {
            window.dispatchEvent(new CustomEvent('nexus:voice-settings'));
          }
        },
        () => {}, // the next reading, a second later, tries again
      );
    }, 1000);
    return () => window.clearInterval(id);
  }, [downloading]);

  if (!local?.available) return null;

  const run = async (action: () => Promise<LocalTranscription>) => {
    setAsking(null);
    setError('');
    try {
      setLocal(await action());
      window.dispatchEvent(new CustomEvent('nexus:voice-settings'));
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    }
  };
  // The server refuses installations from another device.
  const here = isLoopbackHostname(window.location.hostname);
  const size = megabytes(local.model_bytes);

  return (
    <div data-tour="voice-local">
      <SettingsCard title={t('voice.local.title')} hint={t('voice.local.hint', { size })}>
        {inUse ? (
          <p className={styles.localState}>
            <Badge tone="success">{t('voice.local.inUse')}</Badge> {t('voice.local.private')}
          </p>
        ) : null}
        {downloading ? (
          <div className={styles.localState}>
            <progress
              value={local.downloaded_bytes}
              max={local.model_bytes}
              aria-label={t('voice.local.downloading')}
            />
            <span role="status">
              {t('voice.local.progress', { done: megabytes(local.downloaded_bytes), size })}
            </span>
          </div>
        ) : null}
        {local.state === 'failed' ? (
          <InlineAlert tone="danger" title={t('voice.local.failed')}>
            {local.error}
          </InlineAlert>
        ) : null}
        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        <div>
          {!here ? (
            <p>{t('voice.local.onlyHere')}</p>
          ) : local.state === 'ready' || downloading ? (
            <Button
              onClick={() => (downloading ? void run(nexus.removeLocalVoice) : setAsking('remove'))}
            >
              <Trash2 size={14} aria-hidden="true" />{' '}
              {t(downloading ? 'common.cancel' : 'voice.local.remove')}
            </Button>
          ) : (
            <Button tone="brand" onClick={() => setAsking('install')}>
              <Download size={14} aria-hidden="true" /> {t('voice.local.install')}
            </Button>
          )}
        </div>
        <ConfirmDialog
          open={asking !== null}
          tone={asking === 'remove' ? 'danger' : 'brand'}
          title={t(asking === 'remove' ? 'voice.local.removeTitle' : 'voice.local.installTitle')}
          description={t(
            asking === 'remove' ? 'voice.local.removeBody' : 'voice.local.installBody',
            {
              size,
            },
          )}
          confirmLabel={t(asking === 'remove' ? 'voice.local.remove' : 'voice.local.install')}
          onConfirm={() =>
            void run(asking === 'remove' ? nexus.removeLocalVoice : nexus.installLocalVoice)
          }
          onCancel={() => setAsking(null)}
        />
      </SettingsCard>
    </div>
  );
};
