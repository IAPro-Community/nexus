import { spawnSync } from "node:child_process";
import { existsSync, readFileSync, realpathSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const releaseReadinessPath = resolve(root, "docs/design/nex/RELEASE_READINESS.json");
const readinessVerifierPath = resolve(root, "scripts/verify-nex-release-readiness.mjs");

// SemVer 2.0.0 with the mandatory "v" tag prefix: no leading zeros and no empty
// dot-separated identifiers. Without the "m" flag, "$" only matches at the very
// end of the input, so a trailing newline is rejected too.
const number = "(?:0|[1-9]\\d*)";
const prereleaseId = `(?:${number}|\\d*[A-Za-z-][0-9A-Za-z-]*)`;
const semverTag = new RegExp(
  `^v${number}\\.${number}\\.${number}` +
    `(?:-${prereleaseId}(?:\\.${prereleaseId})*)?` +
    "(?:\\+[0-9A-Za-z-]+(?:\\.[0-9A-Za-z-]+)*)?$",
);

function assertSemverTag(value, label) {
  if (typeof value !== "string" || !semverTag.test(value)) {
    throw new TypeError(`${label} must be a v-prefixed semantic version tag`);
  }
  return value;
}

export function validateNexReleaseTarget(value) {
  return assertSemverTag(value, "release_target");
}

export function isNexReleaseTarget(releaseVersion, target) {
  // Build metadata does not change version precedence, so it must not be usable
  // to step around the gate.
  const precedence = (tag) => tag.split("+", 1)[0];
  return (
    precedence(assertSemverTag(releaseVersion, "release version")) ===
    precedence(validateNexReleaseTarget(target))
  );
}

const approvalRecord = /^docs\/design\/nex\/approval-records\/[A-Za-z0-9_.-]+\.md$/;
const documentationPath = /^(docs|DEV)\//;
const previewFlag = "--channel=unsigned-preview";

const git = (...args) => spawnSync("git", args, { cwd: root, encoding: "utf8" });

// The unsigned test channel is not a certification. It accepts what the owner
// waived, but only for a prerelease, only when the owner authorized that exact
// code, and only if nothing but documentation changed since. The stable release
// and the public site keep requiring --require-ready.
function assertUnsignedPreview(releaseVersion, manifest, expectedHead) {
  const core = assertSemverTag(releaseVersion, "release version").split("+", 1)[0];
  if (!core.includes("-")) throw new Error("The unsigned preview channel only takes prereleases");

  const preview = manifest.preview_channel ?? {};
  if (!preview.version || !isNexReleaseTarget(releaseVersion, preview.version)) {
    throw new Error(`Release ${releaseVersion} was not authorized for the unsigned preview channel`);
  }
  if (!preview.authorized_by || !preview.authorized_at) {
    throw new Error("Unsigned preview lacks the owner authorization");
  }
  if (!approvalRecord.test(preview.record ?? "") || !existsSync(resolve(root, preview.record))) {
    throw new Error("Unsigned preview lacks an existing owner approval record");
  }

  const gates = manifest.requirements ?? [];
  const open = gates.filter((gate) => !["PASSED", "WAIVED_BY_OWNER"].includes(gate.status));
  if (gates.length === 0 || open.length > 0) {
    throw new Error(`Unsigned preview has open NEX gates: ${open.map((gate) => gate.id).join(", ")}`);
  }

  const candidate = preview.candidate_commit;
  if (!/^[0-9a-f]{40}$/.test(candidate ?? "")) {
    throw new Error("preview_channel.candidate_commit must be a 40-character commit SHA");
  }
  const head = git("rev-parse", "HEAD").stdout.trim();
  if (expectedHead && head !== expectedHead) {
    throw new Error(`Checkout ${head} is not the expected SHA ${expectedHead}`);
  }
  if (git("merge-base", "--is-ancestor", candidate, "HEAD").status !== 0) {
    throw new Error(`Candidate ${candidate} is not part of this checkout's history`);
  }
  // --no-renames lists the removed source when code moves into docs/.
  const delta = git("diff", "--no-renames", "--name-only", candidate, "HEAD");
  if (delta.status !== 0) throw new Error("Could not compare the checkout with the candidate");
  const code = delta.stdout.split("\n").filter((file) => file && !documentationPath.test(file));
  if (code.length > 0) {
    throw new Error(`Code changed after the authorized candidate: ${code.slice(0, 5).join(", ")}`);
  }
}

function runReadiness(...args) {
  const result = spawnSync(process.execPath, [readinessVerifierPath, ...args], {
    cwd: root,
    stdio: "inherit",
  });
  if (result.error) throw result.error;
  process.exitCode = result.status ?? 1;
}

function main() {
  const releaseVersion = process.argv[2];
  const manifest = JSON.parse(readFileSync(releaseReadinessPath, "utf8"));
  if (process.argv[3] === previewFlag) {
    assertUnsignedPreview(releaseVersion, manifest, process.env.NEX_EXPECTED_REFERENCE_SHA);
    // Without --require-ready: the verifier still rejects a dishonest status
    // and a waiver that has no approval record.
    runReadiness();
    return;
  }
  const target = validateNexReleaseTarget(manifest.release_target);
  const expectedReferenceSha = process.env.NEX_EXPECTED_REFERENCE_SHA;
  if (expectedReferenceSha) {
    if (!/^[0-9a-f]{40}$/.test(expectedReferenceSha)) {
      throw new Error("NEX_EXPECTED_REFERENCE_SHA must be a 40-character lowercase commit SHA");
    }
    if (manifest.reference_commit !== expectedReferenceSha) {
      throw new Error(
        `Readiness reference_commit ${manifest.reference_commit} does not match expected SHA ${expectedReferenceSha}`,
      );
    }
  }
  if (!isNexReleaseTarget(releaseVersion, target)) {
    throw new Error(
      `Release ${releaseVersion} does not match the declared NEX target ${target}; update the release target before publishing.`,
    );
  }

  runReadiness("--require-ready");
}

// Compare real paths: a symlinked invocation must not skip main() and exit 0.
function invokedDirectly() {
  if (!process.argv[1]) return false;
  try {
    return realpathSync(process.argv[1]) === realpathSync(fileURLToPath(import.meta.url));
  } catch {
    return false;
  }
}

if (invokedDirectly()) {
  try {
    main();
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
