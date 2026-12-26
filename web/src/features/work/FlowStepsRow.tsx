import React from 'react';
import { ArrowRight } from 'lucide-react';
import { Badge } from '../../design-system';
import styles from './FlowStepsRow.module.scss';

export interface FlowStepCard {
  id: string;
  number: number;
  title: string;
  subtitle: string;
  badge: string;
  tone: 'default' | 'brand' | 'success' | 'warning' | 'danger';
}

/** The steps in the order they run. The chosen one is detailed below. */
export const FlowStepsRow: React.FC<{
  steps: FlowStepCard[];
  selectedId?: string;
  label: string;
  onSelect: (id: string) => void;
}> = ({ steps, selectedId, label, onSelect }) => (
  <ol className={styles.row} aria-label={label}>
    {steps.map((step, index) => (
      <li key={step.id}>
        {index > 0 ? <ArrowRight size={16} aria-hidden="true" /> : null}
        <button
          type="button"
          data-flow-step={step.id}
          aria-current={step.id === selectedId ? 'step' : undefined}
          onClick={() => onSelect(step.id)}
        >
          <strong>
            {step.number}. {step.title}
          </strong>
          {step.subtitle ? <span>{step.subtitle}</span> : null}
          <Badge tone={step.tone}>{step.badge}</Badge>
        </button>
      </li>
    ))}
  </ol>
);
