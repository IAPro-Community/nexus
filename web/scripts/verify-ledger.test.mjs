import { test } from 'node:test';
import assert from 'node:assert/strict';
import { frontendGateBlock, updateVerifyLedger } from './verify-ledger.mjs';

const ledger = (gate, tail) =>
  [
    '# Ledger',
    '',
    '## Entrada antes',
    '',
    '- um',
    '',
    '<!-- frontend-verify:latest -->',
    '## Frontend gate — ' + gate,
    '',
    'Verdict: **PASS**. antigo.',
    '',
    tail,
    '',
  ].join('\n');

test('keeps ledger entries that follow the frontend gate block', () => {
  const tail = '## Entrada depois\n\n- dois';
  const out = updateVerifyLedger(ledger('2026-12-20T00:00:00Z', tail), frontendGateBlock('2026-12-21T17:00:00Z', 'PASS'));

  assert.match(out, /## Frontend gate — 2026-12-21T17:00:00Z/);
  assert.doesNotMatch(out, /2026-12-20T00:00:00Z/);
  assert.match(out, /## Entrada antes/);
  assert.match(out, /## Entrada depois\n\n- dois/);
  assert.ok(out.endsWith('\n'), 'ledger must end with a newline');
});

test('is idempotent when run twice with the same stamp', () => {
  const block = frontendGateBlock('2026-12-21T17:00:00Z', 'PASS');
  const once = updateVerifyLedger(ledger('2026-12-20T00:00:00Z', '## Depois\n\n- x'), block);
  const twice = updateVerifyLedger(once, block);
  assert.equal(twice, once);
});

test('appends the block when the marker is absent', () => {
  const text = '# Ledger\n\n## Entrada\n\n- um\n';
  const out = updateVerifyLedger(text, frontendGateBlock('2026-12-21T17:00:00Z', 'FAIL'));

  assert.match(out, /## Entrada\n\n- um/);
  assert.match(out, /Verdict: \*\*FAIL\*\*/);
  assert.equal(out.split('frontend-verify:latest').length - 1, 1);
});

test('does not swallow a following section that starts with the same heading', () => {
  const tail = '## Frontend gate — notas manuais\n\n- manter';
  const out = updateVerifyLedger(ledger('2026-12-20T00:00:00Z', tail), frontendGateBlock('2026-12-21T17:00:00Z', 'PASS'));

  assert.match(out, /## Frontend gate — notas manuais\n\n- manter/);
});