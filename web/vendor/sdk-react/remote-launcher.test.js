import { test } from "node:test";
import assert from "node:assert/strict";
import { createElement as h } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createRemoteConnectController, RemoteConnectProvider, RemoteConnectLauncher } from "./index.js";

test("launcher SSR is neutral and never starts connection or exposes stale offers", () => {
  let calls = 0;
  const controller = createRemoteConnectController({
    read: async () => { calls++; return { state: { status: "CONNECTED" }, available: true }; },
    execute: async () => { calls++; },
  });
  const html = renderToStaticMarkup(h(RemoteConnectProvider, { controller },
    h(RemoteConnectLauncher, { productName: "Fixture Connect", showDevices: true,
      pairingOffer: { pairingId: "old", content: h("span", null, "synthetic-stale-offer") } })));
  assert.match(html, /Fixture Connect/);
  assert.match(html, /Connection status unknown/);
  assert.match(html, /Refresh connection status/);
  assert.match(html, /Machine list unavailable/);
  assert.doesNotMatch(html, /synthetic-stale-offer|>Connected<|Approve device|Revoke access/);
  assert.equal(calls, 0);
});
