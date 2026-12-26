import React from 'react';
import { useTranslation } from 'react-i18next';
import type { UsageArea } from './usageModel';
import styles from './UsageAreaTabs.module.scss';

const areaTabs: Array<{ id: UsageArea; labelKey: string }> = [
  { id: 'accounts', labelKey: 'usage.areaAccounts' },
  { id: 'consumption', labelKey: 'usage.areaConsumption' },
  { id: 'resets', labelKey: 'usage.areaResets' },
  { id: 'manager', labelKey: 'usage.areaManager' },
  { id: 'diagnostics', labelKey: 'usage.areaDiagnostics' },
];

const handleAreaTabKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
  // Manual activation: arrows move focus only, Enter/Space activates.
  if (
    event.key !== 'ArrowRight' &&
    event.key !== 'ArrowLeft' &&
    event.key !== 'Home' &&
    event.key !== 'End'
  )
    return;
  const tabs = Array.from(event.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]'));
  const current = tabs.indexOf(document.activeElement as HTMLButtonElement);
  if (current === -1) return;
  event.preventDefault();
  const next =
    event.key === 'Home'
      ? 0
      : event.key === 'End'
        ? tabs.length - 1
        : (current + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length;
  tabs[next]?.focus();
};

export const UsageAreaTabs: React.FC<{
  active: UsageArea;
  onSelect: (area: UsageArea) => void;
}> = ({ active, onSelect }) => {
  const { t } = useTranslation();
  return (
    <div
      className={styles.tabs}
      role="tablist"
      aria-label={t('usage.areasLabel')}
      onKeyDown={handleAreaTabKeyDown}
    >
      {areaTabs.map(({ id, labelKey }) => (
        <button
          key={id}
          type="button"
          role="tab"
          id={`usage-tab-${id}`}
          aria-selected={active === id}
          aria-controls={active === id ? `usage-panel-${id}` : undefined}
          tabIndex={active === id ? 0 : -1}
          onClick={() => onSelect(id)}
        >
          {id === 'manager' ? <span data-tour="usage-manager">{t(labelKey)}</span> : t(labelKey)}
        </button>
      ))}
    </div>
  );
};
