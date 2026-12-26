import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, SearchInput } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import type { ComposerSkillCatalogItem, ComposerSkillProposal } from '../../types';
import { catalogSkillMatches, orderSkillProposals } from './composerSkillModel';
import styles from './ComposerSide.module.scss';

/** Skills the plan will use. Nothing enters without someone accepting it. */
export const ComposerSkills: React.FC<{
  skills: ComposerSkillProposal[];
  catalog: ComposerSkillCatalogItem[];
  busy: boolean;
  readOnly: boolean;
  onUpdateSkill: (skillId: string, state: 'ACCEPTED' | 'REJECTED') => void;
  onSearchCatalog: (query: string) => Promise<void>;
  onSelectCatalogSkill: (skillId: string) => void;
}> = ({
  skills,
  catalog,
  busy,
  readOnly,
  onUpdateSkill,
  onSearchCatalog,
  onSelectCatalogSkill,
}) => {
  const { t } = useTranslation();
  const [query, setQuery] = useState('');
  const search = query.trim();

  useEffect(() => {
    if (search.length < 2) return undefined;
    const timer = window.setTimeout(() => void onSearchCatalog(search), 180);
    return () => window.clearTimeout(timer);
  }, [onSearchCatalog, search]);

  const proposals = orderSkillProposals(skills, search);
  const found = catalogSkillMatches(catalog, skills, search);
  if (skills.length === 0 && (readOnly || catalog.length === 0)) return null;

  return (
    <SettingsCard title={t('work.composer.skills')}>
      <div className={styles.stack}>
        {readOnly ? null : (
          <SearchInput
            value={query}
            onChange={setQuery}
            placeholder={t('work.composer.searchSkills')}
          />
        )}
        {proposals.map((skill) => (
          <div key={skill.skill_id} className={styles.skill}>
            <div>
              <strong>{skill.skill_id}</strong>
              <Badge tone={skill.state === 'UNAVAILABLE' ? 'danger' : 'default'}>
                {t(`work.composer.skillState.${skill.state}`, skill.state)}
              </Badge>
            </div>
            {skill.reason || skill.applicability ? (
              <small>{skill.reason || skill.applicability}</small>
            ) : null}
            {!readOnly && skill.state !== 'UNAVAILABLE' && skill.state !== 'APPLIED' ? (
              <div>
                {skill.state !== 'ACCEPTED' ? (
                  <Button
                    size="sm"
                    disabled={busy}
                    onClick={() => onUpdateSkill(skill.skill_id, 'ACCEPTED')}
                  >
                    {t('work.composer.useSkill')}
                  </Button>
                ) : null}
                {skill.state !== 'REJECTED' ? (
                  <Button
                    size="sm"
                    tone="ghost"
                    disabled={busy}
                    onClick={() => onUpdateSkill(skill.skill_id, 'REJECTED')}
                  >
                    {t('work.composer.dismiss')}
                  </Button>
                ) : null}
              </div>
            ) : null}
          </div>
        ))}
        {found.map((skill) => (
          <div key={skill.id} className={styles.skill}>
            <strong>{skill.name || skill.id}</strong>
            {skill.description ? <small>{skill.description}</small> : null}
            <div>
              {skill.availability === 'AVAILABLE' ? (
                <Button size="sm" disabled={busy} onClick={() => onSelectCatalogSkill(skill.id)}>
                  {t('work.composer.useSkill')}
                </Button>
              ) : (
                <Badge tone="warning">{t('work.composer.skillState.UNAVAILABLE')}</Badge>
              )}
            </div>
          </div>
        ))}
        {proposals.length + found.length === 0 ? (
          <small>
            {t(
              search.length >= 2
                ? 'work.composer.noMatchingSkills'
                : 'work.composer.searchCatalogHint',
            )}
          </small>
        ) : null}
      </div>
    </SettingsCard>
  );
};
