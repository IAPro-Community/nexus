import type { ManagerAssignment, ProviderAccount } from '../../types';

export function managerScope(account: ProviderAccount): string | undefined {
  const scope = account.account_scope;
  if (!scope?.provider_id || !scope.account_id || !scope.identity_version) return undefined;
  if (scope.provider_id !== account.provider || account.account_warning) return undefined;
  return [scope.provider_id, scope.account_id, scope.identity_version].join('/');
}

export function managerRows(accounts: ProviderAccount[], assignments: ManagerAssignment[]) {
  const byScope = new Map(assignments.map((item) => [item.scope_key, item]));
  return accounts.map((account) => {
    const scope = managerScope(account);
    return { account, scope, assignment: scope ? byScope.get(scope) : undefined };
  });
}

export function managerWindows(account: ProviderAccount, now: number) {
  const qv = account.quota_view;
  const observed = qv?.fetched_at ? Date.parse(qv.fetched_at) : NaN;
  if (
    !account.authenticated ||
    account.account_warning ||
    !Number.isFinite(observed) ||
    observed > now ||
    now - observed >= 600_000 ||
    !['LIVE', 'CACHED', 'OK'].includes(qv?.status?.toUpperCase() ?? '')
  ) {
    return [];
  }
  return (qv?.model_groups ?? []).flatMap((group) =>
    (group.windows ?? []).flatMap((window) => {
      const reset = window.reset_time ? Date.parse(window.reset_time) : undefined;
      if (
        !window.kind ||
        window.kind === 'unknown' ||
        typeof window.remaining !== 'number' ||
        !Number.isFinite(window.remaining) ||
        window.remaining > 100 ||
        (reset !== undefined && (!Number.isFinite(reset) || reset <= now))
      ) {
        return [];
      }
      return [{
        key: [group.key, group.name, window.kind, window.label].join('/'),
        label: [group.name, window.label || window.kind].filter(Boolean).join(' · '),
        remaining: Math.max(0, window.remaining),
        reset,
      }];
    }),
  );
}
