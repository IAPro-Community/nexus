import { describe, expect, it } from 'vitest';
import type { ManagerAssignment, ProviderAccount } from '../../types';
import { managerRows, managerWindows } from './managerAccountsModel';

const now = Date.parse('2026-12-17T12:00:00Z');
const account: ProviderAccount = {
  id: 'codex:team', provider: 'codex', profile: 'team', display_name: 'Team',
  authenticated: true, is_default: false, available: true, quota_remaining: 0.5,
  quota_total: 1, rate_limited: false, health: 'healthy', last_checked: new Date(now).toISOString(),
  account_scope: { provider_id: 'codex', account_id: 'opaque', identity_version: '1' },
  quota_view: {
    status: 'LIVE', fetched_at: new Date(now).toISOString(),
    model_groups: [{ windows: [{kind:'5h',remaining:50},{kind:'weekly',remaining:0}] }],
  },
};
const assignment: ManagerAssignment = {
  scope_key:'codex/opaque/1', ownership:'company', assigned_to:'Dev', team:'Team',
  plan_label:'Pro', revision:1, updated_at:new Date(now).toISOString(),
};

describe('managerAccountsModel', () => {
  it('never inherits the allocation across account identities', () => {
    expect(managerRows([account], [assignment])[0].assignment).toEqual(assignment);
    expect(managerRows([{...account,account_scope:{...account.account_scope,identity_version:'2'}}], [assignment])[0].assignment).toBeUndefined();
    expect(managerRows([{...account,account_warning:'host_account_changed'}], [assignment])[0].assignment).toBeUndefined();
  });
  it('preserves zero capacity but hides stale and unknown measurements', () => {
    expect(managerWindows(account, now).map((w) => w.remaining)).toEqual([50,0]);
    expect(managerWindows(account, now + 600_000)).toEqual([]);
    expect(managerWindows({...account,quota_view:{...account.quota_view,status:'UNKNOWN'}},now)).toEqual([]);
  });
});
