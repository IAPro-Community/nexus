import React, { useState } from 'react';
import { Scissors, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog, Input, Select, Textarea } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { SettingsCard } from '../../shared/SettingsCard';
import type { Agent } from '../../types';
import styles from './FlowEditor.module.scss';
import type { FlowStepModel } from './flowModel';
import { FlowStepAccount } from './FlowStepAccount';
import { stepChanges, type NumberedStep } from './flowStepView';

const lines = (value: string) => value.split('\n');
const joined = (value: string[]) => value.join('\n');

/** Everything that can be changed in one step. Nothing is sent until saved. */
export const FlowStepEditor: React.FC<{
  current: NumberedStep;
  steps: NumberedStep[];
  agents: Agent[];
  previous: FlowStepModel | null;
  onChange: (patch: Partial<FlowStepModel>) => void;
  onSplit: () => void;
  onRemove: () => void;
  onClose: () => void;
}> = ({ current, steps, agents, previous, onChange, onSplit, onRemove, onClose }) => {
  const { t } = useTranslation();
  const [removing, setRemoving] = useState(false);
  const { step } = current;
  const dependencies = asArray<string>(step.dependencies);
  const others = steps.filter((item) => item.step.id !== step.id);
  const changes = previous ? stepChanges(previous, step) : [];
  const list = (field: 'acceptanceCriteria' | 'verificationRequirements' | 'relevantPaths') => ({
    value: joined(step[field]),
    onChange: (value: string) => onChange({ [field]: value ? lines(value) : [] }),
  });
  const setAgent = (value: string) => {
    if (value === 'AUTO' || value === 'CREATE')
      onChange({ assignmentStrategy: value, agentId: undefined });
    else onChange({ assignmentStrategy: 'EXISTING', agentId: value });
  };

  return (
    <SettingsCard title={t('flow.editing.title', { n: current.number })}>
      <div className={styles.fields} data-flow-step-editor={step.id}>
        <label data-wide>
          {t('flow.editing.name')}
          <Input value={step.title} onChange={(title) => onChange({ title })} />
        </label>
        <label data-wide>
          {t('flow.step.goal')}
          <Textarea rows={4} value={step.goal} onChange={(goal) => onChange({ goal })} />
        </label>
        <label>
          {t('flow.step.done')}
          <Textarea rows={4} {...list('acceptanceCriteria')} />
          <small>{t('flow.editing.onePerLine')}</small>
        </label>
        <label>
          {t('flow.step.checks')}
          <Textarea rows={4} {...list('verificationRequirements')} />
          <small>{t('flow.editing.onePerLine')}</small>
        </label>
        <Select
          label={t('flow.execution.agent')}
          value={
            step.assignmentStrategy === 'EXISTING' ? step.agentId || '' : step.assignmentStrategy
          }
          placeholder={t('flow.editing.chooseAgent')}
          onChange={setAgent}
          options={[
            { value: 'AUTO', label: t('flow.execution.nexusChooses') },
            { value: 'CREATE', label: t('flow.editing.createAgent') },
            ...agents.map(({ id, name }) => ({ value: id, label: name })),
          ]}
        />
        {step.assignmentStrategy === 'EXISTING' ? null : (
          <label>
            {t('flow.editing.role')}
            <Input value={step.role} onChange={(role) => onChange({ role })} />
          </label>
        )}
        <FlowStepAccount step={step} onChange={onChange} />
        {others.length ? (
          <fieldset data-wide>
            <legend>{t('flow.editing.after')}</legend>
            {others.map(({ step: other, number }) => (
              <label key={other.id}>
                <input
                  type="checkbox"
                  checked={dependencies.includes(other.id)}
                  onChange={(event) =>
                    onChange({
                      dependencies: event.target.checked
                        ? [...dependencies, other.id]
                        : dependencies.filter((id) => id !== other.id),
                    })
                  }
                />
                {number}. {other.title}
              </label>
            ))}
          </fieldset>
        ) : null}
        <label>
          {t('flow.step.paths')}
          <Textarea rows={3} {...list('relevantPaths')} />
          <small>{t('flow.editing.onePerLine')}</small>
        </label>
        <label>
          {t('flow.editing.skills')}
          <Textarea
            rows={3}
            value={joined(step.skillIds.length ? step.skillIds : step.maestroSkills)}
            onChange={(value) => {
              const skillIds = value ? lines(value) : [];
              onChange({ skillIds, maestroSkills: skillIds });
            }}
          />
          <small>{t('flow.editing.skillsHint')}</small>
        </label>
      </div>
      {previous ? (
        <details className={styles.more}>
          <summary>{t('flow.editing.compare')}</summary>
          {changes.length ? (
            <dl>
              {changes.map((change) => (
                <React.Fragment key={change.field}>
                  <dt>{t(`flow.editing.field.${change.field}`)}</dt>
                  <dd>
                    <span>{t('flow.editing.before')}</span> {change.before || '—'}
                  </dd>
                  <dd>
                    <span>{t('flow.editing.now')}</span> {change.now || '—'}
                  </dd>
                </React.Fragment>
              ))}
            </dl>
          ) : (
            <p>{t('flow.editing.noChanges')}</p>
          )}
        </details>
      ) : null}
      <div className={styles.buttons}>
        <Button tone="brand" onClick={onClose}>
          {t('flow.editing.close')}
        </Button>
        <Button onClick={onSplit}>
          <Scissors size={14} aria-hidden="true" /> {t('flow.editing.split')}
        </Button>
        <Button tone="danger" onClick={() => setRemoving(true)}>
          <Trash2 size={14} aria-hidden="true" /> {t('flow.editing.remove')}
        </Button>
      </div>
      <ConfirmDialog
        open={removing}
        title={t('flow.editing.remove')}
        description={t('flow.editing.removeConfirm', { title: step.title })}
        confirmLabel={t('flow.editing.remove')}
        onCancel={() => setRemoving(false)}
        onConfirm={() => {
          setRemoving(false);
          onRemove();
        }}
      />
    </SettingsCard>
  );
};
