import { describe, expect, it } from 'vitest';
import { buildNexWorkspaceChatDraft, MAX_NEX_WORKSPACE_DRAFT_CHARACTERS } from './nexChatHandoff';
import type { NexV2ChatTurn } from './nexV2Types';

const LABELS = {
  contextHeading: 'Context from NEX (editable, not sent):',
  currentRequestHeading: 'Current request:',
  continuePrompt: 'Continue from this context.',
  omittedNotice: '[Earlier context omitted to fit the character limit.]',
  userRole: 'You',
  assistantRole: 'NEX',
};

describe('NEX to Workspace Chat handoff draft', () => {
  it('preserves the current draft exactly when there is no conversation history', () => {
    expect(buildNexWorkspaceChatDraft([], '  investigate this  ', LABELS)).toBe(
      '  investigate this  ',
    );
  });

  it('carries the transcript and source into an editable, unsent prompt', () => {
    const history: NexV2ChatTurn[] = [
      { role: 'user', content: 'Why did the build stop?' },
      {
        role: 'assistant',
        content: 'The latest snapshot shows a failing CI task.',
        source: 'nexus_snapshot',
      },
    ];

    const result = buildNexWorkspaceChatDraft(history, 'Prepare a fix', LABELS);

    expect(result).toContain('You: Why did the build stop?');
    expect(result).toContain('NEX [nexus_snapshot]: The latest snapshot shows a failing CI task.');
    expect(result).toContain('Current request:\nPrepare a fix');
    expect(Array.from(result).length).toBeLessThanOrEqual(MAX_NEX_WORKSPACE_DRAFT_CHARACTERS);
  });

  it('keeps the current request and trims old transcript when the limit is reached', () => {
    const history: NexV2ChatTurn[] = [
      { role: 'user', content: 'Old context '.repeat(900) },
      { role: 'assistant', content: 'Latest useful result '.repeat(900) },
    ];
    const currentDraft = 'continue with this request';

    const result = buildNexWorkspaceChatDraft(history, currentDraft, LABELS);

    expect(Array.from(result).length).toBeLessThanOrEqual(MAX_NEX_WORKSPACE_DRAFT_CHARACTERS);
    expect(result).toContain(LABELS.omittedNotice);
    expect(result).toContain(`Current request:\n${currentDraft}`);
    expect(result.endsWith(currentDraft)).toBe(true);
  });
});
