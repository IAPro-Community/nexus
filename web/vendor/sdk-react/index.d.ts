import type { ReactElement } from "react";

export interface HUDWindow {
  group?: string;
  kind: string;
  label?: string;
  remaining_percent?: number | null;
  reset_description?: string;
  status: string;
}
export interface HUDProvider {
  provider: string;
  profile: string;
  display_name?: string;
  health: string;
  availability: string;
  capacity_state: string;
  freshness: string;
  source?: string;
  windows?: HUDWindow[];
}
export interface HUDCostKindTotal {
  kind: string;
  microusd: number;
  count: number;
}
export interface HUDCostSummary {
  evidence: string;
  token_evidence?: string;
  known_microusd?: number | null;
  known_observation_count?: number;
  estimated_microusd?: number | null;
  unknown_observation_count?: number;
  budget_level?: string;
  by_kind?: HUDCostKindTotal[];
  generated_at?: string;
}
export interface HUDState {
  providers?: HUDProvider[];
  cost?: HUDCostSummary | null;
  primary?: { kind: string; id?: string };
}
export interface Labels {
  control: string;
  hud: string;
  unknown: string;
  noAccounts: string;
  remaining: string;
  knownCost: string;
  estimatedCost: string;
  unknownCost: string;
  cost: string;
  noActivity: string;
  budget: string;
}
export interface DisplayProps {
  locale?: string;
  currency?: string;
  labels?: Partial<Labels>;
}
export function ProviderCard(props: DisplayProps & { provider: HUDProvider }): ReactElement;
export function CostPanel(props: DisplayProps & { summary?: HUDCostSummary | null }): ReactElement;
export function AIControl(props: DisplayProps & { state: HUDState }): ReactElement;
export function HUD(props: DisplayProps & { state: HUDState }): ReactElement;

import type { ProviderCatalogItem, ManagedProfile, ProfileAction } from "./provider-actions.js";
export * from "./provider-actions.js";
export interface ProviderManagerLabels {
  manager: string;
  unavailable: string;
  empty: string;
  create: string;
  edit: string;
  enable: string;
  disable: string;
  login: string;
  logout: string;
  refresh: string;
  unverified: string;
  signedOut: string;
  authenticated: string;
  disabled: string;
}
export function ProviderManager(props: {
  catalog?: ProviderCatalogItem[];
  profiles?: ManagedProfile[];
  labels?: Partial<ProviderManagerLabels>;
  pending?: boolean;
  available?: boolean;
  onAction?: (action: ProfileAction) => void;
}): ReactElement;

export * from "./remote-connect.js";

export * from "./remote-controller.mjs";
export * from "./remote-connect-context.js";

export * from "./remote-qr.js";

export * from "./remote-launcher.js";

export * from "./remote-mobile.js";

export * from "./remote-owner-client.mjs";
export * from "./remote-owner-panel.js";
