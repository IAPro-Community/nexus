import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Button,
  ChoiceGroup,
  ChoiceOption,
  Switch,
  THEME_PRESETS,
  getThemePresetPalette,
  useTheme,
} from '../../design-system';
import { ALL_THEMES, visibleThemes } from './themeChoices';
import { SettingsCard } from '../../shared/SettingsCard';
import styles from './ThemePicker.module.scss';

export const ThemePicker: React.FC = () => {
  const { t } = useTranslation();
  const theme = useTheme();
  const [all, setAll] = useState(false);
  const followsSystem = theme.scheme === 'system';

  return (
    <SettingsCard title={t('settings.theme')}>
      <div>
        <ChoiceGroup className={styles.grid} ariaLabel={t('settings.theme')}>
          {visibleThemes(theme.preset, all).map((key) => {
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
      </div>
      <Switch
        checked={followsSystem}
        onChange={(follow) => (follow ? theme.setScheme('system') : theme.setPreset(theme.preset))}
        label={t('settings.followSystem')}
        description={t('settings.followSystemHint')}
      />
      <div>
        <Button tone="ghost" aria-expanded={all} onClick={() => setAll((open) => !open)}>
          {all ? t('settings.themesFewer') : t('settings.themesAll', { total: ALL_THEMES.length })}
        </Button>
      </div>
    </SettingsCard>
  );
};
