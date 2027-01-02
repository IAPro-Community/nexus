import React, { useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Select } from '../../design-system';
import type { SettingsSection } from './settingsSections';
import styles from './SettingsNav.module.scss';

/** Vertical tabs beside the content; one native select where there is no room. */
export const SettingsNav: React.FC<{
  sections: readonly SettingsSection[];
  active: SettingsSection;
  /** Sections with something waiting, and the words that say what it is. */
  notes: Partial<Record<SettingsSection, string>>;
  onSelect: (section: SettingsSection) => void;
}> = ({ sections, active, notes, onSelect }) => {
  const { t } = useTranslation();
  const listRef = useRef<HTMLDivElement>(null);

  const onKeyDown = (event: React.KeyboardEvent) => {
    const index = sections.indexOf(active);
    const last = sections.length - 1;
    const next =
      event.key === 'ArrowDown' || event.key === 'ArrowRight'
        ? (index + 1) % sections.length
        : event.key === 'ArrowUp' || event.key === 'ArrowLeft'
          ? (index + last) % sections.length
          : event.key === 'Home'
            ? 0
            : event.key === 'End'
              ? last
              : -1;
    if (next < 0) return;
    event.preventDefault();
    onSelect(sections[next]);
    listRef.current?.querySelectorAll<HTMLButtonElement>('[role="tab"]')[next]?.focus();
  };

  return (
    <div className={styles.nav} data-tour="settings-sections">
      <div
        ref={listRef}
        className={styles.list}
        role="tablist"
        aria-orientation="vertical"
        aria-label={t('settings.sections.label')}
        onKeyDown={onKeyDown}
      >
        {sections.map((section) => (
          <button
            key={section}
            type="button"
            role="tab"
            id={`settings-tab-${section}`}
            aria-controls="settings-panel"
            aria-selected={section === active}
            tabIndex={section === active ? 0 : -1}
            onClick={() => onSelect(section)}
          >
            {t(`settings.sections.${section}`)}
            {notes[section] ? <small>{notes[section]}</small> : null}
          </button>
        ))}
      </div>
      <Select
        className={styles.select}
        aria-label={t('settings.sections.label')}
        value={active}
        onChange={(value) => onSelect(value as SettingsSection)}
        options={sections.map((section) => ({
          value: section,
          label: notes[section]
            ? `${t(`settings.sections.${section}`)} · ${notes[section]}`
            : t(`settings.sections.${section}`),
        }))}
      />
    </div>
  );
};
