import React from 'react';
import { useTranslation } from 'react-i18next';
import {
  Segmented,
  Switch,
  useTheme,
  type ThemeDensity,
  type ThemeFontFamily,
  type ThemeIconStyle,
  type ThemeVisualFinish,
} from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import { LanguageSettings } from './LanguageSettings';
import { textScales } from './themeChoices';
import { ThemePicker } from './ThemePicker';

export const AppearanceSettings: React.FC = () => {
  const { t, i18n } = useTranslation();
  const theme = useTheme();
  const scale = theme.fontScale || 1;
  const percent = new Intl.NumberFormat(i18n.language, { style: 'percent' });

  return (
    <>
      <ThemePicker />
      <SettingsCard title={t('settings.reading')}>
        <SettingsRow label={t('settings.fontScale')}>
          <Segmented
            ariaLabel={t('settings.fontScale')}
            value={String(scale)}
            onChange={(value) => theme.setFontScale(Number(value))}
            options={textScales(scale).map((value) => ({
              value: String(value),
              label: percent.format(value),
            }))}
          />
        </SettingsRow>
        <SettingsRow label={t('settings.density')}>
          <Segmented
            ariaLabel={t('settings.density')}
            value={theme.density}
            onChange={(value) => theme.setDensity(value as ThemeDensity)}
            options={[
              { value: 'comfortable', label: t('settings.comfortable') },
              { value: 'compact', label: t('settings.compact') },
            ]}
          />
        </SettingsRow>
        <LanguageSettings />
        <Switch
          checked={theme.reducedMotion}
          onChange={theme.setReducedMotion}
          label={t('settings.reduceMotion')}
          description={t('settings.reduceMotionDescription')}
        />
      </SettingsCard>
      <SettingsCard title={t('settings.details')}>
        <SettingsRow label={t('settings.fontFamily')} hint={t('settings.fontFamilyDescription')}>
          <Segmented
            ariaLabel={t('settings.fontFamily')}
            value={theme.fontFamily}
            onChange={(value) => theme.setFontFamily(value as ThemeFontFamily)}
            options={[
              { value: 'default', label: t('settings.fontDefault') },
              { value: 'system', label: t('settings.fontSystem') },
              { value: 'readable', label: t('settings.fontReadable') },
            ]}
          />
        </SettingsRow>
        <SettingsRow
          label={t('settings.visualFinish')}
          hint={t('settings.visualFinishDescription')}
        >
          <Segmented
            ariaLabel={t('settings.visualFinish')}
            value={theme.visualFinish}
            onChange={(value) => theme.setVisualFinish(value as ThemeVisualFinish)}
            options={[
              { value: 'flat', label: t('settings.finishFlat') },
              { value: 'standard', label: t('settings.finishStandard') },
              { value: 'subtle-gradient', label: t('settings.finishGradient') },
            ]}
          />
        </SettingsRow>
        <SettingsRow label={t('settings.iconStyle')}>
          <Segmented
            ariaLabel={t('settings.iconStyle')}
            value={theme.iconStyle}
            onChange={(value) => theme.setIconStyle(value as ThemeIconStyle)}
            options={[
              { value: 'light', label: t('settings.iconLight') },
              { value: 'default', label: t('settings.iconDefault') },
              { value: 'bold', label: t('settings.iconBold') },
            ]}
          />
        </SettingsRow>
      </SettingsCard>
    </>
  );
};
