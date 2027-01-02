import i18n from './i18n';
import { voiceMessages } from '../features/voice/voiceMessages';

for (const [language, mobile] of Object.entries(voiceMessages)) {
  i18n.addResourceBundle(language, 'translation', { mobile }, true, false);
}
