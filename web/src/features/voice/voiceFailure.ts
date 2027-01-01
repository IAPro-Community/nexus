type Failure = { status?: number; payload?: { attempts?: { status?: string }[] | null } };

const CAUSES: Record<string, string> = {
  AUTH_ERROR: 'errorKey',
  RATE_LIMITED: 'errorLimit',
  QUOTA_EXHAUSTED: 'errorLimit',
  TEMPORARILY_UNAVAILABLE: 'errorUnavailable',
  MISCONFIGURED: 'errorMisconfigured',
  INVALID_REQUEST: 'errorAudio',
};

/** Which message explains a transcription that did not come back. */
export function voiceFailureKey(error: unknown): string {
  // fetch rejects with a TypeError when the computer cannot be reached.
  if (error instanceof TypeError) return 'offline';
  const { status, payload } = (error ?? {}) as Failure;
  if (status === 413) return 'errorAudio';
  const attempts = payload?.attempts ?? [];
  // A provider that was actually reached says more than one left unconfigured.
  const attempt = attempts.find((entry) => entry.status !== 'MISCONFIGURED') ?? attempts[0];
  return CAUSES[attempt?.status ?? ''] ?? 'failed';
}
