// @vitest-environment node
import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import ts from 'typescript';
import { describe, expect, it } from 'vitest';

const SRC = path.resolve(__dirname, '..');
const ATTRIBUTES = new Set(['aria-label', 'title', 'placeholder', 'alt', 'label']);
/** Not rendered by the product: dead components and the synthetic capture demo. */
const SKIPPED = new Set([
  'app/NexusDemoApp.tsx',
  'components/GlobalAttentionRadar.tsx',
  'components/TerminalView.tsx',
]);
/** Brands, key names, commands and field names read the same in every language. */
const SAME_EVERYWHERE = new Set([
  'Nexus',
  'Manager',
  'Maestro',
  'Ctrl',
  'Enter',
  'IAPro Nexus',
  'IAPro Nexus Logo',
  'Cloudflare Account ID',
  'nexus doctor',
  'nexus tunnel seal-headless',
  'x, y, width, height',
  'docker exec -it -w "{target_cwd}" <container> {provider} {args}',
  'docker exec <container> {provider} {args}',
]);

const phrase = (text: string) =>
  /[A-Za-zÀ-ú]{3,}[ ,:…]+[A-Za-zÀ-ú]{2,}|[À-ú][a-zà-ú]{2,}/.test(text);
const word = (text: string) => /^[A-ZÀ-Ú][a-zà-ú]{3,}$/.test(text);

function literalsIn(file: string): string[] {
  const source = ts.createSourceFile(
    file,
    readFileSync(path.join(SRC, file), 'utf8'),
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TSX,
  );
  const found: string[] = [];
  const report = (node: ts.Node, value: string) => {
    const text = value.replace(/\s+/g, ' ').trim();
    if (SAME_EVERYWHERE.has(text)) return;
    const { line } = source.getLineAndCharacterOfPosition(node.getStart());
    found.push(`${file}:${line + 1} ${text}`);
  };
  const shown = (node: ts.Expression) => {
    if (ts.isStringLiteralLike(node)) {
      if (phrase(node.text) || word(node.text)) report(node, node.text);
    } else if (ts.isConditionalExpression(node)) {
      shown(node.whenTrue);
      shown(node.whenFalse);
    } else if (ts.isBinaryExpression(node)) {
      shown(node.right);
      if (node.operatorToken.kind !== ts.SyntaxKind.AmpersandAmpersandToken) shown(node.left);
    }
  };
  const visit = (node: ts.Node) => {
    if (ts.isJsxText(node) && (phrase(node.text) || word(node.text.trim())))
      report(node, node.text);
    if (ts.isJsxAttribute(node) && ATTRIBUTES.has(node.name.getText()) && node.initializer) {
      if (ts.isStringLiteral(node.initializer)) shown(node.initializer);
      else if (ts.isJsxExpression(node.initializer) && node.initializer.expression) {
        shown(node.initializer.expression);
      }
    }
    if (ts.isJsxExpression(node) && node.expression && !ts.isJsxAttribute(node.parent)) {
      shown(node.expression);
    }
    ts.forEachChild(node, visit);
  };
  visit(source);
  return found;
}

describe('visible text', () => {
  it('comes from the translations, never from the component', () => {
    const files = (readdirSync(SRC, { recursive: true }) as string[])
      .map((file) => file.split(path.sep).join('/'))
      .filter((file) => file.endsWith('.tsx') && !file.includes('.test.') && !SKIPPED.has(file));
    expect(files.flatMap(literalsIn)).toEqual([]);
  });
});
