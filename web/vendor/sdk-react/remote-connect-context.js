// SPDX-License-Identifier: MIT
import { createContext, createElement as h, useContext, useSyncExternalStore } from "react";

const Context = createContext(null);

// The application owns controller creation, explicit refresh and disposal.
// Rendering, hydration and subscription never start the transport.
export function RemoteConnectProvider({ controller, children }) {
  return h(Context.Provider, { value: controller }, children);
}

export function useRemoteConnect() {
  const controller = useContext(Context);
  if (!controller) throw new Error("RemoteConnectProvider required");
  const snapshot = useSyncExternalStore(controller.subscribe, controller.getSnapshot, controller.getServerSnapshot);
  return { snapshot, refresh: controller.refresh, dispatch: controller.dispatch };
}
