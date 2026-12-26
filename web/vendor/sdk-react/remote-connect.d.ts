import type { ReactElement, ReactNode } from "react";

export type RemoteStatus = "DISABLED" | "STARTING" | "OFFLINE" | "CONNECTING" |
  "VERIFYING" | "AWAITING_APPROVAL" | "CONNECTED" | "RECONNECTING" |
  "REVOKED" | "UNSUPPORTED" | "ERROR";
export type RemoteConnectionActionKind = "ENABLE" | "DISABLE" | "PAIR" | "CANCEL_PAIRING" | "RETRY" | "DISCONNECT";
export type RemotePairingActionKind = "APPROVE_PAIRING" | "REJECT_PAIRING" | "CANCEL_PAIRING";
export type RemoteAction = { kind: RemoteConnectionActionKind } |
  { kind: RemotePairingActionKind; pairing_id: string } |
  { kind: "REVOKE_DEVICE"; device_id: string } |
  { kind: "SELECT_MACHINE"; machine_id: string };
export interface RemoteConnectionState {
  status: RemoteStatus;
  allowed_actions?: RemoteConnectionActionKind[];
}
export interface RemotePairing {
  id: string;
  phase: "OFFER" | "APPROVAL";
  verification_code?: string;
  requested_scope?: string;
  device_label?: string;
  expires_label?: string;
  allowed_actions?: RemotePairingActionKind[];
}
export interface RemoteDevice {
  id: string;
  label: string;
  state: "ACTIVE" | "REVOKED";
  scope_label?: string;
  allowed_actions?: "REVOKE_DEVICE"[];
}
export type RemoteLabels = Partial<Record<"title" | "disabled" | "starting" | "offline" |
  "connecting" | "verifying" | "approval" | "connected" | "reconnecting" |
  "revoked" | "unsupported" | "error" | "unknown" | "enable" | "disable" |
  "pair" | "cancelPair" | "retry" | "disconnect" | "devices" | "empty" |
  "revoke" | "active" | "removed" | "pairing" | "compare" | "approve" |
  "reject" | "role" | "waiting" | "expires" | "unknownDevice" | "machines" | "noMachines" | "machineUnavailable" |
  "onlinePresence" | "offlinePresence" | "unknownPresence" | "selectMachine" | "selectedMachine" |
  "reconnectMessage" | "retryMessage", string>>;
export interface RemoteDisplayProps {
  labels?: RemoteLabels;
  pending?: boolean;
  onAction?: (action: RemoteAction) => void;
}
export function RemoteConnectionStatus(props: RemoteDisplayProps & { state?: RemoteConnectionState }): ReactElement;
export function RemotePairingPanel(props: RemoteDisplayProps & { pairing?: RemotePairing; pairingContent?: ReactNode }): ReactElement;
export function RemoteDeviceList(props: RemoteDisplayProps & { devices?: readonly RemoteDevice[]; available?: boolean }): ReactElement;

export interface RemoteMachine {
  id: string;
  label: string;
  presence: "ONLINE" | "OFFLINE" | "UNKNOWN";
  allowed_actions?: "SELECT_MACHINE"[];
}
export function RemoteMachinePicker(props: RemoteDisplayProps & { machines?: readonly RemoteMachine[]; selectedMachineId?: string; available?: boolean }): ReactElement;
export function RemoteReconnectBanner(props: RemoteDisplayProps & { state?: RemoteConnectionState }): ReactElement | null;
