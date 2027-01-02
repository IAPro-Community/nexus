import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { execFileSync, spawnSync } from 'node:child_process';
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { after, test } from 'node:test';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const verifier = path.join(root, 'scripts/verify-nex-release-readiness.mjs');
const gateIds = [
  'master_source',
  'site_hero',
  'hud_compact',
  'behavior_8',
  'operational_5',
  'interaction_safety',
  'hud_integration',
  'site_integration',
  'runtime_qa',
  'site_qa',
  'owner_visual_approval',
];
const fixtures = [];

function fixture({
  status,
  waivedGate = '',
  blockedGate = '',
  releaseTarget = 'v1.0.2',
  waiverRecord = false,
  publicSite,
}) {
  const repo = mkdtempSync(path.join(tmpdir(), 'nexus-nex-readiness-'));
  fixtures.push(repo);
  mkdirSync(path.join(repo, 'scripts'), { recursive: true });
  mkdirSync(path.join(repo, 'docs/design/nex/approval-records'), { recursive: true });
  copyFileSync(verifier, path.join(repo, 'scripts/verify-nex-release-readiness.mjs'));
  writeFileSync(path.join(repo, 'docs/design/nex/COMPANION_2D_CLIPPY_LITE.md'), '# Contract\n');
  writeFileSync(
    path.join(repo, 'docs/design/nex/approval-records/NEX-TEST.md'),
    '# Owner approval fixture\n',
  );

  if (waiverRecord) {
    mkdirSync(path.join(repo, 'docs/release-approvals'), { recursive: true });
    writeFileSync(
      path.join(repo, 'docs/release-approvals/WAIVERS-V1.1.0-20270102.md'),
      '# Owner decision fixture\n',
    );
  }

  execFileSync('git', ['init', '-q'], { cwd: repo });
  execFileSync('git', ['config', 'user.name', 'Nexus test'], { cwd: repo });
  execFileSync('git', ['config', 'user.email', 'nexus-test@example.invalid'], { cwd: repo });
  execFileSync('git', ['add', '-A'], { cwd: repo });
  execFileSync('git', ['commit', '-qm', 'fixture'], { cwd: repo });
  const sha = execFileSync('git', ['rev-parse', 'HEAD'], { cwd: repo, encoding: 'utf8' }).trim();
  const sourceArchiveSha = createHash('sha256')
    .update(execFileSync('git', ['archive', '--format=tar', sha], { cwd: repo }))
    .digest('hex');

  const manifest = {
    schema_version: '1.1',
    scope_contract: 'docs/design/nex/COMPANION_2D_CLIPPY_LITE.md',
    scope_version: 'companion-2d-mvp-2026-11-01',
    deferred_features: [{ id: 'turnaround_360', status: 'DEFERRED_FUTURE_NOT_A_RELEASE_GATE' }],
    publication_policy: 'ATOMIC_HUD_AND_SITE',
    status,
    release_target: releaseTarget,
    public_site_allowed: publicSite ?? status === 'READY',
    replace_hud_allowed: status === 'READY',
    reference_commit: sha,
    release_artifact_sha256: sourceArchiveSha,
    approval: { approved_by: 'Nexus test owner', approved_at: '2026-12-25', approved_commit: sha },
    requirements: gateIds.map((id) => ({
      id,
      title: id,
      contract: 'docs/design/nex/COMPANION_2D_CLIPPY_LITE.md',
      status: id === blockedGate ? 'BLOCKED' : id === waivedGate ? 'WAIVED_BY_OWNER' : 'PASSED',
      evidence: [
        id === waivedGate
          ? 'Owner waiver docs/design/nex/approval-records/NEX-TEST.md'
          : `Fixture evidence for ${id}`,
      ],
    })),
  };
  writeFileSync(
    path.join(repo, 'docs/design/nex/RELEASE_READINESS.json'),
    `${JSON.stringify(manifest, null, 2)}\n`,
  );
  return repo;
}

function run(repo, ...args) {
  return spawnSync(
    process.execPath,
    [path.join(repo, 'scripts/verify-nex-release-readiness.mjs'), ...args],
    {
      cwd: repo,
      encoding: 'utf8',
    },
  );
}

after(() => {
  for (const repo of fixtures) rmSync(repo, { recursive: true, force: true });
});

test('READY requires all 11 gates PASSED and exact-SHA owner approval', () => {
  const repo = fixture({ status: 'READY' });
  const result = run(repo, '--require-ready');

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /11 PASSED \/ 11 gates/);
});

test('READY rejects a source archive digest that does not match reference_commit', () => {
  const repo = fixture({ status: 'READY' });
  const manifestPath = path.join(repo, 'docs/design/nex/RELEASE_READINESS.json');
  const manifest = JSON.parse(readFileSync(manifestPath, 'utf8'));
  manifest.release_artifact_sha256 = '0'.repeat(64);
  writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`);

  const result = run(repo);

  assert.equal(result.status, 1);
  assert.match(result.stderr, /release_artifact_sha256 does not match git archive --format=tar/);
});

test('owner waivers do not satisfy READY', () => {
  const repo = fixture({ status: 'READY', waivedGate: 'site_qa' });
  const result = run(repo);

  assert.equal(result.status, 1);
  assert.match(result.stderr, /owner waivers do not substitute for evidence/);
});

test('BLOCKED can retain historical waivers but cannot pass the release gate', () => {
  const repo = fixture({ status: 'BLOCKED', waivedGate: 'site_qa' });
  const consistent = run(repo);
  const required = run(repo, '--require-ready');

  assert.equal(consistent.status, 0, consistent.stderr);
  assert.match(consistent.stdout, /BLOCKED \(10 PASSED \+ 1 WAIVED_BY_OWNER \/ 11 gates\)/);
  assert.equal(required.status, 1);
  assert.match(required.stderr, /NEX full HUD \+ Site release is BLOCKED/);
});

const v110 = {
  status: 'READY',
  waivedGate: 'site_qa',
  releaseTarget: 'v1.1.0',
  waiverRecord: true,
  publicSite: false,
};

test('v1.1.0 takes owner waivers with its decision record and keeps the site closed', () => {
  const result = run(fixture(v110), '--require-ready');

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /10 PASSED \+ 1 WAIVED_BY_OWNER \/ 11 gates/);
});

test('the v1.1.0 exception does not reach anything else', () => {
  const cases = {
    'without the decision record': { waiverRecord: false },
    'another version': { releaseTarget: 'v1.1.1' },
    'public site opened': { publicSite: true },
    'a gate that nobody waived': { blockedGate: 'runtime_qa' },
  };
  for (const [name, change] of Object.entries(cases)) {
    const result = run(fixture({ ...v110, ...change }), '--require-ready');
    assert.equal(result.status, 1, name);
  }
});
