import assert from 'node:assert/strict';
import test from 'node:test';
import { scopeCssModule } from './css-module-scope.mjs';

test('scopes CSS classes without rewriting asset URLs or declaration values', () => {
  const source = `.sprite, .root[data-mode='working'] .sprite:hover {
  background-image: url('/images/workspace-grid.svg');
  opacity: 0.5;
  content: '.literal';
}`;
  const result = scopeCssModule(source, 'src/components/Example.module.scss');

  assert.match(result.css, /\.sprite_[a-f0-9]{6}/);
  assert.match(result.css, /\.root_[a-f0-9]{6}\[data-mode='working'\]/);
  assert.match(result.css, /url\('\/images\/workspace-grid\.svg'\)/);
  assert.match(result.css, /opacity: 0\.5;/);
  assert.match(result.css, /content: '\.literal';/);
  assert.equal(Object.hasOwn(result.classMap, 'svg'), false);
  assert.equal(Object.hasOwn(result.classMap, 'literal'), false);
});

test('unwraps :global() without hashing global classes or leaking :global into output', () => {
  const source = `
:global(:root[data-finish='flat']) .shell::before { background: none; }
.form :global(.nx-button) { width: 100%; }
.observationRow > :global(.nx-icon-button) { margin-left: auto; }
.compactToolbar :global(.nx-agent-terminal__controls) > .followBtn { width: 24px; }
.compactToolbar :global(.nx-agent-terminal__controls > button),
.compactToolbar :global(.nx-agent-terminal__ask-btn) { min-height: 24px; }
.card :global(.nx-settings-card__title) > svg { flex-shrink: 0; }
:global(.alpha, .beta) .item { color: red; }
`;
  const result = scopeCssModule(source, 'src/components/GlobalExample.module.scss');

  assert.doesNotMatch(result.css, /:global\(/);
  assert.match(result.css, /:root\[data-finish='flat'\] \.shell_[a-f0-9]{6}::before/);
  assert.match(result.css, /\.form_[a-f0-9]{6} \.nx-button\b/);
  assert.match(result.css, /\.observationRow_[a-f0-9]{6} > \.nx-icon-button\b/);
  assert.match(
    result.css,
    /\.compactToolbar_[a-f0-9]{6} \.nx-agent-terminal__controls > \.followBtn_[a-f0-9]{6}/,
  );
  assert.match(result.css, /\.compactToolbar_[a-f0-9]{6} \.nx-agent-terminal__controls > button/);
  assert.match(result.css, /\.compactToolbar_[a-f0-9]{6} \.nx-agent-terminal__ask-btn\b/);
  assert.match(result.css, /\.card_[a-f0-9]{6} \.nx-settings-card__title > svg/);
  assert.match(result.css, /\.alpha \.item_[a-f0-9]{6}, \.beta \.item_[a-f0-9]{6}/);

  for (const globalName of [
    'nx-button',
    'nx-icon-button',
    'nx-agent-terminal__controls',
    'nx-agent-terminal__ask-btn',
    'nx-settings-card__title',
    'alpha',
    'beta',
  ]) {
    assert.equal(Object.hasOwn(result.classMap, globalName), false, `should not map ${globalName}`);
  }
  for (const localName of [
    'shell',
    'form',
    'observationRow',
    'compactToolbar',
    'followBtn',
    'card',
    'item',
  ]) {
    assert.equal(Object.hasOwn(result.classMap, localName), true, `should map ${localName}`);
  }
});

test('HUD module selectors stay compact, stable and isolated from global classes', () => {
  const scope = (css, name = 'Tab') => scopeCssModule(css, 'src/nex-v2/' + name + '.module.scss');
  const { css, classMap } = scope('.attentionHeader :global(.visible) .attentionHeader:hover{}');
  assert.match(classMap.attentionHeader, /^n[\w-]{8}$/);
  assert.equal(
    css,
    '.' + classMap.attentionHeader + ' .visible .' + classMap.attentionHeader + ':hover{}',
  );
  assert.equal(
    classMap.attentionHeader,
    scope('.other{} .attentionHeader{}').classMap.attentionHeader,
  );
  assert.notEqual(
    classMap.attentionHeader,
    scope('.attentionHeader{}', 'Other').classMap.attentionHeader,
  );
});
