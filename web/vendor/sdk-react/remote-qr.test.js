import test from "node:test";
import assert from "node:assert/strict";
import { createElement as h } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { RemotePairingQRCode } from "./index.js";

const props = { offerURL: "https://connect.example.org/#rc1=c3ludGhldGljLWZpeHR1cmU",
  expectedOrigin: "https://connect.example.org", now: 1800000000, expiresAt: 1800000300 };
const render = patch => renderToStaticMarkup(h(RemotePairingQRCode, { ...props, ...patch }));

test("local QR uses accessible SVG, quiet zone and no raw offer or external URL", () => {
  const html = render({});
  assert.match(html, /<svg/);
  assert.match(html, /role="img"/);
  assert.match(html, /aria-label="Scan to pair a device"/);
  assert.match(html, /<rect/);
  assert.match(html, /<path d="M4 4h1v1h-1z/);
  assert.doesNotMatch(html, /c3ludGhldGljLWZpeHR1cmU|https:|<image|<a /);
});

test("rejects expired, excessive lifetime, query secrets and wrong origins", () => {
  for (const patch of [
    { now: props.expiresAt }, { expiresAt: props.now + 301 },
    { offerURL: "https://evil.example/#rc1=Zml4dHVyZQ" },
    { offerURL: "https://connect.example.org/?token=fixture#rc1=Zml4dHVyZQ" },
    { offerURL: "https://connect.example.org/other#rc1=Zml4dHVyZQ" },
    { offerURL: "https://connect.example.org/" },
    { offerURL: "https://connect.example.org/#" },
    { offerURL: "https://user@connect.example.org/#rc1=Zml4dHVyZQ" },
    { expectedOrigin: "http://connect.example.org" },
  ]) {
    const html = render(patch);
    assert.match(html, /Pairing code unavailable/);
    assert.doesNotMatch(html, /<svg|fixture/);
  }
});

test("accepts compact v1 offer length and rejects unsupported fragment versions", () => {
  const valid = render({offerURL: props.expectedOrigin + "/#rc1=" + "A".repeat(700)});
  assert.match(valid, /<svg/);
  assert.doesNotMatch(valid, /A{700}/);
  assert.match(render({offerURL: props.expectedOrigin + "/#rc1=" + "A".repeat(1400)}), /Pairing code unavailable/);
  assert.match(render({offerURL: props.expectedOrigin + "/#rc2=Zml4dHVyZQ"}), /Pairing code unavailable/);
});
