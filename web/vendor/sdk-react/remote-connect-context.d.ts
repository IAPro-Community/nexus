import type { ReactElement, ReactNode } from "react";
import type { RemoteAction } from "./remote-connect.js";
import type { RemoteConnectController, RemoteViewSnapshot } from "./remote-controller.mjs";

export function RemoteConnectProvider(props: { controller: RemoteConnectController; children?: ReactNode }): ReactElement;
export function useRemoteConnect(): {
  snapshot: RemoteViewSnapshot;
  refresh(): Promise<boolean>;
  dispatch(action: RemoteAction): Promise<boolean>;
};
