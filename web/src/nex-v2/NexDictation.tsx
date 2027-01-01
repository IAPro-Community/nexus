import React, { useEffect, useState } from 'react';
import { setVoiceTransport } from '../features/voice/voiceTransport';
import { VoiceCaptureControls } from '../features/voice/VoiceCaptureControls';
import { authedFetch } from './nexTransport';
import './nexVoiceMessages';
import styles from './NexChatTab.module.scss';

/** What the recorder reads to explain a failure: the status and who refused. */
async function read<T>(response: Response): Promise<T> {
  const payload = (await response.json().catch(() => null)) as T;
  if (!response.ok)
    throw Object.assign(new Error('voice request refused'), { status: response.status, payload });
  return payload;
}

setVoiceTransport({
  settings: async () => read(await authedFetch('/api/v1/voice/settings')),
  transcribe: async (body, signal) =>
    read(await authedFetch('/api/v1/voice/transcribe', { method: 'POST', body, signal })),
});

const classes = {
  wrap: styles.dictation,
  button: styles.sendBtn,
  time: styles.micTime,
  status: '',
  spin: '',
};

async function voiceActionsOn(): Promise<boolean> {
  const snapshot = await read<{ global?: boolean; features?: Record<string, boolean> }>(
    await authedFetch('/api/v1/system/features'),
  );
  return snapshot?.global === true && snapshot.features?.VOICE_ACTIONS === true;
}

/** Dictates into the message field. The person reads it and sends it. */
const NexDictation: React.FC<{
  sessionKey: string;
  disabled: boolean;
  onSaid: (said: string) => void;
}> = ({ sessionKey, disabled, onSaid }) => {
  const [on, setOn] = useState(false);
  const [feedback, setFeedback] = useState('');

  useEffect(() => {
    let mounted = true;
    // Without an answer there is no microphone; typing keeps working.
    void voiceActionsOn()
      .then((value) => mounted && setOn(value))
      .catch(() => undefined);
    return () => {
      mounted = false;
    };
  }, []);

  if (!on) return null;
  return (
    <>
      <VoiceCaptureControls
        context="field"
        sessionKey={sessionKey}
        disabled={disabled}
        classes={classes}
        onFeedback={setFeedback}
        onTranscript={onSaid}
      />
      <p className={styles.micStatus} role="status" aria-live="polite" data-nex-dictation-status>
        {feedback}
      </p>
    </>
  );
};

export default NexDictation;
