import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { nexus } from '../../nexus/api';
import { transcribesHere } from '../voice/voiceSettingsCache';

/**
 * No agent program listens to audio. Says, before sending, whether the words
 * will reach the agent and which service will hear them.
 */
export function useAudioNotice(hasAudio: boolean): string {
  const { t } = useTranslation();
  const { VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  const [transcriber, setTranscriber] = useState<string | null | undefined>(undefined);
  useEffect(() => {
    if (!hasAudio || !VOICE_ACTIONS_ENABLED) return;
    let active = true;
    nexus.getVoiceSettings().then(
      (settings) => {
        if (!active) return;
        const provider = settings.enabled
          ? [...(settings.providers ?? [])]
              .sort((a, b) => a.priority - b.priority)
              .find((item) => item.enabled && item.configured)
          : undefined;
        if (settings.enabled && transcribesHere(settings)) setTranscriber(t('voice.local.name'));
        else setTranscriber(provider ? provider.label || provider.id : null);
      },
      () => active && setTranscriber(null),
    );
    return () => {
      active = false;
    };
  }, [VOICE_ACTIONS_ENABLED, hasAudio, t]);
  if (!hasAudio) return '';
  if (!VOICE_ACTIONS_ENABLED || transcriber === null) return t('workspaceChat.audioNotHeard');
  return transcriber ? t('workspaceChat.audioTranscribed', { service: transcriber }) : '';
}
