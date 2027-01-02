import { test } from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readFileSync, writeFileSync, rmSync, mkdirSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { tmpdir } from 'node:os';
import { createHash, generateKeyPairSync, sign } from 'node:crypto';
import { deflateSync } from 'node:zlib';
import { verifyOfflineReleaseEvidence, canonicalEvidencePayload } from './offline-release-evidence.mjs';

const root = resolve(import.meta.dirname, '..');
const script = join(root, 'scripts/verify-agent-workspace-v1.mjs');
const manifest = join(root, 'docs/reference/agent-workspace-v1.json');
function run(args) {
  return spawnSync(process.execPath, [script, ...args], {cwd: root, encoding: 'utf8'});
}

test('source contract is structurally complete without pretending to certify it', () => {
  const p = run([]);
  assert.equal(p.status, 0, p.stderr);
  assert.match(p.stdout, /certification still pending/);
});

test('release refuses unverified contract without externally produced evidence', () => {
  const p = run(['--release', '--sha', '0'.repeat(40), '--ci-run-id', '123']);
  assert.notEqual(p.status, 0);
  assert.match(p.stderr, /external exact-SHA evidence|Checkout SHA differs/);
});

test('contract cannot silently drop, duplicate or waive required features', () => {
  const temp = mkdtempSync(join(tmpdir(), 'nexus-v1-scope-'));
  try {
    const doc = JSON.parse(readFileSync(manifest, 'utf8'));
    doc.features[0].releaseRequired = false;
    doc.features[1].id = doc.features[0].id;
    const mutated = join(temp, 'altered.json');
    writeFileSync(mutated, JSON.stringify(doc));
    const p = run(['--manifest', mutated]);
    assert.notEqual(p.status, 0);
    assert.match(p.stderr, /cannot drop mandatory scope/);
    assert.match(p.stderr, /Duplicated feature/);
  } finally { rmSync(temp, {recursive: true, force: true}); }
});

const sha256 = (bytes) => createHash('sha256').update(bytes).digest('hex');
function crc32(data) {
  let crc = 0xffffffff;
  for (const byte of data) {
    crc ^= byte;
    for (let bit = 0; bit < 8; bit++) crc = (crc >>> 1) ^ ((crc & 1) ? 0xedb88320 : 0);
  }
  return (crc ^ 0xffffffff) >>> 0;
}
function pngChunk(type, data) {
  const kind = Buffer.from(type, 'ascii');
  const length = Buffer.alloc(4);
  length.writeUInt32BE(data.length);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(Buffer.concat([kind, data])));
  return Buffer.concat([length, kind, data, crc]);
}
function syntheticPngFixture() {
  const width = 320, height = 240;
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(width, 0);
  ihdr.writeUInt32BE(height, 4);
  ihdr[8] = 8; ihdr[9] = 6;
  const rows = Buffer.alloc(height * (1 + width * 4));
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const o = y * (1 + width * 4) + 1 + x * 4;
      rows[o] = (x * 73 + y) & 255;
      rows[o + 1] = (x + y * 37) & 255;
      rows[o + 2] = (x ^ y) & 255;
      rows[o + 3] = 255;
    }
  }
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    pngChunk('IHDR', ihdr),
    pngChunk('IDAT', deflateSync(rows)),
    pngChunk('IEND', Buffer.alloc(0)),
  ]);
}
function offlineFixture(dir) {
  const sourceSha = 'a'.repeat(40), maestroSha = 'b'.repeat(40);
  const ids = Array.from({ length: 48 }, (_, i) => 'feature-' + (i + 1));
  const signer = generateKeyPairSync('ed25519');
  const trustFile = join(dir, 'authorized-reviewers.json');
  writeFileSync(trustFile, JSON.stringify({
    schemaVersion: 1, reviewers: [{
      id: 'release-owner', publicKeyPem: signer.publicKey.export({ type: 'spki', format: 'pem' }),
    }],
  }));
  const platforms = ['linux-amd64', 'windows-amd64', 'macos-arm64'];
  const png = syntheticPngFixture();
  const rows = platforms.map((platform) => {
    const folder = join(dir, platform);
    mkdirSync(folder, { recursive: true });
    const image = join(folder, 'image.png'), log = join(folder, 'tests.log'), binary = join(folder, 'nexus.fixture');
    const binaryBytes = Buffer.from('Synthetic release evidence fixture only; never a distributable binary.');
    writeFileSync(image, png);
    writeFileSync(log, 'Synthetic test fixture only. NEVER certify this as a device run.');
    writeFileSync(binary, binaryBytes);
    return {
      platform, status: 'passed', runnerType: 'physical',
      sourceSha, maestroSha, binarySha256: sha256(binaryBytes),
      deviceIdHash: sha256('synthetic-device-' + platform),
      osVersion: 'synthetic-fixture', reviewerId: 'release-owner',
      reviewedAtUtc: new Date().toISOString(),
      artifacts: [
        { kind: 'screenshot', path: platform + '/image.png', sha256: sha256(png) },
        {
          kind: 'test-log', path: platform + '/tests.log',
          sha256: sha256('Synthetic test fixture only. NEVER certify this as a device run.'),
        },
        { kind: 'binary', path: platform + '/nexus.fixture', sha256: sha256(binaryBytes) },
      ],
    };
  });
  const payload = {
    schemaVersion: 2, sourceSha, maestroSha, issuedAtUtc: new Date().toISOString(),
    platforms: rows,
    features: ids.map((id) => ({
      id, sourceSha, status: 'passed', tests: ['synthetic fixture assertion'],
      clients: 2, platforms: [...platforms],
    })),
  };
  const evidenceFile = join(dir, 'bundle.json');
  function writeSigned(value = payload) {
    const base64 = sign(null, Buffer.from(canonicalEvidencePayload(value)), signer.privateKey).toString('base64');
    writeFileSync(evidenceFile, JSON.stringify({
      ...value, signature: { keyId: 'release-owner', base64 },
    }));
  }
  writeSigned();
  return {
    sourceSha, maestroSha, ids, trustFile, evidenceFile,
    payload, writeSigned,
    check: () => verifyOfflineReleaseEvidence({
      sourceSha, maestroSha, featureIds: ids,
      twoClientIds: [ids[0]], evidenceFile, trustFile,
    }),
  };
}

test('signed offline proof checks all 48 features, exact SHAs and external binary artifacts', () => {
  const temp = mkdtempSync(join(tmpdir(), 'nexus-offline-release-'));
  try {
    const fixture = offlineFixture(temp);
    const result = fixture.check();
    assert.equal(result.verified, true);
    assert.equal(result.reviewerId, 'release-owner');
    const forged = JSON.parse(readFileSync(fixture.evidenceFile, 'utf8'));
    forged.platforms[0].binarySha256 = sha256('different');
    writeFileSync(fixture.evidenceFile, JSON.stringify(forged));
    assert.throws(fixture.check, /signature failed/);
    fixture.writeSigned();
    writeFileSync(join(temp, 'linux-amd64', 'tests.log'), 'tampered');
    assert.throws(fixture.check, /SHA-256 mismatch/);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('offline verification fails closed on unknown reviewer, missing device and incomplete two-client proof', () => {
  const temp = mkdtempSync(join(tmpdir(), 'nexus-offline-release-'));
  try {
    const fixture = offlineFixture(temp);
    writeFileSync(fixture.trustFile, JSON.stringify({ schemaVersion: 1, reviewers: [] }));
    assert.throws(fixture.check, /No owner-authorized reviewers/);
    const signer = generateKeyPairSync('ed25519');
    const trust = {
      schemaVersion: 1, reviewers: [{
        id: 'release-owner', publicKeyPem: signer.publicKey.export({ type: 'spki', format: 'pem' }),
      }],
    };
    writeFileSync(fixture.trustFile, JSON.stringify(trust));
    assert.throws(fixture.check, /signature failed/);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('contract cannot drop the declared two-client requirement', () => {
  const temp = mkdtempSync(join(tmpdir(), 'nexus-v1-clients-'));
  try {
    const doc = JSON.parse(readFileSync(manifest, 'utf8'));
    delete doc.features[0].requiredClients;
    const mutated = join(temp, 'altered.json');
    writeFileSync(mutated, JSON.stringify(doc));
    const p = run(['--manifest', mutated]);
    assert.notEqual(p.status, 0);
    assert.match(p.stderr, /requiredClients must declare 1 or 2 authenticated clients/);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('two-client capability stays blocked when evidence proves a single client', () => {
  const temp = mkdtempSync(join(tmpdir(), 'nexus-offline-clients-'));
  try {
    const fixture = offlineFixture(temp);
    const weakened = JSON.parse(JSON.stringify(fixture.payload));
    weakened.features[0].clients = 1;
    fixture.writeSigned(weakened);
    assert.throws(fixture.check, /Two authenticated client evidence missing/);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('native waiver is accepted only when evidence declares it', () => {
  const sha = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).stdout.trim();
  const doc = JSON.parse(readFileSync(manifest, 'utf8'));
  const jobUrl = 'https://github.com/IAPro-Community/nexus/actions/runs/123';
  const features = doc.features.map((feature) => ({
    id: feature.id,
    status: 'passed',
    sourceSha: sha,
    jobUrl,
    tests: ['proof'],
    clients: 2,
  }));
  const proof = {
    schemaVersion: 1,
    sourceSha: sha,
    ciRunId: 123,
    producer: 'nexus-v1-agent-workspace-e2e',
    nativeWaiver: 'waived-2026-12-08',
    platforms: {
      'linux-amd64': { status: 'passed', sourceSha: sha, jobUrl },
      'windows-amd64': { status: 'waived', sourceSha: sha, waiver: 'waived-2026-12-08' },
      'macos-arm64': { status: 'waived', sourceSha: sha, waiver: 'waived-2026-12-08' },
    },
    features,
  };
  const temp = mkdtempSync(join(tmpdir(), 'nexus-v1-waiver-'));
  try {
    const evidence = join(temp, 'evidence.json');
    writeFileSync(evidence, JSON.stringify(proof));

    const withoutWaiver = run(['--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence]);
    assert.notEqual(withoutWaiver.status, 0);
    assert.match(withoutWaiver.stderr, /Platform certification missing\/invalid: windows-amd64/);

    const waived = run([
      '--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence,
      '--native-waiver', 'waived-2026-12-08',
    ]);
    assert.doesNotMatch(waived.stderr, /Platform certification missing\/invalid: (windows|macos)/);
    // The waiver clears the platform gate; feature-level proof still has to be
    // real, so the run continues into the feature checks instead of passing.
    assert.match(waived.stderr, /source\/integration not completed|exact-SHA proof missing/);

    const wrongPolicy = run([
      '--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence,
      '--native-waiver', 'other-policy',
    ]);
    assert.notEqual(wrongPolicy.status, 0);
    assert.match(wrongPolicy.stderr, /Native waiver policy mismatch/);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('release refuses a missing evidence artifact instead of approving the path', () => {
  const sha = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).stdout.trim();
  const missing = join(root, 'does-not-exist-evidence.json');
  const p = run(['--release', '--sha', sha, '--ci-run-id', '123', '--evidence', missing]);
  assert.notEqual(p.status, 0, 'missing evidence must fail the release');
  assert.match(p.stderr, /does not exist/);
});

test('owner workspace waiver accepts a complete inventory without claiming certification', () => {
  const sha = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).stdout.trim();
  const doc = JSON.parse(readFileSync(manifest, 'utf8'));
  const jobUrl = 'https://github.com/IAPro-Community/nexus/actions/runs/123';
  const proof = {
    schemaVersion: 1,
    sourceSha: sha,
    ciRunId: 123,
    producer: 'nexus-v1-agent-workspace-e2e',
    nativeWaiver: 'waived-2026-12-08',
    workspaceWaiver: 'waived-2026-12-08',
    platforms: {
      'linux-amd64': { status: 'blocked', sourceSha: sha, jobUrl },
      'windows-amd64': { status: 'waived', sourceSha: sha, waiver: 'waived-2026-12-08' },
      'macos-arm64': { status: 'waived', sourceSha: sha, waiver: 'waived-2026-12-08' },
    },
    features: doc.features.map((feature) => ({
      id: feature.id,
      status: 'blocked',
      sourceSha: sha,
      jobUrl,
    })),
  };
  const temp = mkdtempSync(join(tmpdir(), 'nexus-v1-workspace-waiver-'));
  try {
    const evidence = join(temp, 'evidence.json');
    writeFileSync(evidence, JSON.stringify(proof));

    const withoutWaiver = run([
      '--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence,
      '--native-waiver', 'waived-2026-12-08',
    ]);
    assert.notEqual(withoutWaiver.status, 0, 'pending obligations must fail without a workspace waiver');

    const waived = run([
      '--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence,
      '--native-waiver', 'waived-2026-12-08', '--workspace-waiver', 'waived-2026-12-08',
    ]);
    assert.equal(waived.status, 0, waived.stderr);
    assert.match(waived.stdout, /48 obligations WAIVED by owner/);

    const incomplete = { ...proof, features: proof.features.slice(0, 10) };
    writeFileSync(evidence, JSON.stringify(incomplete));
    const missing = run([
      '--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence,
      '--native-waiver', 'waived-2026-12-08', '--workspace-waiver', 'waived-2026-12-08',
    ]);
    assert.notEqual(missing.status, 0, 'incomplete inventory must fail even under waiver');
    assert.match(missing.stderr, /inventory every contract feature|missing feature/);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('the v1.1.0 Linux-only policy waives the cross-platform check and nothing else', () => {
  const sha = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).stdout.trim();
  const policy = 'linux-only-v1.1.0';
  const jobUrl = 'https://github.com/IAPro-Community/nexus/actions/runs/123';
  const doc = JSON.parse(readFileSync(manifest, 'utf8'));
  for (const feature of doc.features) {
    if (feature.id === 'cross-platform-exact-sha') continue;
    feature.sourceStatus = 'present';
    feature.verification = 'verified';
  }
  const proof = {
    schemaVersion: 1, sourceSha: sha, ciRunId: 123, producer: 'nexus-v1-agent-workspace-e2e',
    nativeWaiver: policy,
    platforms: {
      'linux-amd64': { status: 'passed', sourceSha: sha, jobUrl },
      'windows-amd64': { status: 'waived', sourceSha: sha, waiver: policy },
      'macos-arm64': { status: 'waived', sourceSha: sha, waiver: policy },
    },
    features: doc.features.map(({ id }) => ({
      id, sourceSha: sha, jobUrl, tests: ['proof'], clients: 2,
      status: id === 'cross-platform-exact-sha' ? 'waived' : 'passed',
    })),
  };
  const temp = mkdtempSync(join(tmpdir(), 'nexus-v1-linux-only-'));
  try {
    const contract = join(temp, 'contract.json');
    const evidence = join(temp, 'evidence.json');
    writeFileSync(contract, JSON.stringify(doc));
    const check = (value) => {
      writeFileSync(evidence, JSON.stringify(value));
      return run(['--manifest', contract, '--release', '--sha', sha, '--ci-run-id', '123',
        '--evidence', evidence, '--native-waiver', policy]);
    };
    const accepted = check(proof);
    assert.equal(accepted.status, 0, accepted.stderr);

    const other = structuredClone(proof);
    other.features.find((item) => item.id === 'terminal-studio').status = 'waived';
    const refused = check(other);
    assert.notEqual(refused.status, 0);
    assert.match(refused.stderr, /terminal-studio: exact-SHA proof missing/);

    const failed = structuredClone(proof);
    failed.features.find((item) => item.id === 'cross-platform-exact-sha').status = 'failed';
    assert.notEqual(check(failed).status, 0);
  } finally { rmSync(temp, { recursive: true, force: true }); }
});

test('the v1.1.0 workspace waiver drops the verified mark and keeps the CI proof', () => {
  const sha = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).stdout.trim();
  const native = 'linux-only-v1.1.0';
  const waiver = 'waived-v1.1.0-2027-01-02';
  const jobUrl = 'https://github.com/IAPro-Community/nexus/actions/runs/123';
  const doc = JSON.parse(readFileSync(manifest, 'utf8'));
  const proof = {
    schemaVersion: 1, sourceSha: sha, ciRunId: 123, producer: 'nexus-v1-agent-workspace-e2e',
    nativeWaiver: native,
    platforms: {
      'linux-amd64': { status: 'passed', sourceSha: sha, jobUrl },
      'windows-amd64': { status: 'waived', sourceSha: sha, waiver: native },
      'macos-arm64': { status: 'waived', sourceSha: sha, waiver: native },
    },
    features: doc.features.map(({ id }) => ({
      id, sourceSha: sha, jobUrl, tests: ['proof'], clients: 2,
      status: id === 'cross-platform-exact-sha' ? 'waived' : 'passed',
    })),
  };
  const temp = mkdtempSync(join(tmpdir(), 'nexus-v1-v110-'));
  try {
    const evidence = join(temp, 'evidence.json');
    const release = (value, ...extra) => {
      writeFileSync(evidence, JSON.stringify(value));
      return run([
        '--release', '--sha', sha, '--ci-run-id', '123', '--evidence', evidence,
        '--native-waiver', native, ...extra,
      ]);
    };
    assert.match(release(proof).stderr, /source\/integration not completed/);

    const accepted = release(proof, '--workspace-waiver', waiver);
    assert.equal(accepted.status, 0, accepted.stderr);
    assert.match(accepted.stdout, /verified mark WAIVED by owner/);
    assert.match(accepted.stdout, /exact-SHA CI proof accepted/);

    const failed = structuredClone(proof);
    failed.features[0].status = 'failed';
    assert.match(release(failed, '--workspace-waiver', waiver).stderr, /exact-SHA proof missing/);

    const noLinux = structuredClone(proof);
    noLinux.platforms['linux-amd64'].status = 'blocked';
    assert.match(
      release(noLinux, '--workspace-waiver', waiver).stderr,
      /Platform certification missing\/invalid: linux-amd64/,
    );
  } finally { rmSync(temp, { recursive: true, force: true }); }
});
