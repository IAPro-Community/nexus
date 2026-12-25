import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, InlineAlert, Input } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { Project } from '../../types';

export const RenameProjectDialog: React.FC<{
  project: Project | null;
  onClose: () => void;
  onRenamed: (project: Project) => void;
}> = ({ project, onClose, onRenamed }) => {
  const { t } = useTranslation();
  const [value, setValue] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    setValue(project?.name || '');
    setError('');
  }, [project]);

  const save = async () => {
    if (!project) return;
    const name = value.trim();
    if (!name) {
      setError(t('rail.renameRequired'));
      return;
    }
    setBusy(true);
    setError('');
    try {
      onRenamed(await nexus.updateProject(project.id, { name }));
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : t('rail.renameError'));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog open={Boolean(project)} onClose={onClose} title={t('rail.renameTitle')}>
      <form
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
      >
        <label className="nx-field-label" htmlFor="project-rename-input">
          {t('rail.name')}
        </label>
        <Input
          id="project-rename-input"
          value={value}
          onChange={setValue}
          autoFocus
          maxLength={120}
        />
        {error && <InlineAlert tone="danger">{error}</InlineAlert>}
        <div className="nx-dialog-actions">
          <Button type="button" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" tone="brand" disabled={busy}>
            {t('rail.rename')}
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
