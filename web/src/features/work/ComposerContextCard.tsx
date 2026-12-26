import React, { useState } from 'react';
import { FileText, Plus, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton } from '../../design-system';
import { asArray, asStringArray } from '../../lib/safeArray';
import { SettingsCard } from '../../shared/SettingsCard';
import type { ComposerContextItem, ComposerSessionView, Project } from '../../types';
import { ComposerFilePicker } from './ComposerFilePicker';
import { composerContextItems, composerReferencedFiles } from './composerModel';
import { ProjectIntelligenceInspector } from './ProjectIntelligenceInspector';
import styles from './ComposerSide.module.scss';

const short = (text: string | undefined) => {
  const line = String(text || '')
    .replace(/\s+/g, ' ')
    .trim();
  return line.length > 180 ? `${line.slice(0, 179)}…` : line;
};

const Items: React.FC<{ items: ComposerContextItem[] }> = ({ items }) => (
  <ul className={styles.items}>
    {items.map((item) => (
      <li key={item.id}>
        {short(item.summary)}
        <small>{[item.source, item.locator, item.reason].filter(Boolean).join(', ')}</small>
      </li>
    ))}
  </ul>
);

/** Files the person added, and what Nexus gave the AI by itself. */
export const ComposerContextCard: React.FC<{
  view: ComposerSessionView;
  project: Project;
  busy: boolean;
  readOnly: boolean;
  /** Absent when the memories could not be read. */
  memoryCount: number | null;
  intelligenceLabel: string;
  onAttach: (path: string) => void;
  onDetach: (path: string) => void;
}> = ({ view, project, busy, readOnly, memoryCount, intelligenceLabel, onAttach, onDetach }) => {
  const { t } = useTranslation();
  const [picking, setPicking] = useState(false);
  const files = composerReferencedFiles(view);
  const groups = [
    { id: 'contextRead', items: composerContextItems(view, 'KEEP') },
    { id: 'contextReferences', items: composerContextItems(view, 'REFERENCE_ONLY') },
    { id: 'contextExcluded', items: composerContextItems(view, 'DROP') },
  ].filter(({ items }) => items.length > 0);
  const warnings = asStringArray(view.context_manifest?.warnings);

  return (
    <SettingsCard title={t('work.composer.contextDiscovery')}>
      <div className={styles.stack}>
        {files.length > 0 ? (
          <ul className={styles.files}>
            {asArray<(typeof files)[number]>(files).map(({ path }) => (
              <li key={path}>
                <FileText size={14} aria-hidden="true" />
                <code>{path}</code>
                {readOnly ? null : (
                  <IconButton
                    label={t('work.composer.removeContextFile', { path })}
                    disabled={busy}
                    onClick={() => onDetach(path)}
                  >
                    <X size={14} aria-hidden="true" />
                  </IconButton>
                )}
              </li>
            ))}
          </ul>
        ) : (
          <p>{t('work.composer.contextEmpty')}</p>
        )}
        {readOnly ? null : (
          <Button
            tone="ghost"
            disabled={busy}
            aria-expanded={picking}
            onClick={() => setPicking((open) => !open)}
          >
            <Plus size={14} aria-hidden="true" /> {t('work.composer.attachFile')}
          </Button>
        )}
        {picking && !readOnly ? (
          <ComposerFilePicker
            projectPath={project.canonical_path}
            busy={busy}
            onPick={(path) => {
              setPicking(false);
              onAttach(path);
            }}
          />
        ) : null}
      </div>
      {groups.map(({ id, items }) => (
        <details key={id} className={styles.more}>
          <summary>
            {t(`work.composer.${id}`)} ({items.length})
          </summary>
          <Items items={items} />
        </details>
      ))}
      {warnings.length > 0 ? (
        <details className={styles.more}>
          <summary>
            {t('work.composer.contextWarnings')} ({warnings.length})
          </summary>
          <ul className={styles.items}>
            {warnings.map((warning) => (
              <li key={warning}>{warning}</li>
            ))}
          </ul>
        </details>
      ) : null}
      <details className={styles.more}>
        <summary>{t('work.projectIntelligence.title')}</summary>
        <ProjectIntelligenceInspector projectId={project.id} />
      </details>
      <p className={styles.note}>
        {t('work.composer.aiInUse', { name: intelligenceLabel })}
        {memoryCount === null
          ? ''
          : `. ${t('work.composer.memoriesInProject', { count: memoryCount })}`}
      </p>
    </SettingsCard>
  );
};
