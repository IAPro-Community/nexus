// @vitest-environment jsdom
import { beforeEach, expect, it } from 'vitest';
import { readComposerDraft, saveComposerDraft } from './composerDraft';

beforeEach(() => window.sessionStorage.clear());

it('keeps the text of each owner apart and forgets it once empty', () => {
  saveComposerDraft('a', { goal: 'ship it', source: ' ' });
  saveComposerDraft('b', { goal: 'other' });
  expect(readComposerDraft('a')).toEqual({ goal: 'ship it' });
  saveComposerDraft('a', { goal: '' });
  expect(readComposerDraft('a')).toEqual({});
  expect(readComposerDraft('b')).toEqual({ goal: 'other' });
});

it('ignores a damaged record', () => {
  window.sessionStorage.setItem('nexus:composer:draft:a', '{"goal":1');
  expect(readComposerDraft('a')).toEqual({});
  window.sessionStorage.setItem('nexus:composer:draft:a', '{"goal":1}');
  expect(readComposerDraft('a')).toEqual({});
});
