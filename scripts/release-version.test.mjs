import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { copyFile, mkdir, mkdtemp, readFile, rm, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { test } from "node:test";
import { isNexReleaseTarget, validateNexReleaseTarget } from "./verify-nex-release-target.mjs";
import { nextBetaVersion, stageBetaVersionFiles } from "./release-version.mjs";

test("beta increments only the prerelease counter", () => {
  assert.equal(nextBetaVersion("1.0.0-beta.9"), "1.0.0-beta.10");
  assert.equal(nextBetaVersion("1.0.0"), "1.1.0-beta.0");
  assert.throws(() => nextBetaVersion("1.0.0-rc.2"), /prerelease/);
  assert.throws(() => nextBetaVersion("broken"), /inválida/);
});

test("NEX target accepts stable and prerelease semantic version tags", () => {
  assert.equal(validateNexReleaseTarget("v1.0.2"), "v1.0.2");
  assert.equal(validateNexReleaseTarget("v1.0.0-rc.1"), "v1.0.0-rc.1");
  assert.equal(validateNexReleaseTarget("v1.0.0+build.5"), "v1.0.0+build.5");
});

test("NEX target rejects malformed manifest values", () => {
  const malformed = [false, {}, "", "1.0.2", "v1.0", "v1.0.2-", "v1.0.2+"];
  malformed.push("v1.0.2..bad", "v1.0.2-..bad", "v1.0.0-a..b", "v1.0.0+..bad", "v1.0.0-rc.");
  malformed.push("v01.0.2", "v1.0.0-01", "v1.0.2\n", "v1.0.2-rc.1\n", " v1.0.2");
  for (const value of malformed) {
    assert.throws(() => validateNexReleaseTarget(value), /v-prefixed semantic version/);
  }
});

test("only an exact release target requires the NEX readiness gate", () => {
  assert.equal(isNexReleaseTarget("v1.0.2", "v1.0.2"), true);
  assert.equal(isNexReleaseTarget("v1.0.2+build.1", "v1.0.2"), true);
  assert.equal(isNexReleaseTarget("v1.1.0", "v1.0.2"), false);
  assert.throws(() => isNexReleaseTarget("v1.1.0", false), /v-prefixed semantic version/);
  for (const version of [undefined, "v1.0.2\n", "v1.0.2..bad"]) {
    assert.throws(() => isNexReleaseTarget(version, "v1.0.2"), /v-prefixed semantic version/);
  }
});

test("NEX target CLI fails closed, including for non-target releases and symlinked paths", async () => {
  const dir = await mkdtemp(path.join(tmpdir(), "nexus-release-target-"));
  try {
    const scripts = path.join(dir, "scripts");
    const helper = path.join(scripts, "verify-nex-release-target.mjs");
    await mkdir(scripts);
    await mkdir(path.join(dir, "docs/design/nex"), { recursive: true });
    await copyFile(new URL("./verify-nex-release-target.mjs", import.meta.url), helper);
    // Stand-in for the readiness verifier: a distinct status proves it ran.
    await writeFile(path.join(scripts, "verify-nex-release-readiness.mjs"), "process.exit(3);\n");
    await writeFile(
      path.join(dir, "docs/design/nex/RELEASE_READINESS.json"),
      JSON.stringify({ release_target: "v1.0.2", reference_commit: "a".repeat(40) }),
    );
    const status = (script, args, expectedReferenceSha = "") =>
      spawnSync(process.execPath, [script, ...args], {
        env: { ...process.env, NEX_EXPECTED_REFERENCE_SHA: expectedReferenceSha },
      }).status;

    assert.equal(status(helper, ["v1.0.2"]), 3);
    assert.equal(status(helper, ["v1.0.2"], "a".repeat(40)), 3);
    assert.equal(status(helper, ["v1.0.2"], "b".repeat(40)), 1);
    assert.equal(status(helper, ["v1.1.0"]), 1);
    assert.equal(status(helper, ["v1.0.2\n"]), 1);
    assert.equal(status(helper, []), 1);
    if (process.platform !== "win32") {
      const link = path.join(dir, "linked-helper.mjs");
      await symlink(helper, link);
      assert.equal(status(link, ["v1.0.2"]), 3);
    }
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

test("unsigned preview takes waived gates only for the authorized prerelease code", async () => {
  const dir = await mkdtemp(path.join(tmpdir(), "nexus-preview-target-"));
  try {
    const helper = path.join(dir, "scripts/verify-nex-release-target.mjs");
    const manifestPath = path.join(dir, "docs/design/nex/RELEASE_READINESS.json");
    const record = "docs/design/nex/approval-records/NEX-PREVIEW.md";
    await mkdir(path.dirname(helper), { recursive: true });
    await mkdir(path.join(dir, path.dirname(record)), { recursive: true });
    await copyFile(new URL("./verify-nex-release-target.mjs", import.meta.url), helper);
    await writeFile(
      path.join(dir, "scripts/verify-nex-release-readiness.mjs"),
      'process.exit(process.argv.includes("--require-ready") ? 3 : 0);\n',
    );
    await writeFile(path.join(dir, record), "# Owner authorization\n");
    const git = (...args) => {
      const identity = ["-c", "user.name=Nexus test", "-c", "user.email=test@example.invalid"];
      const result = spawnSync("git", [...identity, ...args], { cwd: dir, encoding: "utf8" });
      assert.equal(result.status, 0, result.stderr);
      return result.stdout.trim();
    };
    const commit = (message) => {
      git("add", "-A");
      git("commit", "-qm", message);
      return git("rev-parse", "HEAD");
    };
    git("init", "-q");
    const candidate = commit("code");
    const manifest = {
      release_target: "v1.0.2",
      requirements: [
        { id: "a", status: "PASSED" },
        { id: "b", status: "WAIVED_BY_OWNER" },
      ],
      preview_channel: {
        version: "v1.1.0-beta.1",
        authorized_by: "owner",
        authorized_at: "2026-12-30",
        record,
        candidate_commit: candidate,
      },
    };
    const save = (value) => writeFile(manifestPath, JSON.stringify(value));
    const status = (version, sha = "") =>
      spawnSync(process.execPath, [helper, version, "--channel=unsigned-preview"], {
        env: { ...process.env, NEX_EXPECTED_REFERENCE_SHA: sha },
      }).status;

    await save(manifest);
    const head = commit("docs: authorize");
    assert.equal(status("v1.1.0-beta.1"), 0);
    assert.equal(status("v1.1.0-beta.1", head), 0);
    assert.equal(status("v1.1.0-beta.1", candidate), 1);
    assert.equal(status("v1.1.0-beta.2"), 1);
    assert.equal(status("v1.1.0"), 1);

    const preview = (change) => ({
      ...manifest,
      preview_channel: { ...manifest.preview_channel, ...change },
    });
    for (const broken of [
      { ...manifest, preview_channel: undefined },
      { ...manifest, requirements: [{ id: "a", status: "BLOCKED" }] },
      { ...manifest, requirements: [] },
      preview({ record: "docs/design/nex/approval-records/MISSING.md" }),
      preview({ record: "README.md" }),
      preview({ authorized_by: "" }),
      preview({ candidate_commit: "b".repeat(40) }),
    ]) {
      await save(broken);
      assert.equal(status("v1.1.0-beta.1"), 1, JSON.stringify(broken.preview_channel));
    }

    await save(manifest);
    await writeFile(path.join(dir, "product.go"), "package product\n");
    commit("code after authorization");
    assert.equal(status("v1.1.0-beta.1"), 1);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

async function withFixture(version, packageVersion, callback) {
  const dir = await mkdtemp(path.join(tmpdir(), "nexus-release-test-"));
  const versionPath = path.join(dir, "VERSION");
  const packagePath = path.join(dir, "package.json");
  const originalVersion = `${version}\n`;
  const originalPackage = JSON.stringify(
    { name: "iapro-nexus-web", version: packageVersion, scripts: { test: "vitest run" } },
    null,
    2,
  ) + "\n";
  try {
    await writeFile(versionPath, originalVersion);
    await writeFile(packagePath, originalPackage);
    await callback({ versionPath, packagePath, originalVersion, originalPackage });
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
}

test("staging synchronizes both files and rollback restores their original bytes", async () => {
  await withFixture("1.0.0-beta.9", "1.0.0-beta.9", async (fixture) => {
    const staged = await stageBetaVersionFiles(fixture.versionPath, fixture.packagePath);
    assert.equal(staged.previous, "1.0.0-beta.9");
    assert.equal(staged.next, "1.0.0-beta.10");
    assert.equal((await readFile(fixture.versionPath, "utf8")).trim(), staged.next);
    const pkg = JSON.parse(await readFile(fixture.packagePath, "utf8"));
    assert.equal(pkg.version, staged.next);
    assert.equal(pkg.scripts.test, "vitest run");
    await staged.rollback();
    assert.equal(await readFile(fixture.versionPath, "utf8"), fixture.originalVersion);
    assert.equal(await readFile(fixture.packagePath, "utf8"), fixture.originalPackage);
  });
});

test("mismatched version contract fails before changing files", async () => {
  await withFixture("1.0.0-beta.9", "1.0.0-beta.8", async (fixture) => {
    await assert.rejects(
      stageBetaVersionFiles(fixture.versionPath, fixture.packagePath),
      /Contrato de versão inválido/,
    );
    assert.equal(await readFile(fixture.versionPath, "utf8"), fixture.originalVersion);
    assert.equal(await readFile(fixture.packagePath, "utf8"), fixture.originalPackage);
  });
});
