import test from "node:test";
import assert from "node:assert/strict";
import { createElement as h } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createRemoteConnectController, RemoteConnectProvider, useRemoteConnect } from "./index.js";

test("provider SSR has no connection or credential side effects", () => {
  let calls = 0;
  const controller = createRemoteConnectController({
    read: async () => { calls++; return { state: { status: "CONNECTED" }, available: true }; },
    execute: async () => { calls++; },
  });
  function View() {
    const { snapshot } = useRemoteConnect();
    return h("p", null, snapshot.state?.status ?? "Unknown");
  }
  assert.match(renderToStaticMarkup(h(RemoteConnectProvider, { controller }, h(View))), /Unknown/);
  assert.equal(calls, 0);
  assert.throws(() => renderToStaticMarkup(h(View)), /RemoteConnectProvider required/);
});
