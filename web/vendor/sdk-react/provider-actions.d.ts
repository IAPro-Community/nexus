export type ProfileActionKind = "CREATE" | "EDIT" | "ENABLE" | "DISABLE" | "LOGIN" | "LOGOUT" | "REFRESH";
export type ProfileAction =
  | { kind: "CREATE"; provider: string }
  | { kind: Exclude<ProfileActionKind, "CREATE">; provider: string; profile: string; revision: string };
export interface ProviderCatalogItem {
  id: string;
  display_name?: string;
  can_create?: boolean;
  capabilities?: { login?: boolean; logout?: boolean; usage?: boolean; resume?: boolean };
}
export interface ManagedProfile {
  id: string;
  provider: string;
  label: string;
  enabled: boolean;
  state: "UNVERIFIED" | "SIGNED_OUT" | "AUTHENTICATED";
  revision: string;
  allowed_actions?: Exclude<ProfileActionKind, "CREATE">[];
}
/** UI action visibility only; not authorization. */
export function getProfileActionKinds(profile: ManagedProfile, entry?: ProviderCatalogItem, available?: boolean): Exclude<ProfileActionKind, "CREATE">[];
