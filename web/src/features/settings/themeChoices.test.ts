import { describe, expect, it } from 'vitest';
import { THEME_PRESETS, type ThemePresetKey } from '../../design-system';
import { ALL_THEMES, FEATURED_THEMES, textScales, visibleThemes } from './themeChoices';

describe('theme choices', () => {
  it('offers every registered preset exactly once', () => {
    expect([...ALL_THEMES].sort()).toEqual(Object.keys(THEME_PRESETS).sort());
    expect(new Set(ALL_THEMES).size).toBe(ALL_THEMES.length);
  });

  it('always shows the theme in use', () => {
    for (const preset of Object.keys(THEME_PRESETS) as ThemePresetKey[])
      expect(visibleThemes(preset, false)).toContain(preset);
    expect(visibleThemes('nord', false)).toEqual(FEATURED_THEMES);
  });

  it('keeps a text size saved by an earlier version selectable', () => {
    expect(textScales(1)).toEqual([0.9, 1, 1.1, 1.25]);
    expect(textScales(1.2)).toEqual([0.9, 1, 1.1, 1.2, 1.25]);
  });
});
