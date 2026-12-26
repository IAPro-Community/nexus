export interface OwnerDevice {
  id: string;
  label: string;
  scope: string;
  created_at: number;
}
export interface PendingOwnerApproval {
  id: string;
  device_id: string;
  requested_scope: string;
  verification_code: string;
  expires_at: number;
}
export interface OwnerState {
  pairable: boolean;
  devices: OwnerDevice[];
  pending: PendingOwnerApproval[];
}
export interface OwnerOffer {
  id: string;
  launcher_url: string;
  expires_at: number;
}
export type OwnerRequest = (path: string, init: RequestInit) => Promise<unknown>;
export interface RemoteOwnerClient {
  readonly expectedOrigin: string;
  read(signal?: AbortSignal): Promise<OwnerState>;
  offer(scope: string, signal?: AbortSignal): Promise<OwnerOffer>;
  decide(pending: PendingOwnerApproval, comparedCode: string, label: string, approve: boolean, signal?: AbortSignal): Promise<void>;
  cancel(id: string, signal?: AbortSignal): Promise<void>;
  revoke(id: string, signal?: AbortSignal): Promise<void>;
}
export const REMOTE_OWNER_PATH: string;
export function createRemoteOwnerClient(request: OwnerRequest, expectedOrigin: string): RemoteOwnerClient;
