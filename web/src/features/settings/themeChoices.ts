import type { ThemePresetKey } from '../../design-system';

/** Shown first; every other preset is one click away. */
export const FEATURED_THEMES: readonly ThemePresetKey[] = [
  'nexus-light',
  'nexus-dark',
  'midnight',
  'nord',
];

/** Every preset once: light, dark, editor classics, then high contrast. */
export const ALL_THEMES: readonly ThemePresetKey[] = [
  'nexus-light',
  'nord-light',
  'paper-flat',
  'clay-flat',
  'solarized-light',
  'nexus-dark',
  'midnight',
  'nexus-dusk',
  'slate-flat',
  'graphite-focus',
  'vasco-noir',
  'aurora-ops',
  'obsidian',
  'nord',
  'dracula',
  'monokai',
  'solarized-dark',
  'ember-studio',
  'high-contrast-light',
  'high-contrast-dark',
];

/** The theme in use is always visible, even when it is not a featured one. */
export function visibleThemes(current: ThemePresetKey, all: boolean): readonly ThemePresetKey[] {
  if (all) return ALL_THEMES;
  return FEATURED_THEMES.includes(current) ? FEATURED_THEMES : [current, ...FEATURED_THEMES];
}

const TEXT_SCALES = [0.9, 1, 1.1, 1.25];

/** A size saved by an earlier version stays listed, so the choice shown is the real one. */
export function textScales(current: number): number[] {
  const known = TEXT_SCALES.some((scale) => Math.abs(scale - current) < 0.005);
  return known ? TEXT_SCALES : [...TEXT_SCALES, current].sort((a, b) => a - b);
}
