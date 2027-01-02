import React, { useCallback, useState } from 'react';
import { ChevronRight, Download, Folder, FolderOpen } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState, IconButton, InlineAlert, Spinner } from '../../design-system';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { kindIcons } from './kindIcons';
import { fileAsOutput, formatSize, listFolder, type OutputItem } from './outputsApi';
import { usePolled } from './usePolled';
import styles from './ProjectFiles.module.scss';

/** The project folders, one level at a time. */
export const ProjectFiles: React.FC<{
  projectId: string;
  query: string;
  onOpen: (item: OutputItem) => void;
  onDownload: (item: OutputItem) => void;
}> = ({ projectId, query, onOpen, onDownload }) => {
  const { t, i18n } = useTranslation();
  const [folder, setFolder] = useState('.');
  const read = useCallback(() => listFolder(projectId, folder), [projectId, folder]);
  const { data, error, loading, refresh } = usePolled(read);

  const needle = query.trim().toLowerCase();
  const entries = (data ?? []).filter((entry) => entry.name.toLowerCase().includes(needle));
  const parts = folder === '.' ? [] : folder.split('/');

  return (
    <>
      <nav className={styles.trail} aria-label={t('outputs.folderPath')}>
        {[t('outputs.projectFolder'), ...parts].map((name, index) => {
          const current = index === parts.length;
          return (
            <React.Fragment key={index}>
              {index > 0 ? <ChevronRight size={14} aria-hidden="true" /> : null}
              {current ? (
                <strong aria-current="location">{name}</strong>
              ) : (
                <Button
                  tone="ghost"
                  size="sm"
                  onClick={() => setFolder(parts.slice(0, index).join('/') || '.')}
                >
                  {name}
                </Button>
              )}
            </React.Fragment>
          );
        })}
      </nav>
      {error ? (
        <InlineAlert tone="danger" title={t('outputs.loadFailed')}>
          {error}{' '}
          <Button size="sm" onClick={() => void refresh()}>
            {t('common.retry')}
          </Button>
        </InlineAlert>
      ) : null}
      {loading ? <Spinner label={t('common.loading')} /> : null}
      {entries.length > 0 ? (
        <ul className={styles.list} aria-label={t('outputs.files')}>
          {entries.map((entry) => {
            const item = fileAsOutput(entry);
            const Icon = entry.is_dir ? Folder : kindIcons[item.kind];
            return (
              <li key={entry.path}>
                <button
                  type="button"
                  className={styles.entry}
                  onClick={() => (entry.is_dir ? setFolder(entry.path) : onOpen(item))}
                >
                  <Icon size={17} aria-hidden="true" />
                  <span className={styles.name}>{entry.name}</span>
                  {entry.is_dir ? (
                    <ChevronRight size={15} aria-hidden="true" />
                  ) : (
                    <small>
                      {formatSize(entry.size, i18n.language)},{' '}
                      {formatOpenedAgo(entry.modified, i18n.language, '')}
                    </small>
                  )}
                </button>
                {entry.is_dir ? null : (
                  <IconButton
                    label={t('outputs.downloadNamed', { name: entry.name })}
                    onClick={() => onDownload(item)}
                  >
                    <Download size={16} aria-hidden="true" />
                  </IconButton>
                )}
              </li>
            );
          })}
        </ul>
      ) : data ? (
        <EmptyState
          icon={<FolderOpen size={28} aria-hidden="true" />}
          title={t(needle ? 'outputs.emptyFilter' : 'outputs.emptyFolder')}
          hint={needle ? undefined : t('outputs.emptyFolderHint')}
        />
      ) : null}
    </>
  );
};
