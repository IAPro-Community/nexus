import type { RuntimeSession } from '../types';
import { hasQuestion, needsYou } from './needsYou';

/** The CLI itself, or its protocol, said what it is doing. */
export function isReported(runtime: RuntimeSession): boolean {
  return runtime.attention_source === 'SIGNALLED' || runtime.attention_source === 'AUTHORITATIVE';
}

/**
 * What a row says about a session. A running process alone does not prove
 * that the agent is working, and words read on the screen prove nothing:
 * without a report from the CLI the session is only "active".
 */
export function runtimeStatus(runtime: RuntimeSession): string {
  switch (isReported(runtime) ? runtime.attention_kind : undefined) {
    case 'working':
      return 'WORKING';
    case 'completed':
      return 'COMPLETED';
    case 'error':
      return 'FAILED';
    case 'idle':
      return 'IDLE';
    default:
      return runtime.state === 'RUNNING' ? 'ACTIVE' : runtime.state;
  }
}

/** The session stopped on a question, answered or not. */
export function asksSomething(runtime: RuntimeSession): boolean {
  return hasQuestion(runtime);
}

/** The session waits for a person and nobody has answered yet. */
export function waitsForAnswer(runtime: RuntimeSession): boolean {
  return needsYou(runtime);
}

export function folderName(path: string): string {
  return path.split(/[\\/]/).filter(Boolean).pop() ?? '';
}
