import { useTranslation } from 'react-i18next';
import { ContextDrawer, Switch, THEME_PRESETS, useTheme } from '../../design-system';
import { ThemeGrid } from '../settings/ThemeGrid';
import { ALL_THEMES } from '../settings/themeChoices';
import styles from './ManagerAppearanceDrawer.module.scss';

const groups = (['light', 'dark', 'high-contrast'] as const).map((id) => ({
  id,
  themes: ALL_THEMES.filter((key) =>
    id === 'high-contrast'
      ? key.startsWith(id)
      : THEME_PRESETS[key].scheme === id && !key.startsWith('high-contrast'),
  ),
}));

export function ManagerAppearanceDrawer({
  open,
  onClose,
  showCosts,
  onShowCosts,
}: {
  open: boolean;
  onClose: () => void;
  showCosts: boolean;
  onShowCosts: (show: boolean) => void;
}) {
  const { t } = useTranslation();
  const theme = useTheme();
  return (
    <ContextDrawer
      open={open}
      onClose={onClose}
      title={t('manager.portal.appearance')}
      description={t('manager.portal.appearanceHint')}
      width={440}
    >
      <div className={styles.body}>
        <Switch
          checked={theme.scheme === 'system'}
          onChange={(follow) =>
            follow ? theme.setScheme('system') : theme.setPreset(theme.preset)
          }
          label={t('settings.followSystem')}
          description={t('manager.portal.followSystemHint')}
        />
        <Switch
          checked={theme.density === 'compact'}
          onChange={(compact) => theme.setDensity(compact ? 'compact' : 'comfortable')}
          label={t('manager.portal.compact')}
          description={t('manager.portal.compactHint')}
        />
        <Switch
          checked={showCosts}
          onChange={onShowCosts}
          label={t('manager.portal.showCosts')}
          description={t('manager.portal.showCostsHint')}
        />
        {groups.map(({ id, themes }) => (
          <section key={id}>
            <h3>{t(`manager.portal.themes.${id}`)}</h3>
            <ThemeGrid themes={themes} ariaLabel={t(`manager.portal.themes.${id}`)} />
          </section>
        ))}
      </div>
    </ContextDrawer>
  );
}
