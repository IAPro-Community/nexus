import React, { useCallback, useEffect, useState } from 'react';
import { CornerLeftUp, FileText, Folder } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { FSEntry } from '../../types';
import styles from './ComposerSide.module.scss';

/** Walks the project folders, never above the project, until a file is chosen. */
export const ComposerFilePicker: React.FC<{
  projectPath: string;
  busy: boolean;
  onPick: (path: string) => void;
}> = ({ projectPath, busy, onPick }) => {
  const { t } = useTranslation();
  const [folder, setFolder] = useState(projectPath);
  const [listing, setListing] = useState<{ entries: FSEntry[]; parent: string } | null>(null);
  const [failed, setFailed] = useState(false);

  const read = useCallback((path: string, isCurrent: () => boolean) => {
    setListing(null);
    setFailed(false);
    nexus
      .browseFS(path)
      .then((result) => {
        if (!isCurrent()) return;
        setListing({ entries: asArray<FSEntry>(result.entries), parent: result.parent_path || '' });
      })
      .catch(() => isCurrent() && setFailed(true));
  }, []);
  useEffect(() => {
    let current = true;
    read(folder, () => current);
    return () => {
      current = false;
    };
  }, [folder, read]);

  if (!listing && !failed) return <Spinner label={t('common.loading')} />;
  const entries = [...(listing?.entries ?? [])].sort(
    (a, b) => Number(b.is_dir) - Number(a.is_dir) || a.name.localeCompare(b.name),
  );
  return (
    <div className={styles.picker} role="group" aria-label={t('work.composer.contextPickerTitle')}>
      {folder !== projectPath ? (
        <button
          type="button"
          onClick={() => setFolder(failed ? projectPath : listing?.parent || projectPath)}
        >
          <CornerLeftUp size={14} aria-hidden="true" /> {t('work.composer.contextParent')}
        </button>
      ) : null}
      {entries.map((entry) => (
        <button
          key={entry.path}
          type="button"
          disabled={busy}
          onClick={() => (entry.is_dir ? setFolder(entry.path) : onPick(entry.path))}
        >
          {entry.is_dir ? (
            <Folder size={14} aria-hidden="true" />
          ) : (
            <FileText size={14} aria-hidden="true" />
          )}
          {entry.name}
        </button>
      ))}
      {failed ? <p role="alert">{t('work.composer.contextBrowseError')}</p> : null}
      {!failed && entries.length === 0 ? <p>{t('work.composer.contextNoFiles')}</p> : null}
    </div>
  );
};
