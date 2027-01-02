import type { RuntimeSession } from '../types';
import { isHonestNeedsUser } from '../app/documentTitle';
import { attentionResponseGuardForRuntime } from './attentionResponseGuard';

export function shouldRenderAttentionCard(runtime: RuntimeSession): boolean {
  return isHonestNeedsUser(runtime);
}

/** Pure UI contract: Yes/No only for honest yn waits. */
export function attentionCardActions(runtime: RuntimeSession): {
  showYesNo: boolean;
  showTextInput: boolean;
  showStructuredChoices: boolean;
  showOpenTerminal: boolean;
} {
  if (!shouldRenderAttentionCard(runtime)) {
    return {
      showYesNo: false,
      showTextInput: false,
      showStructuredChoices: false,
      showOpenTerminal: false,
    };
  }
  const promptKind = runtime.prompt_kind || 'free_text';
  const canReply = attentionResponseGuardForRuntime(runtime) !== null;
  const showStructuredChoices =
    canReply &&
    runtime.attention_source === 'AUTHORITATIVE' &&
    (runtime.attention_options || []).length > 0;
  return {
    showYesNo: canReply && runtime.attention_source === 'INFERRED' && promptKind === 'yn',
    showTextInput:
      canReply &&
      runtime.attention_source === 'INFERRED' &&
      (promptKind === 'yn' || promptKind === 'free_text' || promptKind === 'choice'),
    showStructuredChoices,
    showOpenTerminal: true,
  };
}
