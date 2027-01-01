// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest';
import {
  recentCommands,
  rememberCommand,
  savedCommands,
  toggleSavedCommand,
} from './terminalCommandMemory';

beforeEach(() => localStorage.clear());

describe('phone command memory', () => {
  it('keeps recent commands in memory only, newest first and without repeats', () => {
    rememberCommand('make test');
    rememberCommand('git status');
    rememberCommand('make test');
    rememberCommand('two\nlines');
    rememberCommand('x'.repeat(201));
    expect(recentCommands().slice(0, 2)).toEqual(['make test', 'git status']);
    expect(recentCommands()).not.toContain('two\nlines');
    // A typed answer can be a password: nothing is written to the device.
    expect(localStorage.length).toBe(0);
  });

  it('stores a command only when the person saves it, and removes it again', () => {
    expect(toggleSavedCommand('make test')).toEqual(['make test']);
    expect(savedCommands()).toEqual(['make test']);
    expect(toggleSavedCommand('make test')).toEqual([]);
  });
});
