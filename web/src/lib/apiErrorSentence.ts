import i18n from 'i18next';

const NOT_FOUND = [
  'NOT_FOUND',
  'PROJECT_NOT_FOUND',
  'SESSION_NOT_FOUND',
  'MISSION_NOT_FOUND',
  'RUNTIME_NOT_RUNNING',
];

/**
 * Codes the server also gives to other failures, and when each one means what
 * its sentence says. "Not found" reads the same for a missing program or folder.
 */
const ONLY_WHEN: Record<string, (status: number, said: string) => boolean> = {
  ...Object.fromEntries(
    NOT_FOUND.map((code) => [
      code,
      (status: number, said: string) => status === 404 && !/[/\\]/.test(said),
    ]),
  ),
  AUTH_REQUIRED: (_, said) => said === 'authentication required',
  FORBIDDEN: (_, said) => said.startsWith('read-only session'),
  RATE_LIMITED: (status) => status === 429,
};

/** The sentence for a refusal, in the person's language; empty keeps the computer's words. */
export function apiErrorSentence(status: number, code?: string, said = ''): string {
  if (!code || !i18n.isInitialized || !i18n.exists(`apiErrors.${code}`)) return '';
  return (ONLY_WHEN[code]?.(status, said) ?? true) ? i18n.t(`apiErrors.${code}`) : '';
}
