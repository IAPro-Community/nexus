export interface ResetWindow {
  kind: string;
  used: number;
  renews?: number;
}
export interface ResetGrant {
  key: string;
  program: string;
  count: number;
  expires?: number;
  usable: boolean;
  windows: ResetWindow[] | null;
}
export interface ResetAccount {
  account: string;
  status:
    | 'ready'
    | 'unread'
    | 'surface'
    | 'unknown'
    | 'login'
    | 'identity'
    | 'partial'
    | 'disabled'
    | 'unsupported'
    | 'stale';
  count: number;
  observed: number;
  windows: ResetWindow[] | null;
  grants: ResetGrant[] | null;
  readOnly: boolean;
  alias?: string;
  next?: ResetGrant;
  due?: number;
  blocked: boolean;
  browser?: boolean;
  browserState?: string;
}
export interface ResetPolicy {
  revision: number;
  automatic: boolean;
  web?: boolean;
  claude: boolean;
  excluded: string[] | null;
}
export interface ResetView {
  policy: ResetPolicy;
  monitoring: boolean;
  rows: ResetAccount[] | null;
  events:
    | { id: number; account: string; kind: string; at: number; amount: number; recovered: number }[]
    | null;
  month: { received: number; used: number; expired: number; restored: number; recovered: number };
  token?: string;
  preview?: string[];
  results?: Record<string, string>;
}
export type ResetRequest =
  | { operation: 'policy'; policy: ResetPolicy }
  | { operation: 'preview' | 'refresh'; accounts: string[]; all?: boolean }
  | { operation: 'apply'; token: string }
  | { operation: 'cancel' | 'browser'; accounts: string[] };
