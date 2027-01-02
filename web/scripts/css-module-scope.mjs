import { createHash } from 'node:crypto';
import postcss from 'postcss';
import selectorParser from 'postcss-selector-parser';

function isGlobalPseudo(node) {
  return node.type === 'pseudo' && node.value === ':global';
}

function insideGlobalPseudo(node) {
  let current = node.parent;
  while (current) {
    if (isGlobalPseudo(current)) return true;
    current = current.parent;
  }
  return false;
}

function unwrapGlobalPseudos(selectors) {
  // Handle single-argument :global(...) in place, and expand multi-argument
  // :global(.a, .b) by replacing the enclosing selector with one branch each.
  let changed = true;
  while (changed) {
    changed = false;
    const globals = [];
    selectors.walkPseudos((pseudo) => {
      if (isGlobalPseudo(pseudo) && Array.isArray(pseudo.nodes) && pseudo.nodes.length > 0) {
        globals.push(pseudo);
      }
    });
    for (const pseudo of globals) {
      if (!pseudo.parent) continue;
      if (pseudo.nodes.length === 1) {
        const innerNodes = pseudo.nodes[0].nodes.map((node) => node.clone());
        pseudo.replaceWith(...innerNodes);
        changed = true;
      } else {
        // Multi-selector :global(.a, .b) inside a selector: duplicate the
        // enclosing selector for each alternative.
        const enclosing = pseudo.parent;
        const idx = enclosing.index(pseudo);
        if (enclosing.type === 'selector' && enclosing.parent) {
          const branches = pseudo.nodes.map((alt) => {
            const copy = enclosing.clone();
            const target = copy.nodes[idx];
            if (target) {
              target.replaceWith(...alt.nodes.map((node) => node.clone()));
            }
            return copy;
          });
          enclosing.replaceWith(...branches);
          changed = true;
          break;
        }
      }
    }
  }
}

export function scopeCssModule(compiledCss, moduleIdentity) {
  const fileHash = createHash('md5').update(moduleIdentity).digest('hex').slice(0, 6);
  const classMap = Object.create(null);
  const stylesheet = postcss.parse(compiledCss);
  stylesheet.walkRules((rule) => {
    // Skip keyframe stop selectors (e.g. `from`, `to`, `50%`).
    if (rule.parent?.type === 'atrule' && /keyframes$/i.test(rule.parent.name)) return;
    rule.selector = selectorParser((selectors) => {
      selectors.walkClasses((classNode) => {
        if (insideGlobalPseudo(classNode)) return;
        const className = classNode.value;
        // Keep HUD identifiers short without tying them to traversal order.
        const scoped = moduleIdentity.startsWith('src/nex-v2/')
          ? 'n' +
            createHash('sha256')
              .update(moduleIdentity + ':' + className)
              .digest('base64url')
              .slice(0, 8)
          : `${className}_${fileHash}`;
        classMap[className] = scoped;
        classNode.value = scoped;
      });
      unwrapGlobalPseudos(selectors);
    }).processSync(rule.selector);
  });

  return { css: stylesheet.toString(), classMap };
}
