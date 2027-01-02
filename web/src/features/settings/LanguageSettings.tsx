import React from 'react';
import { useTranslation } from 'react-i18next';
import { Select } from '../../design-system';
import { languageStorageKey } from '../../i18n';
import { SettingsRow } from '../../shared/SettingsRow';

const LANGUAGES = [
  { code: 'pt-BR', labelKey: 'language.ptBR' },
  { code: 'en', labelKey: 'language.en' },
  { code: 'es', labelKey: 'language.es' },
] as const;

export const LanguageSettings: React.FC = () => {
  const { t, i18n } = useTranslation();
  const current =
    LANGUAGES.find(({ code }) => i18n.language?.startsWith(code.slice(0, 2))) ?? LANGUAGES[0];

  const change = (code: string) => {
    void i18n.changeLanguage(code);
    window.localStorage.setItem(languageStorageKey, code);
  };

  return (
    <SettingsRow label={t('language.title')}>
      <Select
        aria-label={t('language.title')}
        value={current.code}
        onChange={change}
        options={LANGUAGES.map(({ code, labelKey }) => ({ value: code, label: t(labelKey) }))}
      />
    </SettingsRow>
  );
};
