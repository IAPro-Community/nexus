// SPDX-License-Identifier: MIT
// Validate the exact package consumers will install; never publish from CI.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const source = fileURLToPath(new URL(".", import.meta.url));
const target = resolve(process.argv[2] || join(source, "dist-package"));
mkdirSync(target, { recursive: true });
if (readdirSync(target).length !== 0) throw Error("package output must be empty");
const run = (cmd, args, cwd, capture = false) =>
  execFileSync(cmd, args, { cwd, encoding: "utf8", stdio: capture ? ["ignore", "pipe", "inherit"] : "inherit" });
const commit = run("git", ["rev-parse", "HEAD"], source, true).trim();
if (!/^[a-f0-9]{40}$/.test(commit)) throw Error("invalid source commit");
const [pack] = JSON.parse(run("npm", ["pack", "--json", "--ignore-scripts", "--pack-destination", target], source, true));
const tarball = join(target, pack.filename);
const digest = createHash("sha256").update(readFileSync(tarball)).digest("hex");
const targets = [
  { react: "18.2.0", types: "18.3.12" },
  { react: "19.2.0", types: "19.2.2" }
];
for (const { react, types } of targets) {
  const consumer = mkdtempSync(join(tmpdir(), "iapro-react-consumer-"));
  try {
    writeFileSync(join(consumer, "package.json"), JSON.stringify({ private: true, type: "module" }));
    // Test each advertised React peer major with one React instance, installed from the artifact.
    run("npm", ["install", "--ignore-scripts", "--no-audit", "--no-fund", "--save-exact", tarball,
      "react@" + react, "react-dom@" + react, "@types/react@" + types, "typescript@5.9.3"], consumer);
    writeFileSync(join(consumer, "smoke.mjs"), `
import assert from "node:assert/strict";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import * as sdk from "@iapro/sdk-react";
for (const name of ["ProviderCard", "ProviderManager", "CostPanel", "AIControl", "HUD",
  "RemoteConnectProvider", "RemotePairingPanel", "RemoteDeviceList", "RemoteMobileLauncher"]) {
  assert.equal(typeof sdk[name], "function", name);
}
assert.match(renderToStaticMarkup(createElement(sdk.HUD, {
  state: { providers: [], primary: { kind: "EMPTY" } }, labels: { noActivity: "Sem atividade" },
  locale: "pt-BR"
})), /Sem atividade/);
assert.match(renderToStaticMarkup(createElement(sdk.ProviderManager, {
  catalog: [], profiles: [], labels: { empty: "Sem contas" }
})), /Sem contas/);
const unexpected = () => assert.fail("SSR must not touch the mobile controller");
assert.match(renderToStaticMarkup(createElement(sdk.RemoteMobileLauncher, {
  productName: "IAPro Smoke", controller: {
    getSnapshot: unexpected, subscribe: unexpected, select: unexpected, pair: unexpected,
    resume: unexpected, refresh: unexpected, checkConnection: unexpected, cancel: unexpected, dispose: unexpected
  }
})), /Choose an authorized machine to connect/);
`);
    writeFileSync(join(consumer, "smoke.ts"), `
import { createElement } from "react";
import { HUD, ProviderManager, RemotePairingPanel, type HUDState, type ProfileAction } from "@iapro/sdk-react";
const state: HUDState = { providers: [], primary: { kind: "EMPTY" } };
createElement(HUD, { state, locale: "pt-BR" });
createElement(ProviderManager, { onAction: (action: ProfileAction) => { void action.kind; } });
createElement(RemotePairingPanel, { pairing: { id: "fixture", phase: "APPROVAL" } });
`);
    run(process.execPath, ["smoke.mjs"], consumer);
    run(process.execPath, ["node_modules/typescript/bin/tsc", "--noEmit", "--strict", "--module", "NodeNext",
      "--moduleResolution", "NodeNext", "--lib", "ES2022,DOM", "smoke.ts"], consumer);
  } finally {
    rmSync(consumer, { recursive: true, force: true });
  }
}
writeFileSync(join(target, "provenance.json"), JSON.stringify({
  package: pack.name, version: pack.version, commit, filename: pack.filename, sha256: digest,
  validation: "isolated React 18 and 19 consumers; ESM, SSR, TypeScript NodeNext",
  react_versions: targets.map(({ react }) => react)
}, null, 2) + "\n");
writeFileSync(join(target, "SHA256SUMS"), digest + "  " + pack.filename + "\n");
