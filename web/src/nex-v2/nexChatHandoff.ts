import type { NexV2ChatTurn } from './nexV2Types';

export const MAX_NEX_WORKSPACE_DRAFT_CHARACTERS = 8000;

export interface NexChatHandoffLabels {
  contextHeading: string;
  currentRequestHeading: string;
  continuePrompt: string;
  omittedNotice: string;
  userRole: string;
  assistantRole: string;
}

const characterCount = (value: string) => Array.from(value).length;

const tailCharacters = (value: string, count: number) => Array.from(value).slice(-count).join('');

export function buildNexWorkspaceChatDraft(
  history: NexV2ChatTurn[],
  currentDraft: string,
  labels: NexChatHandoffLabels,
): string {
  if (history.length === 0) return currentDraft;

  const suffix = currentDraft
    ? `\n\n${labels.currentRequestHeading}\n${currentDraft}`
    : `\n\n${labels.continuePrompt}`;
  const heading = labels.contextHeading;
  const availableForHistory =
    MAX_NEX_WORKSPACE_DRAFT_CHARACTERS - characterCount(`${heading}\n\n${suffix}`);
  if (availableForHistory <= 0) return currentDraft;

  const transcript = history
    .map((turn) => {
      const role = turn.role === 'user' ? labels.userRole : labels.assistantRole;
      const source = turn.role === 'assistant' && turn.source ? ` [${turn.source}]` : '';
      return `${role}${source}: ${turn.content}`;
    })
    .join('\n\n');
  if (characterCount(transcript) <= availableForHistory) {
    return `${heading}\n\n${transcript}${suffix}`;
  }

  const omission = `${labels.omittedNotice}\n\n`;
  const retainedCharacters = availableForHistory - characterCount(omission);
  if (retainedCharacters <= 0) return currentDraft;

  const recentTranscript = tailCharacters(transcript, retainedCharacters);
  return `${heading}\n\n${omission}${recentTranscript}${suffix}`;
}
