import React from 'react';
import { useTranslation } from 'react-i18next';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';

const SHORTCUTS = [
  { keys: 'Ctrl + K / ⌘ + K', label: 'settings.shortcuts.palette' },
  { keys: 'Ctrl + P / ⌘ + P', label: 'settings.shortcuts.projects' },
  { keys: '/nexus help', label: 'settings.shortcuts.help' },
  { keys: '/nexus handoff <account>', label: 'settings.shortcuts.handoff' },
  { keys: '/nexus continue --with <provider>', label: 'settings.shortcuts.continue' },
];

export const ShortcutsCard: React.FC = () => {
  const { t } = useTranslation();
  return (
    <SettingsCard title={t('settings.shortcuts.title')}>
      {SHORTCUTS.map(({ keys, label }) => (
        <SettingsRow key={keys} label={t(label)}>
          <kbd>{keys}</kbd>
        </SettingsRow>
      ))}
    </SettingsCard>
  );
};
