import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, Dialog, InlineAlert, Input, Segmented, Select } from '../../design-system';
import { asStringArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { Project } from '../../types';
import { directSchedulerContext } from '../work/directSessionModel';
import styles from './ProjectSettingsDialog.module.scss';

/** The policies the scheduler applies; any other value behaves as BALANCED. */
const POLICIES = ['BALANCED', 'PRESERVE_QUOTA'];

/** Preferences Nexus keeps about a project. Nothing here touches the repository. */
export const ProjectSettingsDialog: React.FC<{
  project: Project;
  onClose: () => void;
  onSaved: (project: Project) => void;
}> = ({ project, onClose, onSaved }) => {
  const { t } = useTranslation();
  const [name, setName] = useState(project.name);
  const [branch, setBranch] = useState(project.default_branch || '');
  const current = directSchedulerContext(project.resource_policy);
  const [policy, setPolicy] = useState(current.policy);
  // A preferred provider is set elsewhere: it is shown, and kept unless replaced.
  const policies = POLICIES.includes(current.policy) ? POLICIES : [...POLICIES, current.policy];
  const [branches, setBranches] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    nexus.getProjectBranches(project.id).then(
      (result) => active && setBranches(asStringArray(result.branches)),
      // A project without Git can still be configured.
      () => undefined,
    );
    return () => {
      active = false;
    };
  }, [project.id]);

  const save = async () => {
    setBusy(true);
    setError('');
    const nextBranch = branch.trim();
    try {
      const updated = await nexus.updateProject(project.id, {
        name: name.trim() || project.name,
        ...(nextBranch && nextBranch !== project.default_branch
          ? { default_branch: nextBranch }
          : {}),
        ...(policy === current.policy ? {} : { resource_policy: policy }),
      });
      onSaved(updated);
      toast.success(t('projectManager.saved'));
      onClose();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
      setBusy(false);
    }
  };

  return (
    <Dialog
      open
      onClose={onClose}
      title={t('projectManager.configNamed', { name: project.name || project.id })}
    >
      <div className="nx-form-stack">
        <label>
          {t('projectManager.addName')}
          <Input value={name} onChange={setName} placeholder={project.name} />
        </label>
        <label>
          {t('projectManager.branch')}
          {branches.length > 0 ? (
            <Select
              aria-label={t('projectManager.branch')}
              value={branch}
              onChange={setBranch}
              options={[...new Set([project.default_branch || '', ...branches])].map((value) => ({
                value,
                label: value || t('git.branchUnknown'),
              }))}
            />
          ) : (
            <Input value={branch} onChange={setBranch} placeholder={t('git.branchUnknown')} mono />
          )}
        </label>
        <div className={styles.field}>
          <span>{t('projectManager.resourcePolicy')}</span>
          <Segmented
            options={policies.map((value) => ({
              value,
              label: t(`projectManager.policy.${value}`, { provider: current.preferProvider }),
            }))}
            value={policy}
            onChange={setPolicy}
            ariaLabel={t('projectManager.resourcePolicy')}
          />
        </div>
        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        <div className="nx-dialog-actions">
          <Button onClick={onClose}>{t('common.cancel')}</Button>
          <Button tone="brand" disabled={busy} onClick={() => void save()}>
            {busy ? t('projectManager.saving') : t('projectManager.saveChanges')}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
