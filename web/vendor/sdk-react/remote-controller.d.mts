import type { RemoteAction, RemoteConnectionState, RemotePairing, RemoteDevice, RemoteMachine } from "./remote-connect.js";

export interface RemoteViewModel {
  state: RemoteConnectionState;
  pairing?: RemotePairing;
  devices?: RemoteDevice[];
  available: boolean;
  machines?: RemoteMachine[];
  machines_available?: boolean;
  selected_machine_id?: string;
}
export interface RemoteViewSnapshot {
  readonly state?: RemoteConnectionState;
  readonly pairing?: RemotePairing;
  readonly devices: readonly RemoteDevice[];
  readonly available: boolean;
  readonly machines: readonly RemoteMachine[];
  readonly machines_available: boolean;
  readonly selected_machine_id?: string;
  readonly pending: boolean;
  readonly failed: boolean;
}
export interface RemoteAdapter {
  read(signal: AbortSignal): Promise<RemoteViewModel>;
  execute(action: RemoteAction, signal: AbortSignal): Promise<void>;
}
export interface RemoteConnectController {
  getSnapshot(): RemoteViewSnapshot;
  getServerSnapshot(): RemoteViewSnapshot;
  subscribe(notify: () => void): () => void;
  refresh(): Promise<boolean>;
  dispatch(action: RemoteAction): Promise<boolean>;
  dispose(): void;
}
export function createRemoteConnectController(adapter: RemoteAdapter): RemoteConnectController;
