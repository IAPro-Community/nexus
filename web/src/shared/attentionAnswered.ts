import type { RuntimeSession } from '../types';

/** The answer to the current question was sent; the agent has not reacted yet. */
export function wasAttentionAnswered(runtime: RuntimeSession): boolean {
  const revision = runtime.attention_revision ?? 0;
  return revision > 0 && (runtime.attention_submitted_revision ?? 0) >= revision;
}
