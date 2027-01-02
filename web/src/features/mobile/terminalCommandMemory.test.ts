// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { logoutSession } from '../../api';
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

  it('forgets everything when the person signs out', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, status: 204 }));
    rememberCommand('export TOKEN=abc');
    toggleSavedCommand('make deploy');
    await logoutSession();
    expect(savedCommands()).toEqual([]);
    expect(recentCommands()).toEqual([]);
    vi.unstubAllGlobals();
  });

  it('keeps what was saved when the session only expires', () => {
    rememberCommand('make test');
    toggleSavedCommand('make test');
    window.dispatchEvent(new CustomEvent('nexus:session-expired'));
    expect(recentCommands()).toEqual([]);
    expect(savedCommands()).toEqual(['make test']);
  });
});
