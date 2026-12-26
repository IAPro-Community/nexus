import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, InlineAlert, Input } from '../../design-system';
import type { AgentGroupDraft } from './useAgentGroups';

const empty: AgentGroupDraft = { name: '', task: '', worktree: '', feature: '' };

export const CreateGroupDialog: React.FC<{
  open: boolean;
  onClose: () => void;
  onCreate: (draft: AgentGroupDraft) => Promise<void>;
}> = ({ open, onClose, onCreate }) => {
  const { t } = useTranslation();
  const [draft, setDraft] = useState(empty);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (field: keyof AgentGroupDraft) => (value: string) =>
    setDraft((current) => ({ ...current, [field]: value }));

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!draft.name.trim() || busy) return;
    setBusy(true);
    setError('');
    try {
      await onCreate({
        name: draft.name.trim(),
        task: draft.task.trim(),
        worktree: draft.worktree.trim(),
        feature: draft.feature.trim(),
      });
      setDraft(empty);
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog open={open} onClose={onClose} title={t('agents.groupsCreate')}>
      <form className="nx-form-stack" onSubmit={(event) => void submit(event)}>
        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        <label>
          {t('agents.groupsName')}
          <Input value={draft.name} onChange={set('name')} autoFocus maxLength={120} />
        </label>
        <label>
          {t('agents.groupsTask')}
          <Input value={draft.task} onChange={set('task')} />
        </label>
        <label>
          {t('agents.groupsWorktree')}
          <Input value={draft.worktree} onChange={set('worktree')} />
        </label>
        <label>
          {t('agents.groupsFeature')}
          <Input value={draft.feature} onChange={set('feature')} />
        </label>
        <div className="nx-dialog-actions">
          <Button onClick={onClose}>{t('common.cancel')}</Button>
          <Button type="submit" tone="brand" disabled={!draft.name.trim() || busy}>
            {t('agents.groupsCreate')}
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
