import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Select } from '../../design-system';
import {
  NO_FILTER,
  inboxFacets,
  type AgentInboxFilter,
  type AgentInboxSection,
} from './agentInboxModel';
import { findHarnessProfile } from './terminalProfiles';
import styles from './AgentInboxFilters.module.scss';

/** Narrows the list by state, project and agent program. */
export const AgentInboxFilters: React.FC<{
  sections: AgentInboxSection[];
  filter: AgentInboxFilter;
  onChange: (patch: Partial<AgentInboxFilter>) => void;
}> = ({ sections, filter, onChange }) => {
  const { t } = useTranslation();
  const total = sections.reduce((sum, section) => sum + section.items.length, 0);
  const { projects, providers } = inboxFacets(sections);
  const active = filter.kind || filter.projectId || filter.provider;
  const chips = [
    { kind: NO_FILTER.kind, label: t('mobile.filter.all'), count: total },
    ...sections.map((section) => ({
      kind: section.kind,
      label: t(`mobile.section.${section.kind}`),
      count: section.items.length,
    })),
  ];
  return (
    <div className={styles.filters} role="group" aria-label={t('mobile.filter.label')}>
      <div className={styles.chips}>
        {chips.map((chip) => (
          <button
            key={chip.kind || 'all'}
            type="button"
            className={styles.chip}
            aria-pressed={filter.kind === chip.kind}
            onClick={() => onChange({ kind: chip.kind })}
          >
            {chip.label} <span>{chip.count}</span>
          </button>
        ))}
      </div>
      <div className={styles.selects}>
        {projects.length > 1 || filter.projectId ? (
          <Select
            value={filter.projectId}
            onChange={(projectId) => onChange({ projectId })}
            aria-label={t('mobile.filter.project')}
            options={[
              { value: '', label: t('mobile.filter.allProjects') },
              ...projects.map((project) => ({
                value: project.id,
                label: project.waiting
                  ? t('mobile.filter.projectWaiting', {
                      project: project.name,
                      count: project.waiting,
                    })
                  : project.name,
              })),
            ]}
          />
        ) : null}
        {providers.length > 1 || filter.provider ? (
          <Select
            value={filter.provider}
            onChange={(provider) => onChange({ provider })}
            aria-label={t('mobile.filter.provider')}
            options={[
              { value: '', label: t('mobile.filter.allProviders') },
              ...providers.map((id) => ({ value: id, label: findHarnessProfile(id)?.name || id })),
            ]}
          />
        ) : null}
        {active ? (
          <Button tone="ghost" onClick={() => onChange(NO_FILTER)}>
            {t('mobile.filter.clear')}
          </Button>
        ) : null}
      </div>
    </div>
  );
};
