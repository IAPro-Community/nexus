import React from 'react';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { VoiceCaptureControls, type VoiceCaptureButtonProps } from './VoiceCaptureControls';
import { VoiceNotice } from './VoiceNotice';
import styles from './VoiceCaptureButton.module.scss';

export { invalidateVoiceSettingsCache } from './voiceSettingsCache';

const classes = {
  wrap: styles.wrap,
  button: styles.button,
  time: styles.time,
  status: styles.srStatus,
  spin: styles.spin,
};

export const VoiceCaptureButton: React.FC<VoiceCaptureButtonProps> = (props) => {
  const { VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  return VOICE_ACTIONS_ENABLED ? (
    <VoiceCaptureControls
      {...props}
      classes={classes}
      failure={(anchor, text) => <VoiceNotice anchor={anchor} text={text} />}
    />
  ) : null;
};
