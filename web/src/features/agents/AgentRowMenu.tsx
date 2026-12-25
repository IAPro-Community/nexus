import React from 'react';
import {
  ChevronDown,
  ChevronUp,
  EyeOff,
  Layers3,
  MessageSquareText,
  MoreHorizontal,
  Settings2,
  Square,
  Trash2,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu, IconButton } from '../../design-system';
import type { Agent, AgentGroup } from '../../types';
import { parkingHintKey } from './agentParkingModel';
import styles from '../../shared/rowMenu.module.scss';

export interface AgentRowActions {
  onStop: (agent: Agent) => void;
  onPrepareTask: (agent: Agent) => void;
  onInspect: (agent: Agent) => void;
  onHideTerminal: (agent: Agent) => void;
  onConfigure: (agent: Agent) => void;
  onRemove: (agent: Agent) => void;
  onAssignGroup: (agent: Agent, groupId: string) => void;
  onMove: (group: AgentGroup, agent: Agent, delta: -1 | 1) => void;
}

/** Everything a row can do beyond opening the terminal. */
export const AgentRowMenu: React.FC<{
  agent: Agent;
  name: string;
  groups: AgentGroup[];
  canStop: boolean;
  terminalOpen: boolean;
  busy: boolean;
  actions: AgentRowActions;
}> = ({ agent, name, groups, canStop, terminalOpen, busy, actions }) => {
  const { t } = useTranslation();
  const group = groups.find((candidate) => candidate.agent_ids.includes(agent.id));
  const position = group?.agent_ids.indexOf(agent.id) ?? -1;

  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <IconButton
          className={styles.trigger}
          label={t('agents.moreNamed', { name })}
          disabled={busy}
          data-tour="agent-timeline-entry"
        >
          <MoreHorizontal size={16} aria-hidden="true" />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          className={styles.menu}
          align="end"
          sideOffset={4}
          collisionPadding={8}
        >
          <DropdownMenu.Item className={styles.item} onSelect={() => actions.onPrepareTask(agent)}>
            <MessageSquareText size={15} aria-hidden="true" /> {t('agents.prepareTask')}
          </DropdownMenu.Item>
          <DropdownMenu.Item className={styles.item} onSelect={() => actions.onInspect(agent)}>
            <Layers3 size={15} aria-hidden="true" /> {t('director.open')}
          </DropdownMenu.Item>
          <DropdownMenu.Item className={styles.item} onSelect={() => actions.onConfigure(agent)}>
            <Settings2 size={15} aria-hidden="true" /> {t('agents.configure')}
          </DropdownMenu.Item>
          {terminalOpen ? (
            <DropdownMenu.Item
              className={styles.item}
              title={t(parkingHintKey('hide'))}
              onSelect={() => actions.onHideTerminal(agent)}
            >
              <EyeOff size={15} aria-hidden="true" /> {t('agents.parking.hide')}
            </DropdownMenu.Item>
          ) : null}

          {groups.length > 0 ? (
            <>
              <DropdownMenu.Separator className={styles.separator} />
              <DropdownMenu.Label className={styles.label}>
                {t('agents.groupsAssign')}
              </DropdownMenu.Label>
              <DropdownMenu.RadioGroup
                value={group?.id ?? ''}
                onValueChange={(groupId) => actions.onAssignGroup(agent, groupId)}
              >
                {[{ id: '', name: t('agents.groupsUngrouped') }, ...groups].map((option) => (
                  <DropdownMenu.RadioItem key={option.id} value={option.id} className={styles.item}>
                    <span className={styles.radio} aria-hidden="true" /> {option.name}
                  </DropdownMenu.RadioItem>
                ))}
              </DropdownMenu.RadioGroup>
            </>
          ) : null}
          {group && group.agent_ids.length > 1 ? (
            <>
              <DropdownMenu.Item
                className={styles.item}
                disabled={position <= 0}
                onSelect={() => actions.onMove(group, agent, -1)}
              >
                <ChevronUp size={15} aria-hidden="true" /> {t('agents.groupsMoveUp')}
              </DropdownMenu.Item>
              <DropdownMenu.Item
                className={styles.item}
                disabled={position >= group.agent_ids.length - 1}
                onSelect={() => actions.onMove(group, agent, 1)}
              >
                <ChevronDown size={15} aria-hidden="true" /> {t('agents.groupsMoveDown')}
              </DropdownMenu.Item>
            </>
          ) : null}

          <DropdownMenu.Separator className={styles.separator} />
          {canStop ? (
            <DropdownMenu.Item className={styles.item} onSelect={() => actions.onStop(agent)}>
              <Square size={15} aria-hidden="true" /> {t('agents.stop')}
            </DropdownMenu.Item>
          ) : null}
          <DropdownMenu.Item
            className={styles.item}
            data-tone="danger"
            onSelect={() => actions.onRemove(agent)}
          >
            <Trash2 size={15} aria-hidden="true" /> {t('agents.remove')}
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};
