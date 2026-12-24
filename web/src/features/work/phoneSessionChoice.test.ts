// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest';
import {
  initialAccountId,
  lastPhoneSessionChoice,
  rememberPhoneSessionChoice,
} from './phoneSessionChoice';

describe('new session on a phone', () => {
  beforeEach(() => localStorage.clear());

  it('remembers the last project and account', () => {
    expect(lastPhoneSessionChoice()).toEqual({ projectId: '', accountId: '' });
    rememberPhoneSessionChoice({ projectId: 'loja', accountId: 'a' });
    expect(lastPhoneSessionChoice()).toEqual({ projectId: 'loja', accountId: 'a' });
    localStorage.setItem('iapro:nexus:mobile-new-agent:v1', '[broken');
    expect(lastPhoneSessionChoice().accountId).toBe('');
  });

  it('never preselects an account that cannot run', () => {
    const accounts = [{ id: 'a' }, { id: 'b' }];
    expect(initialAccountId(accounts, 'a', 'b')).toBe('a');
    expect(initialAccountId(accounts, 'gone', 'b')).toBe('b');
    expect(initialAccountId(accounts, 'gone', '')).toBe('');
  });
});
