import type { ReactElement } from "react";

/** Only a host-authorized, short-lived offer; never a session/reader credential. */
export function RemotePairingQRCode(props: {
  offerURL: string;
  expectedOrigin: string;
  expiresAt: number;
  now: number;
  label?: string;
  unavailableLabel?: string;
}): ReactElement;
