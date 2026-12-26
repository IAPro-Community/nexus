import React, { useState } from 'react';
import { Copy, Sparkles } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Badge, Button, EmptyState, SearchInput, Select } from '../../design-system';
import type { MaestroSkill } from '../../types';
import { matchesSkill, skillCategory, skillPrompt } from './skills';
import styles from './MaestroSurface.module.scss';

/** What the installed Maestro knows how to do. Nothing here runs by itself. */
export const SkillsList: React.FC<{ skills: MaestroSkill[] }> = ({ skills }) => {
  const { t } = useTranslation();
  const [query, setQuery] = useState('');
  const [category, setCategory] = useState('');
  const categories = [...new Set(skills.map(skillCategory).filter(Boolean))].sort();
  const visible = skills.filter(
    (skill) => (!category || skillCategory(skill) === category) && matchesSkill(skill, query),
  );

  const copy = async (skill: MaestroSkill) => {
    try {
      await navigator.clipboard.writeText(skillPrompt(skill));
      toast.success(t('maestroSurface.copied'));
    } catch {
      toast.error(t('maestroSurface.copyFailed'));
    }
  };

  if (skills.length === 0) {
    return (
      <EmptyState
        icon={<Sparkles size={28} aria-hidden="true" />}
        title={t('maestroSurface.noSkills')}
        hint={t('maestroSurface.noSkillsHint')}
      />
    );
  }

  return (
    <>
      <div className={styles.filters}>
        <div className={styles.search}>
          <SearchInput
            value={query}
            onChange={setQuery}
            placeholder={t('maestroSurface.searchPlaceholder')}
          />
        </div>
        {categories.length > 1 ? (
          <div className={styles.category}>
            <Select
              aria-label={t('maestroSurface.category')}
              value={category}
              onChange={setCategory}
              options={[
                { value: '', label: t('maestroSurface.allCategories') },
                ...categories.map((id) => ({ value: id, label: id })),
              ]}
            />
          </div>
        ) : null}
        <span className={styles.note} role="status">
          {t('maestroSurface.skillCount', { count: visible.length })}
        </span>
      </div>
      {visible.length > 0 ? (
        <section className={styles.card} aria-label={t('maestroSurface.skills')}>
          <ul>
            {visible.map((skill) => (
              <li key={skill.id} className={styles.row}>
                <div className={styles.line}>
                  <div className={styles.copy}>
                    <strong>{skill.name || skill.id}</strong>
                    {skill.description ? <span>{skill.description}</span> : null}
                  </div>
                  {skill.category ? <Badge>{skill.category}</Badge> : null}
                  {skill.risk ? (
                    <Badge tone={/high|critical/i.test(skill.risk) ? 'warning' : 'default'}>
                      {t('maestroSurface.risk', { risk: skill.risk })}
                    </Badge>
                  ) : null}
                </div>
                <details>
                  <summary>{t('maestroSurface.howToUse')}</summary>
                  <pre tabIndex={0} aria-label={skill.name || skill.id}>
                    {skillPrompt(skill)}
                  </pre>
                  <Button size="sm" onClick={() => void copy(skill)}>
                    <Copy size={14} aria-hidden="true" /> {t('maestroSurface.copy')}
                  </Button>
                </details>
              </li>
            ))}
          </ul>
        </section>
      ) : (
        <EmptyState title={t('maestroSurface.noMatch')} />
      )}
    </>
  );
};
