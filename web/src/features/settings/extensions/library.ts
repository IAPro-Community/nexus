import { request } from '../../../api';
import { asArray, asStringArray } from '../../../lib/safeArray';

export type Target = { id: string; provider: string; name: string };
export type Variant = { digest: string; version?: string; sources: string[] };
export type Item = {
  id: string;
  name: string;
  kind: 'skill' | 'plugin';
  provider?: string;
  variants: Variant[];
};
export type Choice = { digest: string; except?: string[] };
export type Policy = {
  automatic: boolean;
  providers: string[];
  excluded: string[];
  items: Record<string, Choice>;
};
export type Action = { target: string; item: string; status: string };
export type Entry = {
  at: string;
  revision: number;
  operation: string;
  changes: number;
  pending: number;
};
export type View = {
  revision: number;
  policy: Policy;
  targets: Target[];
  items: Item[];
  actions: Action[];
  history: Entry[];
  warnings: string[];
  canRollback: boolean;
  token?: string;
};
export type Operation = (
  { operation: 'save'; policy: Policy } | { operation: 'rollback' | 'sync' }
) & { revision: number };

export async function libraryRequest(operation?: Operation, token?: string): Promise<View> {
  const v = await request<View>(
    '/api/v1/extensions',
    operation ? { method: 'POST', body: JSON.stringify({ ...operation, token }) } : {},
  );
  return {
    ...v,
    policy: {
      ...v.policy,
      providers: asStringArray(v.policy.providers),
      excluded: asStringArray(v.policy.excluded),
      items: v.policy.items ?? {},
    },
    targets: asArray<Target>(v.targets),
    items: asArray<Item>(v.items).map((i) => ({
      ...i,
      variants: asArray<Variant>(i.variants).map((o) => ({
        ...o,
        sources: asStringArray(o.sources),
      })),
    })),
    actions: asArray<Action>(v.actions),
    history: asArray<Entry>(v.history),
    warnings: asStringArray(v.warnings),
  };
}
export const providers = ['claude', 'codex', 'agy', 'gemini', 'cursor', 'opencode'];
export function toggle(values: string[], id: string) {
  return values.includes(id) ? values.filter((v) => v !== id) : [...values, id];
}
export function participating(p: Policy, t: Target) {
  return p.providers.includes(t.provider) && !p.excluded.includes(t.id);
}
export function ready(a: Action) {
  return ['ready', 'removed', 'applied'].includes(a.status);
}
