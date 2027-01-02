import { memo } from 'react';
import { Handle, Position, type Node, type NodeProps } from '@xyflow/react';
import { CircleCheck, CircleDot } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import type { FlowStepModel } from './flowModel';
import styles from './FlowCanvas.module.scss';

export type FlowTaskNodeData = { step: FlowStepModel; selected: boolean };

export const FlowTaskNode = memo(({ data }: NodeProps<Node<FlowTaskNodeData, 'task'>>) => {
  const { t } = useTranslation();
  const { step, selected } = data;
  return (
    <article className={styles.node} data-selected={selected ? 'true' : 'false'}>
      <Handle
        type="target"
        position={Position.Left}
        aria-hidden="true"
        title={t('flow.node.connectTo', { title: step.title })}
      />
      <div className={styles.nodeTitle}>
        {step.status === 'VERIFIED' ? <CircleCheck size={13} /> : <CircleDot size={13} />}
        <strong>{step.title || step.id}</strong>
      </div>
      {step.role ? <small>{step.role}</small> : null}
      <Handle
        type="source"
        position={Position.Right}
        aria-hidden="true"
        title={t('flow.node.connectFrom', { title: step.title })}
      />
    </article>
  );
});
