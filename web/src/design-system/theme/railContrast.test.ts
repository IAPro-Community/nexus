import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { THEME_PRESETS } from './themePresets';

const luminance = (hex: string) => {
  const [r, g, b] = [1, 3, 5].map((start) => {
    const value = parseInt(hex.slice(start, start + 2), 16) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const contrast = (a: string, b: string) => {
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (high + 0.05) / (low + 0.05);
};

const tokens = readFileSync(new URL('../../styles/_tokens.scss', import.meta.url), 'utf8');
const navy = [...tokens.matchAll(/data-preset='nexus-dark'[^{]*\{([^}]*)\}/g)].map((block) =>
  Object.fromEntries(
    [...block[1].matchAll(/--nx-rail-([a-z-]+): (#[0-9a-f]{6})/g)].map((m) => [m[1], m[2]]),
  ),
);
const [dark, light] = [navy[0], { ...navy[0], ...navy[1] }];

const rails = [
  ['nexus navy, dark', dark],
  ['nexus navy, light', light],
  ...Object.values(THEME_PRESETS)
    .filter((preset) => !['nexus-dark', 'nexus-light'].includes(preset.id))
    .map((preset) => {
      const vars: Record<string, string> = preset.vars;
      return [
        preset.id,
        {
          bg: vars['--nx-bg'],
          text: vars['--nx-muted'],
          'text-strong': vars['--nx-text'],
          hover: vars['--nx-surface'],
          active: vars['--nx-surface'],
          badge: vars['--nx-text'],
          'badge-text': vars['--nx-bg'],
          focus: vars['--nx-accent-text'],
        },
      ] as const;
    }),
] as ReadonlyArray<readonly [string, Record<string, string>]>;

describe('side menu contrast', () => {
  it('reads both navy palettes from the stylesheet', () => {
    expect(navy).toHaveLength(2);
    expect(light.bg).not.toBe(dark.bg);
  });

  it.each(rails)('%s meets WCAG AA', (_name, rail) => {
    expect(contrast(rail.text, rail.bg)).toBeGreaterThanOrEqual(4.5);
    for (const surface of [rail.bg, rail.hover, rail.active]) {
      expect(contrast(rail['text-strong'], surface)).toBeGreaterThanOrEqual(4.5);
    }
    expect(contrast(rail['badge-text'], rail.badge)).toBeGreaterThanOrEqual(4.5);
    expect(contrast(rail.focus, rail.bg)).toBeGreaterThanOrEqual(3);
  });
});
