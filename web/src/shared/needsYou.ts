import type { RuntimeSession } from '../types';
import { wasAttentionAnswered } from './attentionAnswered';

const ACTIVE_STATES = ['STARTING', 'RUNNING', 'WAITING', 'APPROVAL', 'DETACHED', 'HANDOFF'];
const ANSWERABLE_PROMPTS = ['yn', 'choice', 'free_text', 'native_status'];
// eslint-disable-next-line no-control-regex -- provider transport noise is not text
const UNREADABLE = /[\s\u0000-\u001F\u007F-\u009F\uFFFD]/g;

/**
 * A live session stopped on a question that can be read, answered or not. A
 * waiting state alone is not enough.
 */
export function hasQuestion(runtime: RuntimeSession): boolean {
  if (!ACTIVE_STATES.includes(runtime.state)) return false;
  if (!(runtime.attention_context ?? '').replace(UNREADABLE, '')) return false;
  if (runtime.attention_kind === 'needs_user') {
    return ANSWERABLE_PROMPTS.includes(runtime.prompt_kind ?? '');
  }
  // Explicit working/idle/completed/error clears a previous QUESTION reason.
  // Only older records without attention_kind may infer a wait from reason.
  if (runtime.attention_kind) return false;
  return runtime.attention_reason === 'QUESTION' || runtime.attention_reason === 'APPROVAL';
}

/**
 * The one rule for "this needs you": the server's answer when it came with
 * one, and the same rule (NeedsYou in the registry) otherwise.
 */
export function needsYou(runtime: RuntimeSession): boolean {
  return runtime.needs_you ?? (hasQuestion(runtime) && !wasAttentionAnswered(runtime));
}
