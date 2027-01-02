import React from 'react';
import {
  ChoiceGroup,
  ChoiceOption,
  THEME_PRESETS,
  getThemePresetPalette,
  useTheme,
  type ThemePresetKey,
} from '../../design-system';
import styles from './ThemePicker.module.scss';

/** Theme miniatures; the choice applies at once. */
export const ThemeGrid: React.FC<{
  themes: readonly ThemePresetKey[];
  ariaLabel: string;
}> = ({ themes, ariaLabel }) => {
  const theme = useTheme();
  const followsSystem = theme.scheme === 'system';
  return (
    <ChoiceGroup className={styles.grid} ariaLabel={ariaLabel}>
      {themes.map((key) => {
        const palette = getThemePresetPalette(THEME_PRESETS[key]);
        return (
          <ChoiceOption
            key={key}
            selected={theme.preset === key && !followsSystem && !theme.isCustomized}
            onSelect={() => theme.setPreset(key)}
            className={styles.option}
            data-theme-option={key}
          >
            <span
              className={styles.preview}
              aria-hidden="true"
              style={
                {
                  '--preview-bg': palette.bg,
                  '--preview-surface': palette.surface,
                  '--preview-accent': palette.accent,
                } as React.CSSProperties
              }
            />
            <span className={styles.name}>{THEME_PRESETS[key].name}</span>
          </ChoiceOption>
        );
      })}
    </ChoiceGroup>
  );
};
