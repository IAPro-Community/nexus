import type { RuntimeSession } from '../types';
import { hasQuestion, needsYou } from './needsYou';

/**
 * What a row says about a session. A running process alone does not prove
 * that the agent is working, so without that evidence it is only "active".
 */
export function runtimeStatus(runtime: RuntimeSession): string {
  switch (runtime.attention_kind) {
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
