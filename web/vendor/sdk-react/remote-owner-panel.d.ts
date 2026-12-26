import type { ReactElement } from "react";
import type { RemoteLabels } from "./remote-connect.js";
import type { RemoteOwnerClient } from "./remote-owner-client.mjs";
export type RemoteOwnerLabels = RemoteLabels & Partial<Record<"unavailable" | "refresh" | "scope" | "codeInput" | "deviceLabel" | "localOnly" | "qrLabel" | "offerExpired" | "pendingDecision", string>>;
export function RemoteOwnerPanel(props: {
  client: RemoteOwnerClient;
  scopes: readonly { value: string; label: string }[];
  labels?: RemoteOwnerLabels;
  pollMs?: number;
}): ReactElement;
