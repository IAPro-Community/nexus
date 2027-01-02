// The shared instance, not the app setup: models import this and stay free of React.
import i18n from 'i18next';

// What the terminal host writes when the program sends no message of its own.
// The text itself must stay: an empty question does not count as "needs you".
const NO_PROVIDER_MESSAGE = 'Agent requires your attention in the terminal';

/**
 * Runtime attention text can contain replacement characters when a provider
 * emits bytes that are not valid UTF-8. Do not expose that transport artifact
 * in the shell; use a stable fallback instead.
 */
export function sanitizeAttentionText(value: unknown, fallback: string): string {
  if (typeof value !== 'string') return fallback;

  const sanitized = value
    .replace(/\uFFFD+/g, ' ')
    // eslint-disable-next-line no-control-regex -- provider transport noise
    .replace(/[\u0000-\u0008\u000B\u000C\u000E-\u001F\u007F]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

  if (sanitized === NO_PROVIDER_MESSAGE) return i18n.t('attention.needsTerminal');
  return sanitized || fallback;
}
