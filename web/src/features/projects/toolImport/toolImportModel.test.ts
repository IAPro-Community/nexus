import { describe, expect, it } from 'vitest';
import type { ToolConversation, ToolFolder, ToolPreview } from '../../../types';
import {
  MAX_CONVERSATIONS,
  chooseAccount,
  initialSelection,
  isFull,
  selectionItems,
  toggleConversation,
  toggleFolder,
} from './toolImportModel';

const folder = (path: string, over: Partial<ToolFolder> = {}): ToolFolder => ({
  name: path,
  path,
  kind: 'repo',
  suggested: false,
  ...over,
});
const talk = (id: string): ToolConversation => ({
  provider: 'claude',
  id,
  title: id,
  updated_at: '2027-01-01T00:00:00Z',
  accounts: [
    { profile_id: 'ia1', suggested: false, same_as_computer: false, command: '' },
    { profile_id: 'ia7', suggested: true, same_as_computer: true, command: '' },
  ],
});
const preview = (folders: ToolFolder[]): ToolPreview => ({
  conversations: true,
  tools: [
    { id: 'herdr', status: 'ready', folders },
    { id: 'orca', status: 'unsupported', folders: null },
  ],
});

describe('what the person chose to bring', () => {
  it('starts with the new repositories and no conversation', () => {
    const start = initialSelection(preview([folder('/a', { suggested: true }), folder('/b')]));
    expect(selectionItems(start)).toEqual([{ path: '/a' }]);
  });

  it('brings a new folder together with a conversation of it', () => {
    const next = toggleConversation(initialSelection(preview([])), folder('/a'), talk('x'));
    expect(next.folders).toEqual(['/a']);
    expect(selectionItems(next)).toEqual([
      { path: '/a', provider: 'claude', conversation_id: 'x', profile_id: 'ia7' },
    ]);
  });

  it('asks nothing for a folder that is a project already', () => {
    const known = folder('/a', { project_id: 'p1' });
    const next = toggleConversation(initialSelection(preview([])), known, talk('x'));
    expect(next.folders).toEqual([]);
    expect(toggleConversation(next, known, talk('x')).conversations).toEqual([]);
  });

  it('lets go of the conversations of a folder that is not wanted anymore', () => {
    const a = folder('/a');
    const both = toggleConversation(
      toggleConversation(initialSelection(preview([])), a, talk('x')),
      folder('/b'),
      talk('y'),
    );
    expect(selectionItems(toggleFolder(both, a))).toEqual([
      { path: '/b', provider: 'claude', conversation_id: 'y', profile_id: 'ia7' },
    ]);
  });

  it('keeps the account the person changed', () => {
    const next = toggleConversation(initialSelection(preview([])), folder('/a'), talk('x'));
    expect(selectionItems(chooseAccount(next, talk('x'), 'ia1'))[0].profile_id).toBe('ia1');
  });

  it('stops at the limit of conversations', () => {
    let next = initialSelection(preview([]));
    for (let at = 0; at < MAX_CONVERSATIONS + 2; at += 1) {
      next = toggleConversation(next, folder('/a'), talk(String(at)));
    }
    expect(next.conversations).toHaveLength(MAX_CONVERSATIONS);
    expect(isFull(next)).toBe(true);
    expect(isFull(toggleConversation(next, folder('/a'), talk('0')))).toBe(false);
  });
});
