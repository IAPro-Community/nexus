#!/usr/bin/env node
// Nexus V1 contract validator. The default mode checks scope structure only.
// --release consumes external CI evidence for the EXACT candidate SHA.
import { existsSync, readFileSync, realpathSync } from 'node:fs';
import { resolve, sep } from 'node:path';
import { execFileSync } from 'node:child_process';
import process from 'node:process';
import { verifyOfflineReleaseEvidence } from './offline-release-evidence.mjs';
import { verifyAgentWorkspaceAcceptanceDoc } from './agent-workspace-doc-sync.mjs';

const root = resolve(import.meta.dirname, '..');
const expectedGroups = Object.freeze({
  experience: 7, organization: 6, execution: 6, multiagent: 6,
  browser: 6, remote: 6, differentiator: 4, foundation: 7,
});
// Exactly v1.1.0 ships for Linux only by owner decision; see
// docs/release-approvals/LINUX-ONLY-V1.1.0-20261231.md.
const linuxOnlyPolicy = 'linux-only-v1.1.0';
// Exactly v1.1.0 may ship without the contract's "verified" marks; see
// docs/release-approvals/WAIVERS-V1.1.0-20270102.md. The CI proof stays.
const v110Waiver = 'waived-v1.1.0-2027-01-02';
const v110Record = 'docs/release-approvals/WAIVERS-V1.1.0-20270102.md';
const requiredPlatforms = ['linux-amd64', 'windows-amd64', 'macos-arm64'];
const allowedOwners = new Set(['NEXUS', 'MAESTRO', 'INTEGRATION']);
const allowedSourceStatuses = new Set(['present', 'partial', 'missing']);
const failures = [];

function option(name) {
  const at = process.argv.indexOf(name);
  if (at < 0) return null;
  const value = process.argv[at + 1];
  if (!value || value.startsWith('--')) throw new Error('Missing value for ' + name);
  return value;
}

function check(ok, message) { if (!ok) failures.push(message); }
function readJson(file) { return JSON.parse(readFileSync(file, 'utf8')); }
function actionUrl(value) {
  return typeof value === 'string' &&
    /^https:\/\/github\.com\/IAPro-Community\/nexus\/actions\/runs\/[0-9]+(?:\/.*)?$/.test(value);
}

function verifyManifest(doc) {
  check(doc.schemaVersion === 1 && doc.target === '1.0.0', 'Invalid v1 contract schema/target');
  check(doc.branch === 'release/v1.0.0', 'Contract must target canonical release branch');
  check(doc.policy === 'ALL_REQUIRED_FEATURES_VERIFIED_EXACT_SHA', 'Release must be fail-closed');
  const items = Array.isArray(doc.features) ? doc.features : [];
  check(items.length === 48, 'V1 contract must enumerate all 48 requirements');
  const ids = new Set();
  const groups = {};
  for (const f of items) {
    if (!f || typeof f !== 'object') { failures.push('Malformed feature'); continue; }
    check(typeof f.id === 'string' && /^[a-z][a-z0-9-]+$/.test(f.id), 'Invalid feature id');
    check(!ids.has(f.id), 'Duplicated feature: ' + f.id);
    ids.add(f.id);
    groups[f.category] = (groups[f.category] || 0) + 1;
    check(typeof f.name === 'string' && f.name.trim().length >= 6, f.id + ': name');
    check(allowedOwners.has(f.owner), f.id + ': invalid owner');
    check(allowedSourceStatuses.has(f.sourceStatus), f.id + ': invalid source status');
    check(f.releaseRequired === true, f.id + ': cannot drop mandatory scope');
    check(
      Number.isInteger(f.requiredClients) && f.requiredClients >= 1 && f.requiredClients <= 2,
      f.id + ': requiredClients must declare 1 or 2 authenticated clients',
    );
    check(Number.isInteger(f.issue) && f.issue > 0, f.id + ': missing tracked issue');
    check(f.verification === 'pending' || f.verification === 'verified', f.id + ': invalid verification');
    check(Array.isArray(f.acceptance) && f.acceptance.length >= 2 &&
      f.acceptance.every(v => typeof v === 'string' && v.trim().length >= 16),
      f.id + ': acceptance must be specific');
  }
  for (const [group, count] of Object.entries(expectedGroups))
    check(groups[group] === count, 'Missing or duplicated requirements in ' + group);
  for (const group of Object.keys(groups))
    check(Object.hasOwn(expectedGroups, group), 'Unexpected group ' + group);
  return items;
}

function checkExternalProof(doc, features, expectedSha, expectedRunId, filename, waiverPolicy = '', workspaceWaiver = '') {
  check(/^[0-9a-f]{40}$/.test(expectedSha || ''), 'Specify exact 40-character SHA');
  check(/^[1-9][0-9]*$/.test(expectedRunId || ''), 'Specify exact CI run id');
  let actualSha = '';
  try { actualSha = execFileSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).trim(); }
  catch { failures.push('Cannot verify local checkout SHA'); }
  check(actualSha === expectedSha, 'Checkout SHA differs from candidate SHA');
  check(typeof filename === 'string' && filename.length > 0, 'Missing external exact-SHA evidence artifact');
  if (!filename) return;
  if (!existsSync(filename)) {
    // A missing artifact must fail the release: silently returning here turned
    // the verifier into an approval for a path that was never produced.
    failures.push('External exact-SHA evidence artifact does not exist');
    return;
  }
  let realFile = '';
  try { realFile = realpathSync(filename); }
  catch { failures.push('Cannot access evidence artifact'); return; }
  check(!realFile.startsWith(realpathSync(root) + sep), 'Evidence must be external CI artifact, not source-controlled fixture');
  let proof;
  try { proof = readJson(realFile); }
  catch { failures.push('Invalid CI evidence JSON'); return; }
  check(proof.schemaVersion === 1 && proof.sourceSha === expectedSha, 'Evidence SHA/schema mismatch');
  check(String(proof.ciRunId) === expectedRunId, 'Evidence is not from selected exact-SHA CI run');
  check(proof.producer === 'nexus-v1-agent-workspace-e2e', 'Evidence producer missing');
  const platformMap = proof.platforms || {};
  const onlyMarks = workspaceWaiver === v110Waiver;
  if (onlyMarks) {
    check(waiverPolicy === linuxOnlyPolicy && existsSync(resolve(root, v110Record)) &&
      readFileSync(resolve(root, 'VERSION'), 'utf8').trim() === '1.1.0',
      'The v1.1.0 workspace waiver needs version 1.1.0, the Linux-only policy and the owner record');
    workspaceWaiver = '';
  }
  const waived = new Set();
  for (const platform of requiredPlatforms) {
    const item = platformMap[platform] || {};
    // A platform is accepted without local certification only when the
    // evidence names it waived by the exact repository policy and the caller
    // asked for that policy explicitly. Everything else stays a hard failure.
    if (waiverPolicy && item.status === 'waived' && item.waiver === waiverPolicy) {
      waived.add(platform);
      continue;
    }
    if (workspaceWaiver) {
      // Structural only: an explicit owner waiver covers the certification,
      // but a reported failure or a foreign SHA still blocks.
      check(item.status !== 'failed', 'Platform evidence reports failure: ' + platform);
      check(item.sourceSha === expectedSha, 'Platform evidence SHA mismatch: ' + platform);
      continue;
    }
    check(item.status === 'passed' && item.sourceSha === expectedSha && actionUrl(item.jobUrl),
      'Platform certification missing/invalid: ' + platform);
    if (item.status === 'passed' && item.jobUrl) {
      check(item.jobUrl.endsWith('/actions/runs/' + expectedRunId),
        'Platform ' + platform + ' evidence does not come from the selected CI run');
    }
  }
  if (waiverPolicy) {
    check(['waived-2026-12-08', linuxOnlyPolicy].includes(waiverPolicy), 'Unknown native waiver policy');
    check(proof.nativeWaiver === waiverPolicy, 'Native waiver policy mismatch in evidence');
    check(waived.size < requiredPlatforms.length, 'At least one platform must remain certified');
    check(!waived.has('linux-amd64'), 'The Linux platform can never be waived');
    check(waived.size === 2 && waived.has('windows-amd64') && waived.has('macos-arm64'),
      'The native waiver covers exactly Windows and macOS');
    for (const platform of waived) {
      const item = platformMap[platform] || {};
      check(item.sourceSha === expectedSha, 'Waived platform SHA mismatch: ' + platform);
    }
  }
  if (workspaceWaiver) {
    check(workspaceWaiver === 'waived-2026-12-08', 'Unknown Agent Workspace waiver policy');
    check(proof.workspaceWaiver === workspaceWaiver, 'Workspace waiver policy mismatch in evidence');
    const inventory = Array.isArray(proof.features) ? proof.features : [];
    const ids = new Set(inventory.map((item) => item && item.id).filter(Boolean));
    check(ids.size === features.length, 'Waived workspace evidence must inventory every contract feature');
    for (const feature of features) {
      check(ids.has(feature.id), 'Waived workspace evidence missing feature: ' + feature.id);
    }
    // The owner waiver replaces certification; the inventory above proves the
    // evidence is real and complete, not that every obligation was verified.
    return;
  }
  const records = Array.isArray(proof.features) ? proof.features : [];
  check(records.length === features.length, 'Incomplete feature evidence inventory');
  const seen = new Set();
  const byId = new Map();
  for (const item of records) {
    if (!item || typeof item.id !== 'string') { failures.push('Malformed proof feature'); continue; }
    check(!seen.has(item.id), 'Duplicated proof: ' + item.id);
    seen.add(item.id); byId.set(item.id, item);
  }
  for (const f of features) {
    const item = byId.get(f.id) || {};
    if (waiverPolicy === linuxOnlyPolicy && f.id === 'cross-platform-exact-sha') {
      check(item.status === 'waived' && item.sourceSha === expectedSha, f.id + ': waiver not declared in evidence');
      continue;
    }
    if (!onlyMarks) {
      check(f.sourceStatus === 'present' && f.verification === 'verified', f.id + ': source/integration not completed');
    }
    check(item.status === 'passed' && item.sourceSha === expectedSha, f.id + ': exact-SHA proof missing');
    check(actionUrl(item.jobUrl) && Array.isArray(item.tests) && item.tests.length > 0, f.id + ': test provenance missing');
    if (f.requiredClients >= 2)
      check(Number.isInteger(item.clients) && item.clients >= f.requiredClients, f.id + ': two-client proof missing');
  }
}

function checkOfflineProof(features, expectedSha, maestroSha, filename) {
  check(/^[0-9a-f]{40}$/.test(expectedSha || ''), 'Offline proof requires exact Nexus SHA');
  check(/^[0-9a-f]{40}$/.test(maestroSha || ''), 'Offline proof requires exact Maestro SHA');
  let actualSha = '';
  try { actualSha = execFileSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).trim(); }
  catch { failures.push('Cannot determine the tested Nexus checkout SHA'); }
  check(actualSha === expectedSha, 'Local Nexus checkout differs from signed candidate SHA');
  if (!filename || !existsSync(filename)) {
    failures.push('External offline evidence bundle missing');
    return;
  }
  const realFile = realpathSync(filename);
  check(!realFile.startsWith(realpathSync(root) + sep),
    'Offline evidence must be outside the source checkout');
  for (const feature of features) {
    check(feature.sourceStatus === 'present' && feature.verification === 'verified',
      feature.id + ': release scope not certified');
  }
  try {
    verifyOfflineReleaseEvidence({
      evidenceFile: realFile,
      trustFile: resolve(root, 'docs/reference/release-reviewers.json'),
      sourceSha: expectedSha, maestroSha,
      featureIds: features.map((feature) => feature.id),
      twoClientIds: features.filter((feature) => feature.requiredClients >= 2).map((feature) => feature.id),
    });
  } catch (error) {
    failures.push('Offline signed evidence rejected: ' + (error?.message || error));
  }
}

try {
  const externalManifest = option('--manifest');
  const file = externalManifest || resolve(root, 'docs/reference/agent-workspace-v1.json');
  const contract = readJson(file);
  const features = verifyManifest(contract);
  if (!externalManifest) {
    const acceptanceDoc = readFileSync(resolve(root, 'docs/product/agent-workspace-v1-acceptance.md'), 'utf8');
    for (const issue of verifyAgentWorkspaceAcceptanceDoc(features, acceptanceDoc))
      failures.push('Acceptance documentation drift: ' + issue);
  }
  if (process.argv.includes('--offline') && !process.argv.includes('--release')) {
    failures.push('--offline requires --release');
  }
  if (process.argv.includes('--release')) {
    if (process.argv.includes('--offline')) {
      checkOfflineProof(features, option('--sha'), option('--maestro-sha'), option('--evidence'));
    } else {
      checkExternalProof(contract, features, option('--sha'), option('--ci-run-id'), option('--evidence'), option('--native-waiver') || '', option('--workspace-waiver') || '');
    }
  }
} catch (error) { failures.push(String(error.message || error)); }
if (failures.length) {
  for (const issue of failures) console.error('v1 workspace: ' + issue);
  process.exitCode = 1;
} else {
  if (process.argv.includes('--release') && !process.argv.includes('--offline') && option('--workspace-waiver') === v110Waiver) {
    console.log('Nexus V1 Agent Workspace contract: exact-SHA CI proof accepted; the contract\'s verified mark WAIVED by owner under ' +
      v110Waiver + ' (' + v110Record + ')');
  } else if (process.argv.includes('--release') && !process.argv.includes('--offline') && option('--workspace-waiver')) {
    console.log('Nexus V1 Agent Workspace contract verified (scope ' +
      Object.values(expectedGroups).reduce((a, b) => a + b, 0) +
      ', exact-SHA evidence accepted, 48 obligations WAIVED by owner under ' + option('--workspace-waiver') +
      '; inventory preserved, certification not claimed)');
  } else if (process.argv.includes('--release') && !process.argv.includes('--offline') && option('--native-waiver')) {
    console.log('Nexus V1 Agent Workspace contract verified (scope ' +
      Object.values(expectedGroups).reduce((a, b) => a + b, 0) +
      ', exact-SHA evidence accepted, native waiver ' + option('--native-waiver') + ')');
  } else {
    console.log('Nexus V1 Agent Workspace contract verified (scope ' +
      Object.values(expectedGroups).reduce((a, b) => a + b, 0) +
      (process.argv.includes('--release') ? ', exact-SHA evidence accepted)' : ', certification still pending)'));
  }
}
