#!/usr/bin/env node
// Fast consistency checks for documentation tied to source manifests.
import { readFileSync } from 'node:fs';
import process from 'node:process';
const read = (p) => readFileSync(p, 'utf8');
const go = read('go.mod');
const web = JSON.parse(read('web/package.json'));
const notices = read('docs/legal/THIRD_PARTY_NOTICES.md');
const platform = read('docs/operations/platform-support.md');
const hud = read('docs/product/hud.md');
const releaseWorkflow = read('.github/workflows/release.yml');
const errors = [];
const wails = go.match(/github\.com\/wailsapp\/wails\/v3\s+(\S+)/);
if (!wails) errors.push('source lacks expected Wails v3 module; re-audit desktop');
else if (!notices.includes('github.com/wailsapp/wails/v3 ' + wails[1])) errors.push('third party notices stale Wails version');
if (/github\.com\/wailsapp\/wails\/v2/.test(notices)) errors.push('legacy Wails v2 in notices');
if (!notices.includes('NÃO AUDITADO COMO NOTICE JURÍDICO FINAL')) errors.push('third party notice must not be claimed as audited');
if (!platform.includes('PENDING_EXACT_SHA') && !platform.includes('PENDING')) errors.push('platform evidence not explicitly pending');
// Match every directly declared Go/Web runtime dependency to the notice table.
const firstRequire = go.split('require (')[1]?.split(')')[0] || '';
for (const line of firstRequire.split('\n')) {
  const parts = line.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 2) {
    const required = '| ' + '`' + parts[0] + '` | ' + '`' + parts[1] + '` |';
    if (!notices.includes(required)) errors.push('Go dependency notice missing: ' + parts[0]);
  }
}
for (const [pkg, version] of Object.entries(web.dependencies || {})) {
  const required = '| ' + '`' + pkg + '` | ' + '`' + version + '` |';
  if (!notices.includes(required)) errors.push('Web dependency notice missing: ' + pkg);
}
const windows = read('.github/workflows/windows-beta10-homologation.yml').match(/go-version:\s*'?([\d.]+)'?/);
if (!windows || !platform.includes('`' + windows[1] + '`')) errors.push('Windows workflow Go version is not documented');
const linux = read('.github/workflows/ci.yml').match(/go-version:\s*'([\d.]+)'/);
if (!linux || !platform.includes('`' + linux[1] + '`')) errors.push('Linux CI Go version is not documented');
const sdk = go.match(/github\.com\/IAPro-Community\/IAPro-SDK\s+(\S+)/);
if (sdk && !notices.includes('| `github.com/IAPro-Community/IAPro-SDK` | `' + sdk[1] + '` |')) errors.push('IAPro-SDK pin missing from third party notices');
if (sdk && !notices.includes('revisão `aa2c954657a2853a3ca7cfc0c7ff64d29b5c9f18`')) errors.push('IAPro-SDK license/NOTICE evidence missing');
if (!hud.includes('release/v1.0.0')) errors.push('HUD doc must reference canonical release branch');
if (!releaseWorkflow.includes('native_policy=all')) {
  errors.push('consumer release must require exact-SHA Windows and macOS certification');
}
for (const artifact of ['windows_amd64_nsis', 'darwin_arm64_pkg']) {
  if (!releaseWorkflow.includes(`'${artifact}'`)) {
    errors.push('consumer release manifest must require installer artifact: ' + artifact);
  }
}
if (releaseWorkflow.includes('NEXUS_NATIVE_CERT_POLICY')) {
  errors.push('consumer release must not accept a Linux-only native certification waiver');
}
if (web.version !== read('VERSION').trim()) errors.push('Web/source VERSION mismatch');
if (read('README.md').includes('O repositório continua privado')) errors.push('README has stale repository visibility claim');
// The distribution record and source VERSION can diverge. Check each independently.
const record = read('docs/release-status.md').split('## Contrato de release')[0];
const releaseURL = record.match(/https:\/\/github\.com\/IAPro-Community\/nexus\/releases\/tag\/v[\d.]+/)?.[0];
const sourceSHA = record.match(/commit `([0-9a-f]{40})`/)?.[1];
const toolchain = go.match(/^toolchain go([\d.]+)$/m)?.[1];
const obligations = record.match(/Agent Workspace v1 \((\d+) obrigações\)/)?.[1];
if (!releaseURL || !sourceSHA || !toolchain || !obligations) errors.push('missing published release or toolchain metadata');
const entryPoints = [
  'README.md', 'README.en.md', 'README.es.md', 'BUILD.md', 'docs/quick-start.md',
  'docs/getting-started/installation.md', 'docs/operations/platform-support.md',
];
for (const file of entryPoints) {
  const text = read(file);
  for (const field of [releaseURL, sourceSHA?.slice(0, 8), 'Linux amd64', 'waiver', obligations, 'Agent Workspace v1', 'Go ' + toolchain]) {
    if (field && !text.includes(field)) errors.push(file + ' lacks release context: ' + field);
  }
  if (file !== 'docs/operations/platform-support.md' &&
      !text.includes('git clone --branch release/v1.0.0 https://github.com/IAPro-Community/nexus.git')) {
    errors.push(file + ' must select the development branch explicitly');
  }
}
const install = read('docs/getting-started/installation.md');
const assets = [...record.matchAll(/\| `(nexus[^`]+)` \| `[a-f0-9]{64}`/g)];
if (!assets.length) errors.push('published digest table missing');
for (const [, asset] of assets) {
  if (!install.includes(asset)) errors.push('installation guide lacks published artifact: ' + asset);
}
if (errors.length) { errors.forEach((e) => console.error('release docs: ' + e)); process.exitCode = 1; }
else console.log('release source/documentation manifest checks passed');
