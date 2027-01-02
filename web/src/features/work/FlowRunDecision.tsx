import React, { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { asArray, asStringArray } from '../../lib/safeArray';
import { SettingsCard } from '../../shared/SettingsCard';
import type { HumanIntervention, InterventionOption } from '../../types';
import styles from './FlowEditor.module.scss';

/** The question that keeps the run stopped, with the answers it accepts. */
export const FlowRunDecision: React.FC<{
  question: HumanIntervention;
  canAnswer: boolean;
  busy: string;
  onDecide: (optionId: string) => void;
}> = ({ question, canAnswer, busy, onDecide }) => {
  const { t } = useTranslation();
  const options = asArray<InterventionOption>(question.options);
  const advice = asStringArray(question.recommended_actions);
  // The server explains in English; the situations people meet are translated.
  const known = `flowRun.reason.${question.reason_code}`;
  const translated = question.reason_code ? t(known, { defaultValue: '' }) : '';
  // The button that led here is gone, so the keyboard would start over.
  const card = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (document.activeElement === document.body) card.current?.focus({ preventScroll: true });
  }, [question.id]);
  return (
    <div ref={card} tabIndex={-1} className={styles.decision} data-intervention={question.id}>
      <SettingsCard title={t('flowRun.needsDecision')}>
        <div className={styles.fact}>
          {translated || question.question ? (
            <p>
              <strong>{translated || question.question}</strong>
            </p>
          ) : null}
          {question.context ? <p>{question.context}</p> : null}
          {!translated && question.impact ? <p>{question.impact}</p> : null}
          {!translated && advice.length ? (
            <ul>
              {advice.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          ) : null}
        </div>
        {canAnswer && options.length ? (
          <ul className={styles.answers}>
            {options.map((option) => {
              const hint = t(`flowRun.optionHint.${option.operation}`, { defaultValue: '' });
              const hintId = `${question.id}-${option.id}-hint`;
              return (
                <li key={option.id}>
                  <Button
                    tone={option === options[0] ? 'brand' : undefined}
                    aria-describedby={hint ? hintId : undefined}
                    data-mutation-action="resolve-intervention"
                    disabled={Boolean(busy)}
                    onClick={() => onDecide(option.id)}
                  >
                    {busy === `decide:${option.id}`
                      ? t('flowRun.answering')
                      : t(`flowRun.option.${option.operation}`, { defaultValue: option.label })}
                  </Button>
                  {hint ? <span id={hintId}>{hint}</span> : null}
                </li>
              );
            })}
          </ul>
        ) : null}
      </SettingsCard>
    </div>
  );
};
