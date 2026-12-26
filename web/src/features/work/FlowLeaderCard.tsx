import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Input, Select } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { nexusApi } from '../../nexus/api';
import type { Agent, FlowLeaderPolicy, WorkPlan } from '../../types';
import styles from './FlowEditor.module.scss';

/** The agent that follows the whole plan and receives the result of each step. */
export const FlowLeaderCard: React.FC<{
  planId: string;
  agents: Agent[];
  /** Saving creates a version of the plan, so pending edits go first. */
  blocked: boolean;
  onSaved: (plan: WorkPlan) => void;
}> = ({ planId, agents, blocked, onSaved }) => {
  const { t } = useTranslation();
  const [leader, setLeader] = useState<FlowLeaderPolicy | null>(null);
  const [failed, setFailed] = useState('');
  const [saved, setSaved] = useState(false);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let current = true;
    nexusApi
      .getFlowLeader(planId)
      .then((policy) => {
        if (current)
          setLeader({
            ...policy,
            role: policy.role?.trim() || 'orchestrator',
            strategy: policy.strategy || 'AUTO',
          });
      })
      .catch(() => {
        if (current) setFailed(t('flow.leader.unread'));
      });
    return () => {
      current = false;
    };
  }, [planId, t]);

  const change = (patch: Partial<FlowLeaderPolicy>) => {
    setSaved(false);
    setLeader((current) => (current ? { ...current, ...patch } : current));
  };
  const save = async () => {
    if (!leader) return;
    setBusy(true);
    setFailed('');
    try {
      const result = await nexusApi.setFlowLeader(planId, leader);
      onSaved(result.plan);
      setSaved(true);
    } catch (reason) {
      setFailed(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  };
  const choice = leader?.strategy === 'EXISTING' ? leader.preferred_agent_id || '' : '';

  return (
    <SettingsCard title={t('flow.leader.title')} hint={t('flow.leader.hint')}>
      {failed ? <InlineAlert tone="danger">{failed}</InlineAlert> : null}
      {leader ? (
        <div className={styles.fields}>
          <Select
            label={t('flow.leader.who')}
            value={leader.strategy === 'EXISTING' ? choice : leader.strategy}
            placeholder={t('flow.editing.chooseAgent')}
            onChange={(value) =>
              change(
                value === 'AUTO' || value === 'NONE'
                  ? { strategy: value, preferred_agent_id: undefined }
                  : { strategy: 'EXISTING', preferred_agent_id: value },
              )
            }
            options={[
              { value: 'AUTO', label: t('flow.execution.nexusChooses') },
              { value: 'NONE', label: t('flow.leader.none') },
              ...agents.map(({ id, name }) => ({ value: id, label: name })),
            ]}
          />
          {leader.strategy === 'NONE' ? null : (
            <label>
              {t('flow.editing.role')}
              <Input value={leader.role} onChange={(role) => change({ role })} />
            </label>
          )}
        </div>
      ) : null}
      {leader ? (
        <div className={styles.buttons}>
          <Button disabled={busy || blocked} onClick={() => void save()}>
            {t('flow.leader.save')}
          </Button>
          <span role="status">
            {blocked ? t('flow.leader.saveStepsFirst') : saved ? t('flow.leader.saved') : ''}
          </span>
        </div>
      ) : null}
    </SettingsCard>
  );
};
