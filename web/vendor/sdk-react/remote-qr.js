// SPDX-License-Identifier: MIT
import { createElement as h } from "react";
import qrcode from "qrcode-generator";

// Presentation boundary only: the host creates and authorizes the one-time
// offer. This renderer never constructs, redeems, logs or navigates to it.
// Caller supplies a ticking clock and discards the offer on expiry/revocation.
export function RemotePairingQRCode({ offerURL, expectedOrigin, expiresAt, now, label = "Scan to pair a device", unavailableLabel = "Pairing code unavailable" }) {
  try {
    if (typeof offerURL !== "string" || offerURL.length > 1400 || !/^[\x21-\x7e]+$/.test(offerURL) ||
        !Number.isSafeInteger(now) || !Number.isSafeInteger(expiresAt) || now <= 0 ||
        expiresAt <= now || expiresAt - now > 300) throw new Error("invalid offer");
    const origin = new URL(expectedOrigin);
    const url = new URL(offerURL);
    if (origin.protocol !== "https:" || origin.origin !== expectedOrigin ||
        url.origin !== expectedOrigin || url.username || url.password || url.pathname !== "/" ||
        url.search || !/^#rc1=[A-Za-z0-9_-]+$/.test(url.hash) || offerURL !== expectedOrigin + "/" + url.hash) throw new Error("invalid offer");
    // Auto-select QR version, medium error correction and 4-module quiet zone.
    const qr = qrcode(0, "M");
    qr.addData(offerURL, "Byte");
    qr.make();
    const count = qr.getModuleCount();
    const size = count + 8;
    const path = [];
    for (let row = 0; row < count; row++) {
      for (let col = 0; col < count; col++) {
        if (qr.isDark(row, col)) path.push("M" + (col + 4) + " " + (row + 4) + "h1v1h-1z");
      }
    }
    // No raw offer in DOM attributes, links, alt text, external URLs or markup.
    return h("svg", { className: "iapro-remote-qr", viewBox: "0 0 " + size + " " + size,
      width: 360, height: 360, role: "img", "aria-label": label, shapeRendering: "crispEdges" },
      h("rect", { width: size, height: size, fill: "#fff" }),
      h("path", { d: path.join(""), fill: "#000" }));
  } catch {
    return h("p", { role: "status" }, unavailableLabel);
  }
}
