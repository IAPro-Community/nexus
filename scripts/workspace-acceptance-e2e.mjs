#!/usr/bin/env node
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, relative, resolve } from "node:path";
import process from "node:process";

export const PRODUCER = "nexus-v1-agent-workspace-e2e";
// Owner decision for exactly v1.1.0: Windows and macOS are not shipped, so the
// one check that needs their signed certification is waived. Nothing else is.
export const LINUX_ONLY_POLICY = "linux-only-v1.1.0";
const CROSS_PLATFORM_ID = "cross-platform-exact-sha";
export const PLATFORM_IDS = ["linux-amd64", "windows-amd64", "macos-arm64"];
const SHA = /^[0-9a-f]{40}$/;
const ACTION_URL = /^https:\/\/github\.com\/[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+\/actions\/runs\/\d+$/;
// Count only completed authenticated scenarios, never filenames, comments,
// or an unrelated test in a shared Go package.
const handoff = "TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity";
const attention = "TestTwoSupervisedACPProcessesAndTwoAuthenticatedHTTPClients";
const clientTests = new Map([
  ["terminal-studio", [handoff]],
  ["remote-companion", [handoff]],
  ["mobile-inbox", [attention]],
  ["remote-terminal", [handoff]],
  ["workspace-sharing", ["TestWorkspaceSharingTwoAuthenticatedClientsObserveRevocation"]],
  ["device-handoff", [handoff]],
  ["two-client-real-e2e", [attention, handoff, "TestTwoAgentsTwoClientsAttentionScenario"]],
]);
const webStep = "go:internal/control/web";

function passedWebTests(stdout) {
  const passed = new Set();
  for (const line of stdout.split("\n")) {
    if (!line.trim()) continue;
    let event;
    try {
      event = JSON.parse(line);
    } catch {
      return new Set();
    }
    if (event.Package === "github.com/IAPro-Community/nexus/internal/control/web" &&
        event.Action === "pass" && event.Test) passed.add(event.Test);
  }
  return passed;
}

export function acceptableRecord(record, allowIncomplete) {
  return ["passed", "blocked"].includes(record.status) &&
    Array.isArray(record.features) && record.features.length > 0 && record.features.every((feature) =>
    feature.status === "passed" ||
    (allowIncomplete && feature.id === "cross-platform-exact-sha" && feature.status === "blocked"),
  );
}

// Rebuild expectations from the candidate contract, never from a submitted
// artifact. A native seal can supply only the cross-platform SHA check.
export function validatePlatformRecord(record, { plan, sourceSha, jobUrl }) {
  if (record.schemaVersion !== 1 || record.producer !== PRODUCER ||
      record.platform !== plan.platform || record.sourceSha !== sourceSha ||
      !SHA.test(sourceSha) || record.jobUrl !== jobUrl || !ACTION_URL.test(jobUrl)) {
    throw new Error("acceptance provenance mismatch");
  }
  if (!acceptableRecord(record, true)) throw new Error("unsuccessful acceptance");
  const remaining = new Map(plan.features.map((f) => [f.id, f]));
  for (const f of record.features) {
    const expected = remaining.get(f.id);
    if (!expected) throw new Error("unknown or duplicate feature " + f.id);
    remaining.delete(f.id);
    if (f.id === "cross-platform-exact-sha" && f.status === "blocked") continue;
    const steps = new Set(f.steps?.map((step) => step.id));
    if (!Array.isArray(f.tests) || !f.tests.some((ref) => expected.plannedTests.includes(ref)) ||
        !steps.size || !expected.stepIds.every((id) => steps.has(id)) ||
        f.steps.some((step) => step.status !== "passed" || step.exitCode !== 0) ||
        f.clients !== expected.requiredClients) {
      throw new Error("incomplete proof for " + f.id);
    }
    if (expected.requiredClients === 2) {
      const scenarios = clientTests.get(f.id);
      if (!scenarios?.length || !scenarios.every((test) => f.tests.includes(webStep + "/" + test))) {
        throw new Error("missing client scenario for " + f.id);
      }
    }
  }
  if (remaining.size) throw new Error("missing capabilities");
}

export function readJson(file) {
  return JSON.parse(readFileSync(file, "utf8"));
}

function classify(ref) {
  if (ref.startsWith("web/scripts/e2e-")) return "e2e";
  if (/\.test\.[jt]sx?$/.test(ref)) return "vitest";
  if (/_test\.go$/.test(ref)) return "go";
  return null;
}

export function buildPlan({
  contract,
  map,
  root,
  platform,
  includeBrowserE2E = false,
}) {
  if (!PLATFORM_IDS.includes(platform)) {
    throw new Error(`unsupported platform ${platform}`);
  }
  const byId = new Map(
    contract.features.map((feature) => [feature.id, feature]),
  );
  const steps = new Map();
  const features = [];

  const addStep = (step) => {
    const existing = steps.get(step.id);
    if (existing) existing.tests = [...new Set([...existing.tests, ...step.tests])].sort();
    else steps.set(step.id, step);
    return step.id;
  };

  for (const entry of map.features) {
    const refs = new Set();
    for (const criterion of entry.criteria || []) {
      for (const ref of criterion.testRefs || []) refs.add(ref);
    }
    const stepIds = [];
    const goPackages = new Map();
    for (const ref of [...refs].sort()) {
      const kind = classify(ref);
      if (!kind) continue;
      if (kind === "e2e" && !includeBrowserE2E) continue;
      if (kind === "go") {
        const pkg = dirname(ref);
        if (!goPackages.has(pkg)) goPackages.set(pkg, []);
        goPackages.get(pkg).push(ref);
        continue;
      }
      const id = `${kind}:${ref}`;
      addStep({
        id,
        kind,
        cwd: kind === "vitest" ? resolve(root, "web") : root,
        command: kind === "vitest" ? "vitest" : "node",
        args:
          kind === "vitest"
            ? ["run", relative(resolve(root, "web"), resolve(root, ref))]
            : [ref],
        tests: [ref],
      });
      stepIds.push(id);
    }
    for (const [pkg, tests] of [...goPackages.entries()].sort()) {
      const id = `go:${pkg}`;
      addStep({
        id,
        kind: "go",
        cwd: root,
        command: "go",
        // Linux builds the HUD/desktop packages with the gtk3 tag (see the
        // Makefile); without it cmd/nexus-hud pulls GTK4 and fails to compile.
        args: ["test", ...(id === webStep ? ["-json"] : []), ...(platform.startsWith("linux") ? ["-tags=gtk3"] : []), "-count=1", `./${pkg}`],
        tests: tests.sort(),
      });
      stepIds.push(id);
    }
    const feature = byId.get(entry.id);
    if (!feature) throw new Error("unknown or duplicate feature " + entry.id);
    byId.delete(entry.id);
    if (feature.requiredClients === 2 && !stepIds.includes(webStep)) stepIds.push(webStep);
    features.push({
      id: entry.id,
      category: feature.category,
      requiredClients: feature.requiredClients,
      stepIds,
      plannedTests: [...refs].sort(),
    });
  }

  if (byId.size) throw new Error("missing features: " + [...byId].join(", "));
  features.sort((a, b) => a.id.localeCompare(b.id));
  return {
    schemaVersion: 1,
    producer: PRODUCER,
    platform,
    steps: [...steps.values()].sort((a, b) => a.id.localeCompare(b.id)),
    features,
  };
}

const defaultRunner = ({ command, args, cwd }) => {
  if (command === "vitest") {
    // Run the locked dependency under exactly the Node binary selected by CI.
    // Avoid platform-specific command shims and implicit package downloads.
    args = [resolve(cwd, "node_modules/vitest/vitest.mjs"), ...args];
    command = process.execPath;
  }
  const result = spawnSync(command, args, {
    cwd,
    encoding: "utf8",
    maxBuffer: 64 * 1024 * 1024,
  });
  return {
    status: result.status ?? 1,
    stdout: result.stdout || "",
    failureKind: result.error ? "process-error" : result.signal ? "terminated" : "nonzero-exit",
  };
};

// failedTestNames lists only test identifiers from Go output, never its text.
export function failedTestNames(stdout) {
  const names = new Set();
  for (const line of stdout.split("\n")) {
    let name = /^\s*--- FAIL: (\S+)/.exec(line)?.[1];
    try {
      const event = JSON.parse(line);
      if (event.Action === "fail") name = event.Test;
    } catch {
      // Plain text output.
    }
    name = String(name || "").split("/")[0];
    if (/^(Test|Fuzz|Example)\w*$/.test(name)) names.add(name);
  }
  return [...names].sort();
}

export function runPlan(plan, { runner = defaultRunner, logDir } = {}) {
  const stepResults = new Map();
  for (const step of plan.steps) {
    const started = Date.now();
    const outcome = runner({ command: step.command, args: step.args, cwd: step.cwd });
    const status = outcome.status === 0 ? "passed" : "failed";
    const result = {
      id: step.id,
      kind: step.kind,
      status,
      exitCode: outcome.status,
      durationMs: Date.now() - started,
      tests: step.tests,
      passed: step.id === webStep && status === "passed" ? passedWebTests(outcome.stdout || "") : null,
    };
    stepResults.set(step.id, result);
    if (status === "failed") {
      // Job logs need a sign-in; an annotation names the failure to anyone.
      const names = failedTestNames(outcome.stdout || "").join(", ");
      process.stderr.write(`::error title=Acceptance step failed::${step.id}: ${names || "no test name"}\n`);
    }
    if (logDir) {
      mkdirSync(logDir, { recursive: true });
      const safe = step.id.replace(/[^A-Za-z0-9._-]+/g, "_");
      writeFileSync(
        resolve(logDir, `${safe}.log`),
        // Uploaded artifacts must not contain arbitrary output from subprocesses.
        JSON.stringify({ ...result,
          failureKind: status === "failed" ? outcome.failureKind || "nonzero-exit" : undefined,
          passed: result.passed ? [...result.passed].filter(
          (name) => [...clientTests.values()].some((tests) => tests.includes(name)),
        ) : undefined }) + "\n",
      );
    }
  }

  const features = plan.features.map((feature) => {
    const results = feature.stepIds.map((id) => stepResults.get(id)).filter(Boolean);
    const failed = results.filter((result) => result.status !== "passed");
    const passedTests = results
      .filter((result) => result.status === "passed")
      .flatMap((result) => result.tests.filter((ref) => feature.plannedTests.includes(ref)));
    const required = clientTests.get(feature.id) || [];
    const passed = stepResults.get(webStep)?.passed;
    const twoClient = feature.requiredClients === 2 && required.length > 0 &&
      required.every((name) => passed?.has(name));
    const hasMappedTest = passedTests.length > 0;
    if (twoClient) passedTests.push(...required.map((name) => webStep + "/" + name));
    const missingClients = feature.requiredClients === 2 && !twoClient;
    const status = failed.length ? "failed" :
      !hasMappedTest || missingClients || results.length !== feature.stepIds.length ? "blocked" : "passed";
    return {
      id: feature.id,
      category: feature.category,
      status,
      tests: [...new Set(passedTests)].sort(),
      clients: twoClient ? 2 : 1,
      steps: results.map((result) => ({
        id: result.id,
        status: result.status,
        exitCode: result.exitCode,
        durationMs: result.durationMs,
      })),
    };
  });

  return {
    schemaVersion: 1,
    producer: PRODUCER,
    platform: plan.platform,
    status: features.some((feature) => feature.status === "failed")
      ? "failed"
      : features.some((feature) => feature.status === "blocked")
        ? "blocked"
        : "passed",
    features,
  };
}

export function assembleProof({
  records,
  sourceSha,
  ciRunId,
  nativeCertifications = [],
  waivedPlatforms = [],
  waiverPolicy = "",
  workspaceWaiver = "",
}) {
  if (!SHA.test(sourceSha || "")) {
    throw new Error("sourceSha must be 40 lowercase hex characters");
  }
  if (!/^[1-9][0-9]*$/.test(ciRunId || "")) {
    throw new Error("ciRunId must be a positive integer");
  }
  const waived = new Set(waivedPlatforms);
  for (const platform of waived) {
    if (!PLATFORM_IDS.includes(platform)) {
      throw new Error(`unexpected waived platform ${platform}`);
    }
  }
  if (workspaceWaiver && workspaceWaiver !== "waived-2026-12-08") {
    throw new Error("unsupported Agent Workspace waiver policy");
  }
  if (waived.size === PLATFORM_IDS.length) {
    throw new Error("at least one platform must remain certified");
  }
  if (waived.size > 0) {
    if (!["waived-2026-12-08", LINUX_ONLY_POLICY].includes(waiverPolicy)) {
      throw new Error("unsupported native waiver policy");
    }
    if (waived.has("linux-amd64")) {
      throw new Error("the Linux platform can never be waived");
    }
    if (waived.size !== 2 || !waived.has("windows-amd64") || !waived.has("macos-arm64")) {
      throw new Error("the native waiver covers exactly Windows and macOS");
    }
  }
  const activePlatforms = PLATFORM_IDS.filter((platform) => !waived.has(platform));
  if (!Array.isArray(records) || records.length !== activePlatforms.length) {
    throw new Error("exactly one record per certified platform is required");
  }
  const byPlatform = new Map();
  for (const record of records) {
    if (!PLATFORM_IDS.includes(record.platform)) {
      throw new Error(`unexpected platform ${record.platform}`);
    }
    if (waived.has(record.platform)) {
      throw new Error(`waived platform ${record.platform} must not supply a record`);
    }
    if (byPlatform.has(record.platform)) {
      throw new Error(`duplicated platform ${record.platform}`);
    }
    if (record.schemaVersion !== 1 || record.producer !== PRODUCER) {
      throw new Error(`platform ${record.platform} record schema/producer mismatch`);
    }
    if (record.sourceSha !== sourceSha) {
      throw new Error(`platform ${record.platform} sourceSha mismatch`);
    }
    if (!Array.isArray(record.features) || record.features.length === 0) {
      throw new Error(`platform ${record.platform} record has no feature inventory`);
    }
    if (!ACTION_URL.test(record.jobUrl || "")) {
      throw new Error(`platform ${record.platform} jobUrl is not a GitHub Actions run URL`);
    }
    byPlatform.set(record.platform, record);
  }
  for (const platform of activePlatforms) {
    if (!byPlatform.has(platform)) throw new Error(`missing platform ${platform}`);
  }

  const ids = [...new Set(records.flatMap((record) => record.features.map((f) => f.id)))].sort();
  const validCertification = (id) => {
    const certification = nativeCertifications.find((entry) => entry.id === id);
    return certification &&
      certification.sourceSha === sourceSha &&
      certification.jobUrl &&
      ACTION_URL.test(certification.jobUrl) &&
      Array.isArray(certification.tests) &&
      certification.tests.length > 0
      ? certification
      : null;
  };
  const waivedFeature = (id) =>
    waived.size > 0 && waiverPolicy === LINUX_ONLY_POLICY && id === CROSS_PLATFORM_ID;
  const features = ids.map((id) => {
    const perPlatform = activePlatforms.map((platform) => {
      const record = byPlatform.get(platform);
      return record.features.find((feature) => feature.id === id);
    });
    const certification = validCertification(id);
    const coveredByPlatform = perPlatform.every(
      (feature) => feature?.status === "passed",
    );
    const coveredByCertification = certification !== null;
    // An explicit failure on a certified platform is never overridden by a
    // native certification entry.
    const anyFailed = perPlatform.some((feature) => feature?.status === "failed");
    const status = anyFailed
      ? "failed"
      : coveredByPlatform || coveredByCertification
        ? "passed"
        : waivedFeature(id)
          ? "waived"
          : "blocked";
    const tests = [
      ...new Set([
        ...perPlatform.flatMap((feature) => feature?.tests || []),
        ...(coveredByCertification ? certification.tests : []),
      ]),
    ].sort();
    const clients = Math.min(
      ...perPlatform.map((feature) => feature?.clients || 1),
      coveredByCertification ? certification.clients || 1 : Infinity,
    );
    const jobUrl =
      perPlatform.find((feature) => feature?.status === "passed")?.jobUrl ||
      (coveredByCertification ? certification.jobUrl : undefined) ||
      byPlatform.get(activePlatforms[0]).jobUrl;
    return { id, status, sourceSha, jobUrl, tests, clients };
  });

  return {
    schemaVersion: 1,
    sourceSha,
    ciRunId,
    producer: PRODUCER,
    ...(waiverPolicy ? { nativeWaiver: waiverPolicy } : {}),
    ...(workspaceWaiver ? { workspaceWaiver } : {}),
    platforms: Object.fromEntries([
      ...activePlatforms.map((platform) => {
        const record = byPlatform.get(platform);
        const covered = record.features.every(
          (feature) =>
            feature?.status === "passed" ||
            (feature?.status === "blocked" &&
              (validCertification(feature.id) !== null || waivedFeature(feature.id))),
        );
        const failed = record.features.some(
          (feature) =>
            feature?.status === "failed",
        );
        return [
          platform,
          {
            status: covered ? "passed" : failed ? "failed" : "blocked",
            sourceSha,
            jobUrl: record.jobUrl,
          },
        ];
      }),
      ...[...waived].map((platform) => [
        platform,
        { status: "waived", sourceSha, waiver: waiverPolicy },
      ]),
    ]),
    features,
  };
}

function option(name, fallback = null) {
  const index = process.argv.indexOf(name);
  if (index < 0) return fallback;
  const value = process.argv[index + 1];
  if (!value || value.startsWith("--")) {
    throw new Error(`missing value for ${name}`);
  }
  return value;
}

function optionAll(name) {
  const values = [];
  for (let index = 0; index < process.argv.length; index++) {
    if (process.argv[index] !== name) continue;
    const value = process.argv[index + 1];
    if (!value || value.startsWith("--")) {
      throw new Error(`missing value for ${name}`);
    }
    values.push(value);
  }
  return values;
}

function loadRoot() {
  return resolve(import.meta.dirname, "..");
}

function main() {
  const mode = process.argv[2];
  const root = loadRoot();
  const contract = readJson(
    resolve(root, "docs/reference/agent-workspace-v1.json"),
  );
  const map = readJson(
    resolve(root, "docs/reference/agent-workspace-v1-evidence-map.json"),
  );

  if (mode === "plan") {
    const platform = option("--platform", "linux-amd64");
    const plan = buildPlan({
      contract,
      map,
      root,
      platform,
      includeBrowserE2E: process.argv.includes("--include-browser-e2e"),
    });
    process.stdout.write(`${JSON.stringify(plan, null, 2)}\n`);
    return;
  }

  if (mode === "run") {
    const platform = option("--platform");
    const sourceSha = option("--sha");
    const jobUrl = option("--job-url");
    if (!SHA.test(sourceSha || "")) {
      throw new Error("--sha must be 40 lowercase hex characters");
    }
    if (!ACTION_URL.test(jobUrl || "")) {
      throw new Error("--job-url must be a GitHub Actions run URL");
    }
    const plan = buildPlan({
      contract,
      map,
      root,
      platform,
      includeBrowserE2E: process.argv.includes("--include-browser-e2e"),
    });
    const record = runPlan(plan, { logDir: option("--log-dir") });
    const payload = {
      ...record,
      sourceSha,
      jobUrl,
      generatedAtUtc: new Date().toISOString(),
    };
    const out = option("--out");
    if (out) {
      mkdirSync(dirname(resolve(out)), { recursive: true });
      writeFileSync(resolve(out), `${JSON.stringify(payload, null, 2)}\n`);
    }
    process.stdout.write(`${JSON.stringify(payload, null, 2)}\n`);
    if (!acceptableRecord(payload, process.argv.includes("--allow-incomplete"))) {
      process.exitCode = 1;
    }
    return;
  }

  if (mode === "assemble") {
    const sourceSha = option("--sha");
    const ciRunId = option("--ci-run-id");
    const waiverPolicy = option("--native-waiver");
    const workspaceWaiver = option("--workspace-waiver");
    // A waiver names exactly the platforms whose native certification jobs
    // were skipped; every platform without a record must be declared waived.
    const waivedPlatforms = waiverPolicy
      ? PLATFORM_IDS.filter((platform) => !option(`--${platform}`))
      : [];
    const certificationJobUrl = option("--native-certification-job-url");
    const repository = process.env.GITHUB_REPOSITORY || "IAPro-Community/nexus";
    const activePlatforms = PLATFORM_IDS.filter((platform) => !waivedPlatforms.includes(platform));
    if (activePlatforms.some((platform) => platform !== "linux-amd64") &&
        (!ACTION_URL.test(certificationJobUrl || "") ||
         !certificationJobUrl.startsWith("https://github.com/" + repository + "/actions/runs/"))) {
      throw new Error("native records require --native-certification-job-url for this repository");
    }
    const records = activePlatforms.map((platform) => {
      const file = option(`--${platform}`);
      if (!file) throw new Error(`missing --${platform}`);
      const record = readJson(resolve(file));
      if (record.platform !== platform) {
        throw new Error(`--${platform} evidence declares platform ${record.platform}`);
      }
      const jobUrl = platform === "linux-amd64"
        ? "https://github.com/" + repository + "/actions/runs/" + ciRunId
        : certificationJobUrl;
      validatePlatformRecord(record, { plan: buildPlan({ contract, map, root, platform }), sourceSha, jobUrl });
      return record;
    });
    const nativeIds = optionAll("--native-certified");
    if (nativeIds.some((id) => id !== "cross-platform-exact-sha")) {
      throw new Error("native certification covers only cross-platform-exact-sha");
    }
    const certificationTests = optionAll("--native-certification-test");
    const nativeCertifications = nativeIds.map((id) => ({
      id,
      sourceSha,
      jobUrl: certificationJobUrl || "",
      tests:
        certificationTests.length > 0
          ? certificationTests
          : [`native-certification-${sourceSha}`],
      clients: 1,
    }));
    const proof = assembleProof({
      records,
      sourceSha,
      ciRunId,
      nativeCertifications,
      waivedPlatforms,
      waiverPolicy: waiverPolicy || "",
      workspaceWaiver: workspaceWaiver || "",
    });
    const out = option("--out");
    if (out) {
      mkdirSync(dirname(resolve(out)), { recursive: true });
      writeFileSync(resolve(out), `${JSON.stringify(proof, null, 2)}\n`);
    }
    process.stdout.write(`${JSON.stringify(proof, null, 2)}\n`);
    return;
  }

  throw new Error(
    "usage: workspace-acceptance-e2e.mjs plan|run|assemble [options]",
  );
}

if (process.argv[1] && resolve(process.argv[1]) === resolve(import.meta.filename)) {
  try {
    main();
  } catch (error) {
    console.error(`workspace-acceptance-e2e: ${error?.message || error}`);
    process.exit(1);
  }
}
