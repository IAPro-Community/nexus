import React from 'react';
import type { useNexusConversationRuntime } from '../conversation';
import { appendDictation } from '../voice/appendDictation';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';

/** Dictates into the message field. The person reads it and sends it. */
export const ChatDictation: React.FC<{
  runtime: ReturnType<typeof useNexusConversationRuntime>;
  disabled: boolean;
}> = ({ runtime, disabled }) => (
  <VoiceCaptureButton
    context="field"
    disabled={disabled}
    onTranscript={(said) => {
      const composer = runtime.thread.composer;
      composer.setText(appendDictation(composer.getState().text, said));
    }}
  />
);
