import type { ReactElement, ReactNode } from "react";
import type { RemoteLabels } from "./remote-connect.js";

export function RemoteConnectLauncher(props: {
  productName: string;
  labels?: RemoteLabels;
  pairingOffer?: { pairingId: string; content: ReactNode };
  showDevices?: boolean;
  refreshLabel?: string;
  refreshError?: string;
}): ReactElement;
