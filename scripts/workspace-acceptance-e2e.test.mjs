import { spawnSync } from "node:child_process";
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { tmpdir } from "node:os";
import { resolve } from "node:path";
import test from "node:test";
import {
  PLATFORM_IDS,
  PRODUCER,
  assembleProof,
  buildPlan,
  acceptableRecord,
  validatePlatformRecord,
  readJson,
  runPlan,
  failedTestNames,
} from "./workspace-acceptance-e2e.mjs";

const root = resolve(import.meta.dirname, "..");
const contract = readJson(
  resolve(root, "docs/reference/agent-workspace-v1.json"),
);
const map = readJson(
  resolve(root, "docs/reference/agent-workspace-v1-evidence-map.json"),
);

function events(Action = "pass", Package = "github.com/IAPro-Community/nexus/internal/control/web") {
  return [
    "TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity",
    "TestWorkspaceSharingTwoAuthenticatedClientsObserveRevocation",
    "TestTwoSupervisedACPProcessesAndTwoAuthenticatedHTTPClients",
    "TestTwoAgentsTwoClientsAttentionScenario",
  ].map((Test) => JSON.stringify({ Action, Package, Test })).join("\n");
}

const SHA = "a".repeat(40);
const JOB_URL = "https://github.com/IAPro-Community/nexus/actions/runs/123";

function planFor(platform = "linux-amd64") {
  return buildPlan({ contract, map, root, platform });
}

test("plan covers every contract capability and classifies test references", () => {
  const plan = planFor();
  assert.equal(plan.producer, PRODUCER);
  assert.equal(plan.features.length, contract.features.length);
  const ids = plan.features.map((feature) => feature.id);
  assert.equal(new Set(ids).size, contract.features.length);
  const kinds = new Set(plan.steps.map((step) => step.kind));
  assert.ok(kinds.has("go"));
  assert.ok(kinds.has("vitest"));
  const goStep = plan.steps.find((step) => step.id.startsWith("go:"));
  assert.match(goStep.args[0], /^test$/);
  assert.match(goStep.args.at(-1), /^\.\//);
});

test("plan groups Go references by package and keeps feature attribution", () => {
  const plan = planFor();
  const packages = plan.steps
    .filter((step) => step.kind === "go")
    .map((step) => step.id);
  assert.equal(new Set(packages).size, packages.length);
  const feature = plan.features.find((item) => item.id === "terminal-studio");
  assert.ok(feature.stepIds.some((id) => id.startsWith("go:internal/control/host")));
});

test("run marks capability passed only when every planned step passes", () => {
  const plan = planFor();
  const failing = new Set(["./internal/control/host"]);
  const record = runPlan(plan, {
    runner: ({ args }) => ({
      status: failing.has(args.at(-1)) ? 1 : 0,
      stdout: events(),
      stderr: "",
    }),
  });
  assert.equal(record.platform, "linux-amd64");
  const host = record.features.find((item) => item.id === "terminal-studio");
  assert.equal(host.status, "failed");
  for (const step of host.steps) {
    if (step.id === "go:internal/control/host") {
      assert.equal(step.status, "failed");
      assert.equal(step.exitCode, 1);
    } else {
      assert.equal(step.status, "passed");
    }
  }
  const affected = new Set(
    plan.features
      .filter((feature) => feature.stepIds.includes("go:internal/control/host"))
      .map((feature) => feature.id),
  );
  assert.ok(affected.has("terminal-studio"));
  assert.ok(affected.has("remote-companion"));
  for (const feature of record.features) {
    if (feature.id === "cross-platform-exact-sha") {
      assert.equal(feature.status, "blocked");
      continue;
    }
    assert.equal(
      feature.status,
      affected.has(feature.id) ? "failed" : "passed",
      `${feature.id} status`,
    );
  }
});

test("run reports blocked when capability has no executable reference", () => {
  const plan = planFor();
  const withoutSteps = plan.features.find(
    (feature) => feature.id === "cross-platform-exact-sha",
  );
  assert.ok(withoutSteps);
  assert.equal(withoutSteps.stepIds.length, 0);
  const record = runPlan(plan, { runner: () => ({ status: 0, stdout: events(), stderr: "" }) });
  const blocked = record.features.find(
    (feature) => feature.id === "cross-platform-exact-sha",
  );
  assert.equal(blocked.status, "blocked");
  assert.equal(record.status, "blocked");
});

test("run keeps failed and blocked evidence distinct", () => {
  const plan = planFor();
  const failing = new Set(["./internal/control/host"]);
  const record = runPlan(plan, {
    runner: ({ args }) => ({
      status: failing.has(args.at(-1)) ? 1 : 0,
      stdout: events(),
      stderr: "",
    }),
  });
  assert.equal(record.status, "failed");
  const blocked = record.features.find(
    (feature) => feature.id === "cross-platform-exact-sha",
  );
  assert.equal(blocked.status, "blocked");
});

test("two clients require successful scenario events from the right package", () => {
  const web = "github.com/IAPro-Community/nexus/internal/control/web";
  const run = (action, pkg) => runPlan(planFor(), {
    runner: () => ({ status: 0, stdout: events(action, pkg), stderr: "" }),
  });
  for (const record of [run("skip", web), run("pass", "unrelated")]) {
    const sharing = record.features.find((f) => f.id === "workspace-sharing");
    assert.equal(sharing.clients, 1);
    assert.equal(sharing.status, "blocked");
    assert.equal(acceptableRecord(record, true), false);
  }
  const record = run("pass", web);
  assert.equal(record.features.filter((f) => f.clients === 2).length, 7);
  assert.equal(acceptableRecord(record, true), true);
  assert.equal(acceptableRecord(record, false), false);
  for (const f of record.features.filter((item) => item.clients === 2)) {
    assert.ok(f.tests.some((name) => name.startsWith("go:internal/control/web/Test")));
  }
  record.features.find((f) => f.id === "cross-platform-exact-sha").status = "failed";
  assert.equal(acceptableRecord(record, true), false);
});

test("a successful package cannot certify a skipped or absent scenario", () => {
  const record = runPlan(planFor(), {
    runner: () => ({status: 0, stdout: events().split("\n").slice(1).join("\n")}),
  });
  assert.equal(record.features.find((f) => f.id === "device-handoff").status, "blocked");
  assert.equal(record.features.find((f) => f.id === "workspace-sharing").status, "passed");
  assert.equal(acceptableRecord(record, true), false);
});

test("assemble requires three native platforms with matching SHA", () => {
  const records = PLATFORM_IDS.map((platform) => ({
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: "passed",
    features: [
      { id: "terminal-studio", category: "experience", status: "passed", tests: ["internal/control/host/host_test.go"], clients: 2 },
    ],
  }));
  const proof = assembleProof({ records, sourceSha: SHA, ciRunId: "123" });
  assert.equal(proof.producer, PRODUCER);
  assert.equal(proof.features.length, 1);
  assert.equal(proof.features[0].status, "passed");
  assert.equal(proof.features[0].clients, 2);
  assert.equal(proof.platforms["macos-arm64"].status, "passed");
  assert.throws(
    () => assembleProof({ records: records.slice(0, 2), sourceSha: SHA, ciRunId: "123" }),
    /record per certified platform/,
  );
  assert.throws(
    () => assembleProof({ records: records.slice(1), sourceSha: SHA, ciRunId: "123" }),
    /record per certified platform/,
  );
  const mismatched = records.map((record) => ({ ...record, sourceSha: "b".repeat(40) }));
  assert.throws(
    () => assembleProof({ records: mismatched, sourceSha: SHA, ciRunId: "123" }),
    /sourceSha mismatch/,
  );
  const badUrl = records.map((record) => ({
    ...record,
    jobUrl: "https://example.com/not-github",
  }));
  assert.throws(
    () => assembleProof({ records: badUrl, sourceSha: SHA, ciRunId: "123" }),
    /jobUrl/,
  );
});

test("native certification closes only the capability it names", () => {
  const records = PLATFORM_IDS.map((platform) => ({
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: "failed",
    features: [
      {
        id: "cross-platform-exact-sha",
        category: "foundation",
        status: "blocked",
        tests: [],
        clients: 1,
      },
    ],
  }));
  const withoutCertification = assembleProof({
    records,
    sourceSha: SHA,
    ciRunId: "123",
  });
  assert.equal(withoutCertification.features[0].status, "blocked");
  assert.deepEqual(withoutCertification.features[0].tests, []);
  for (const platform of PLATFORM_IDS)
    assert.equal(withoutCertification.platforms[platform].status, "blocked");

  const withCertification = assembleProof({
    records,
    sourceSha: SHA,
    ciRunId: "123",
    nativeCertifications: [
      {
        id: "cross-platform-exact-sha",
        sourceSha: SHA,
        jobUrl: JOB_URL,
        tests: ["native-certification-" + SHA],
        clients: 1,
      },
    ],
  });
  assert.equal(withCertification.features[0].status, "passed");
  assert.deepEqual(withCertification.features[0].tests, [
    "native-certification-" + SHA,
  ]);
  for (const platform of PLATFORM_IDS)
    assert.equal(withCertification.platforms[platform].status, "passed");

  const forged = assembleProof({
    records,
    sourceSha: SHA,
    ciRunId: "123",
    nativeCertifications: [
      {
        id: "cross-platform-exact-sha",
        sourceSha: SHA,
        jobUrl: "https://example.com/not-a-run",
        tests: ["native-certification-" + SHA],
        clients: 1,
      },
    ],
  });
  assert.equal(forged.features[0].status, "blocked");
  assert.equal(forged.platforms["linux-amd64"].status, "blocked");
});

test("native certification cannot approve another capability or another SHA", () => {
  const records = PLATFORM_IDS.map((platform) => ({
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: "failed",
    features: [
      {
        id: "cross-platform-exact-sha",
        category: "foundation",
        status: "blocked",
        tests: [],
        clients: 1,
      },
    ],
  }));
  const wrongCapability = assembleProof({
    records,
    sourceSha: SHA,
    ciRunId: "123",
    nativeCertifications: [
      {
        id: "other-capability",
        sourceSha: SHA,
        jobUrl: JOB_URL,
        tests: ["native-certification-" + SHA],
        clients: 1,
      },
    ],
  });
  assert.equal(wrongCapability.features[0].status, "blocked");
  const wrongSha = assembleProof({
    records,
    sourceSha: SHA,
    ciRunId: "123",
    nativeCertifications: [
      {
        id: "cross-platform-exact-sha",
        sourceSha: "b".repeat(40),
        jobUrl: JOB_URL,
        tests: ["native-certification-" + SHA],
        clients: 1,
      },
    ],
  });
  assert.equal(wrongSha.features[0].status, "blocked");
});

test("assemble fails capability when one native platform lacks evidence", () => {
  const records = PLATFORM_IDS.map((platform, index) => ({
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: index === 2 ? "failed" : "passed",
    features: [
      {
        id: "terminal-studio",
        category: "experience",
        status: index === 2 ? "failed" : "passed",
        tests: index === 2 ? [] : ["internal/control/host/host_test.go"],
        clients: 1,
      },
    ],
  }));
  const proof = assembleProof({ records, sourceSha: SHA, ciRunId: "123" });
  assert.equal(proof.features[0].status, "failed");
  assert.equal(proof.platforms["macos-arm64"].status, "failed");
  assert.equal(proof.platforms["linux-amd64"].status, "passed");
  assert.equal(proof.platforms["windows-amd64"].status, "passed");
});

test("native record with mismatched sha cannot pass release assembly", () => {
  const records = PLATFORM_IDS.map((platform) => ({
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: "passed",
    features: [
      { id: "terminal-studio", category: "experience", status: "passed", tests: ["t"], clients: 2 },
    ],
  }));
  records[1].sourceSha = "c".repeat(40);
  assert.throws(
    () => assembleProof({ records, sourceSha: SHA, ciRunId: "123" }),
    /windows-amd64 sourceSha mismatch/,
  );
});

test("release-shaped evidence uses native run id for certifications only", () => {
  const records = PLATFORM_IDS.map((platform) => ({
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: "passed",
    features: [
      { id: "terminal-studio", category: "experience", status: "passed", tests: ["t"], clients: 2 },
      { id: "cross-platform-exact-sha", category: "foundation", status: "blocked", tests: [], clients: 1 },
    ],
  }));
  const nativeRunUrl = "https://github.com/IAPro-Community/nexus/actions/runs/456";
  const proof = assembleProof({
    records,
    sourceSha: SHA,
    ciRunId: "123",
    nativeCertifications: [
      { id: "cross-platform-exact-sha", sourceSha: SHA, jobUrl: nativeRunUrl, tests: ["native-certification-" + SHA], clients: 1 },
    ],
  });
  assert.equal(proof.ciRunId, "123");
  assert.equal(proof.features.find((f) => f.id === "terminal-studio").jobUrl, JOB_URL);
  assert.equal(proof.features.find((f) => f.id === "cross-platform-exact-sha").status, "passed");
  assert.equal(proof.platforms["windows-amd64"].sourceSha, SHA);
});

test("assemble accepts an explicit native waiver for skipped platforms", () => {
  const linux = {
    schemaVersion: 1,
    producer: PRODUCER,
    platform: "linux-amd64",
    sourceSha: SHA,
    jobUrl: JOB_URL,
    status: "passed",
    features: [
      { id: "terminal-studio", category: "experience", status: "passed", tests: ["internal/control/host/host_test.go"], clients: 2 },
    ],
  };
  const proof = assembleProof({
    records: [linux],
    sourceSha: SHA,
    ciRunId: "123",
    waivedPlatforms: ["windows-amd64", "macos-arm64"],
    waiverPolicy: "waived-2026-12-08",
  });
  assert.equal(proof.nativeWaiver, "waived-2026-12-08");
  assert.equal(proof.platforms["linux-amd64"].status, "passed");
  assert.equal(proof.platforms["windows-amd64"].status, "waived");
  assert.equal(proof.platforms["windows-amd64"].waiver, "waived-2026-12-08");
  assert.equal(proof.features[0].status, "passed");

  assert.throws(
    () => assembleProof({ records: [linux], sourceSha: SHA, ciRunId: "123", waivedPlatforms: ["windows-amd64"] }),
    /unsupported native waiver policy/,
  );
  assert.throws(
    () => assembleProof({
      records: [linux],
      sourceSha: SHA,
      ciRunId: "123",
      waivedPlatforms: ["windows-amd64", "macos-arm64", "linux-amd64"],
      waiverPolicy: "waived-2026-12-08",
    }),
    /at least one platform must remain certified|Linux platform can never be waived/,
  );
  assert.throws(
    () => assembleProof({
      records: [linux, { ...linux, platform: "windows-amd64" }],
      sourceSha: SHA,
      ciRunId: "123",
      waivedPlatforms: ["windows-amd64", "macos-arm64"],
      waiverPolicy: "waived-2026-12-08",
    }),
    /waived platform windows-amd64|record per certified platform/,
  );
});

test("malformed or missing evidence blocks the claim and raw logs stay private", (t) => {
  const logDir = mkdtempSync(resolve(tmpdir(), "acceptance-"));
  t.after(() => rmSync(logDir, { recursive: true, force: true }));
  const plan = planFor();
  const record = runPlan(plan, {
    logDir,
    runner: () => ({ status: 0, stdout: events() + "\ninvalid-private", stderr: "secret-sentinel" }),
  });
  assert.equal(acceptableRecord(record, true), false);
  const log = readFileSync(resolve(logDir, "go_internal_control_web.log"), "utf8");
  assert.doesNotMatch(log, /invalid-private|secret-sentinel/);
  assert.equal(JSON.parse(log).exitCode, 0);
  plan.steps = plan.steps.filter((step) => step.id !== "go:internal/control/host");
  const incomplete = runPlan(plan, { runner: () => ({ status: 0, stdout: events() }) });
  assert.equal(incomplete.features.find((item) => item.id === "terminal-studio").status, "blocked");
});

test("native validation requires a complete run-bound inventory with specific client tests", () => {
  const plan = planFor("windows-amd64");
  const original = { ...runPlan(plan, { runner: () => ({ status: 0, stdout: events() }) }),
    jobUrl: JOB_URL, sourceSha: SHA };
  const verify = (record) => validatePlatformRecord(record, { plan, sourceSha: SHA, jobUrl: JOB_URL });
  verify(original);
  for (const mutate of [
    (r) => { r.jobUrl = JOB_URL + "4"; },
    (r) => { r.sourceSha = "f".repeat(40); },
    (r) => { r.status = "failed"; },
    (r) => { r.features.pop(); },
    (r) => { r.features.push(r.features[0]); },
    (_, f) => { f.clients = 1; },
    (_, f) => { f.steps.pop(); },
    (_, f) => { f.steps[0].exitCode = 1; },
    (_, f) => { f.tests = f.tests.filter((test) => !test.startsWith("go:")); },
  ]) {
    const record = structuredClone(original);
    mutate(record, record.features.find((f) => f.id === "workspace-sharing"));
    assert.throws(() => verify(record));
  }
});

test("Vitest runs the locked script with the current Node executable", (t) => {
  const cwd = mkdtempSync(resolve(tmpdir(), "acceptance with spaces "));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  const dir = resolve(cwd, "node_modules/vitest");
  mkdirSync(dir, { recursive: true });
  writeFileSync(resolve(dir, "vitest.mjs"), 'import fs from "node:fs"; fs.writeFileSync("runtime", JSON.stringify(process.argv))');
  const plan = planFor();
  const step = plan.steps.find((s) => s.kind === "vitest");
  runPlan({ ...plan, steps: [{ ...step, cwd }], features: [] });
  const [runtime, , ...args] = readJson(resolve(cwd, "runtime"));
  assert.equal(runtime, process.execPath);
  assert.deepEqual(args, step.args);
});

test("assemble CLI requires independent native provenance from the repository", () => {
  for (const extra of [[], ["--native-certification-job-url", "https://github.com/other/nexus/actions/runs/123"]]) {
    const result = spawnSync(process.execPath, [
      fileURLToPath(new URL("./workspace-acceptance-e2e.mjs", import.meta.url)),
      "assemble", "--sha", SHA, "--ci-run-id", "123", ...extra,
    ], { encoding: "utf8" });
    assert.equal(result.status, 1);
    assert.match(result.stderr, /native records require --native-certification-job-url for this repository/);
  }
});

test("a failed step names the tests and nothing else", () => {
  const output = [
    JSON.stringify({ Action: "fail", Test: "TestSlow/case with secret text" }),
    JSON.stringify({ Action: "output", Test: "TestOther", Output: "token=abc" }),
    "--- FAIL: TestPlain (0.01s)",
    "token=abc",
  ].join("\n");
  assert.deepEqual(failedTestNames(output), ["TestPlain", "TestSlow"]);
});
