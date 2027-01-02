import { describe, expect, it } from 'vitest';
import { terminalSuggestions } from './terminalSuggestions';

describe('phone terminal draft suggestions', () => {
  it.each([
    ['git s', 'git status'],
    ['Git d', 'git diff'],
    ['npm run ', 'npm run build'],
    ['go t', 'go test ./...'],
    ['ls -', 'ls -la'],
    ['pw', 'pwd'],
    ['c', 'cd'],
  ])('completes the entire prefix %s', (draft, expected) => {
    expect(terminalSuggestions(draft)).toContain(expected);
  });

  it('offers a short list in a stable order without completing arguments or prose', () => {
    const options = terminalSuggestions('g');
    expect(options.slice(0, 2)).toEqual(['git status', 'git diff']);
    expect(options.length).toBeLessThanOrEqual(4);
    expect(terminalSuggestions('git diff src')).toEqual([]);
    expect(terminalSuggestions('run git s')).toEqual([]);
  });

  it('keeps native commands scoped to the matching provider', () => {
    expect(terminalSuggestions('/', 'codex')).toEqual(['/diff', '/skills', '/mention', '/model']);
    expect(terminalSuggestions('/sk', 'codex')).toEqual(['/skills']);
    expect(terminalSuggestions('/st', 'claude')).toEqual(['/status']);
    expect(terminalSuggestions('/mo', 'OpenCode')).toEqual(['/models']);
    expect(terminalSuggestions('/mo', 'codex')).toEqual(['/model']);
    expect(terminalSuggestions('/st', 'gemini')).toEqual(['/stats']);
    expect(terminalSuggestions('/cl', 'agy')).toEqual(['/clear']);
    expect(terminalSuggestions('/sk', 'opencode')).toEqual([]);
    for (const provider of [undefined, 'unknown', 'shell', 'constructor']) {
      expect(terminalSuggestions('/', provider)).toEqual([]);
      expect(terminalSuggestions('/s', provider)).toEqual([]);
    }
  });

  it('never offers to replace a completed command or a non-command draft', () => {
    for (const draft of [
      '',
      ' ',
      ' git',
      'git\t',
      'git\n',
      'git\rstatus',
      'git\u0000',
      'git\u001b',
      'git;',
      'git status',
      'cd',
      'pwd',
      '/skills',
      '/diff\n',
      '/etc/',
      '/nexus',
    ]) {
      expect(terminalSuggestions(draft, 'codex')).toEqual([]);
    }
  });
});
