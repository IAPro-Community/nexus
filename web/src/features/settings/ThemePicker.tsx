import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Switch, useTheme } from '../../design-system';
import { ALL_THEMES, visibleThemes } from './themeChoices';
import { SettingsCard } from '../../shared/SettingsCard';
import { ThemeGrid } from './ThemeGrid';

export const ThemePicker: React.FC = () => {
  const { t } = useTranslation();
  const theme = useTheme();
  const [all, setAll] = useState(false);
  const followsSystem = theme.scheme === 'system';

  return (
    <SettingsCard title={t('settings.theme')}>
      <div>
        <ThemeGrid themes={visibleThemes(theme.preset, all)} ariaLabel={t('settings.theme')} />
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
