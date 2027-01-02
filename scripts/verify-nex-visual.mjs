#!/usr/bin/env node
import { createHash } from 'node:crypto';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const local = (path) => resolve(root, path);
const read = (path) => readFileSync(local(path), 'utf8');
const failures = [];
const check = (pass, message) => { if (!pass) failures.push(message); };
const manifest = JSON.parse(read('docs/design/NEX_VISUAL_MANIFEST.json'));
const contract = read(manifest.source_of_truth.normative_contract);
const sha256 = (path) => createHash('sha256').update(readFileSync(local(path))).digest('hex');

check(manifest.identity.status === 'OFFICIAL_VISUAL_DIRECTION', 'visual identity is not approved');
check(manifest.identity.default_view === 'FRONT', 'NEX standard pose must be FRONT');
for (const [field, count] of [
  ['vertical_fin_count', 2],
  ['ear_coupling_count', 2],
  ['orbital_module_count', 4],
  ['reactor_core_count', 1],
]) check(manifest.anatomy[field] === count, `invalid anatomical count: ${field}`);

// The states Nex may show are the ones the brain implements, nothing more.
const moodUnion = read(manifest.source_of_truth.runtime_mood_type)
  .match(/export type NexOperationalMood\s*=\s*([^;]+);/);
const runtimeMoods = [...(moodUnion?.[1] ?? '').matchAll(/'([^']+)'/g)].map((match) => match[1]);
const sorted = (list) => [...new Set(list ?? [])].sort().join('|');
check(runtimeMoods.length === 5, 'the brain no longer declares the five observed states');
check(sorted(runtimeMoods) === sorted(manifest.source_of_truth.runtime_states),
  'runtime states differ from the manifest');
check(sorted(runtimeMoods) === sorted(manifest.operational_policy.only_bind_implemented_moods),
  'runtime states differ from the binding policy');
// The auxiliary expression sheet predates the desktop companion and names
// `attention` by its old label.
const manifestMoods = runtimeMoods.map((mood) => (mood === 'attention' ? 'warning' : mood));

const animation = manifest.animation;
check(animation.implementation === 'PRERENDERED_3D_POSES',
  'NEX animation implementation changed without visual review');
check(existsSync(local(animation.approval_record)), 'approval record of the art is missing');
for (const [file, hash] of [
  [animation.atlas.file, animation.atlas.sha256],
  [animation.atlas.map, animation.atlas.map_sha256],
]) {
  check(existsSync(local(file)), `approved art is missing: ${file}`);
  if (existsSync(local(file))) check(sha256(file) === hash, `approved art SHA-256 mismatch: ${file}`);
}
const lock = JSON.parse(read('docs/design/nex/identity-lock.json'));
check(lock.proposed_lock_version === animation.identity_lock, 'manifest and identity lock differ');
for (const file of [animation.atlas.file, animation.atlas.map]) {
  const locked = lock.locked_assets.find((asset) => asset.file === file);
  check(locked && locked.sha256 === sha256(file), `identity lock does not cover ${file}`);
}

const atlas = JSON.parse(read(animation.atlas.map));
check(atlas.id === animation.identity_lock, 'atlas belongs to another identity');
check(atlas.module.places.length === 4, 'the atlas must place exactly four modules');
check(atlas.head.poses.every((pose) => pose.fins.length === 2), 'every head pose needs two fins');

const faces = read(animation.faces);
const faceList = faces.match(/export const NEX_FACES = \[([\s\S]*?)\]/)?.[1] ?? '';
check((faceList.match(/'[a-z]+'/g) ?? []).length === animation.face_count,
  'the number of expressions differs from the manifest');
const painter = read(animation.painter);
check(painter.includes('NexFacePainter') && painter.includes('atlas.module.places'),
  'the painter no longer draws the approved face and modules');
const component = read(animation.component);
check(component.includes('(prefers-reduced-motion: reduce)'), 'reduced motion is not respected');
check(component.includes("shownMood !== 'offline'"), 'offline must stand still');
check(component.includes('data-nex-expression') && component.includes('data-nex-motion'),
  'the component does not expose face and motion for tests');
// A finished turn is noticed, never celebrated as a success.
check(/turn_finished: 'finish'/.test(read(animation.facts)), 'a finished turn must not look like success');
const animationDocument = read(animation.contract);
check(animationDocument.includes('quatro') && animationDocument.includes('offline'),
  'animation contract omits canonical anatomy or idle safety');

const artwork = manifest.references || [];
check(artwork.filter((ref) => ref.status === 'VERSIONED').length >= 3,
  'not enough committed visual reference drawings');
for (const entry of artwork) {
  if (entry.status !== 'VERSIONED') continue;
  check(Boolean(entry.file) && existsSync(local(entry.file || '')),
    `missing versioned reference: ${entry.file}`);
  if (!entry.file?.endsWith('.svg') || !existsSync(local(entry.file))) continue;
  const svg = read(entry.file);
  check(svg.startsWith('<svg') && svg.trimEnd().endsWith('</svg>'),
    `invalid SVG envelope: ${entry.file}`);
  check(svg.includes('data-nex-figure="front"'), `missing frontal figure: ${entry.file}`);
  check(svg.split('<g').length === svg.split('</g>').length,
    `unbalanced SVG graphic groups: ${entry.file}`);
}
const expressions = artwork.find((ref) => ref.id === 'expressions');
if (expressions?.file && existsSync(local(expressions.file))) {
  const svg = read(expressions.file);
  for (const mood of manifestMoods) {
    check(svg.includes(`data-state="${mood}"`),
      `expression sheet lacks the canonical mood ${mood}`);
  }
}

const highFidelity = artwork.find((ref) => ref.id === 'approved_high_fidelity_concept');
check(Boolean(highFidelity), 'approved original concept missing from manifest');
if (highFidelity) {
  check(/^[a-f0-9]{64}$/.test(highFidelity.sha256 || ''),
    'approved original raster needs a real SHA-256');
  check(highFidelity.width > 0 && highFidelity.height > 0,
    'approved original raster dimensions missing');
  check(highFidelity.format === 'PNG', 'approved original must be PNG');
  const target = highFidelity.file || highFidelity.expected_repository_path;
  if (highFidelity.status === 'VERSIONED') {
    check(Boolean(target) && existsSync(local(target || '')),
      'original concept marked VERSIONED but bytes are missing');
    if (target && existsSync(local(target))) {
      const bytes = readFileSync(local(target));
      const digest = createHash('sha256').update(bytes).digest('hex');
      check(digest === highFidelity.sha256, 'approved original SHA-256 mismatch');
      check(bytes.length === highFidelity.bytes, 'approved original byte size mismatch');
      const signature = bytes.subarray(0, 8).toString('hex');
      check(signature === '89504e470d0a1a0a', 'approved original is not a PNG');
      if (bytes.length >= 24) {
        check(bytes.readUInt32BE(16) === highFidelity.width
          && bytes.readUInt32BE(20) === highFidelity.height,
        'approved original dimensions mismatch');
      }
    }
  } else {
    check(highFidelity.status === 'IDENTIFIED_BINARY_NOT_VERSIONED',
      'original concept status is neither versioned nor identified as pending');
    check(highFidelity.file === null, 'missing binary cannot have a committed file path');
    if (highFidelity.expected_repository_path && existsSync(local(highFidelity.expected_repository_path))) {
      check(false, 'original concept exists but manifest still says NOT_VERSIONED');
    }
  }
}
check(contract.includes('assets/nex/nex-character-reference.svg'),
  'contract lacks original frontend anatomy drawing');
check(contract.includes('NEX_VISUAL_MANIFEST.json'), 'contract lacks machine-readable manifest');
check(contract.includes('critical'), 'contract ignores critical attention state');
check(!contract.includes('sandbox:/'), 'contract cannot link ephemeral chat file paths');

if (failures.length) {
  for (const failure of failures) console.error(`FAIL: ${failure}`);
  process.exitCode = 1;
} else {
  console.log('NEX identity: structural parity PASS (visual/native certification remains independent)');
}
