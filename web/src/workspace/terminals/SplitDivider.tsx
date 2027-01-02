import React, { type RefObject } from 'react';
import { useTranslation } from 'react-i18next';
import type { TerminalSplitOrientation } from '../presentation';
import splitStyles from '../TerminalSplit.module.scss';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';

const STEPS: Record<TerminalSplitOrientation, Record<string, number>> = {
  vertical: { ArrowRight: 0.05, ArrowLeft: -0.05 },
  horizontal: { ArrowDown: 0.05, ArrowUp: -0.05 },
};

/** Moves the border between two terminals, by pointer or by arrow keys. */
export const SplitDivider: React.FC<{
  areaRef: RefObject<HTMLDivElement | null>;
  orientation: TerminalSplitOrientation;
}> = ({ areaRef, orientation }) => {
  const { t } = useTranslation();
  const { state, setSplitRatio } = useWorkspacePresentation();
  const release = (event: React.PointerEvent<HTMLDivElement>) => {
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
  };
  return (
    <div
      className={splitStyles.divider}
      role="separator"
      aria-orientation={orientation}
      aria-label={t('workspace.resizeSplit')}
      aria-valuemin={20}
      aria-valuemax={80}
      aria-valuenow={Math.round(state.splitRatio * 100)}
      tabIndex={0}
      onPointerDown={(event) => {
        if (event.button !== 0) return;
        event.preventDefault();
        event.currentTarget.setPointerCapture(event.pointerId);
      }}
      onPointerMove={(event) => {
        if (!event.currentTarget.hasPointerCapture(event.pointerId)) return;
        const rect = areaRef.current?.getBoundingClientRect();
        if (!rect || !rect.width || !rect.height) return;
        setSplitRatio(
          orientation === 'vertical'
            ? (event.clientX - rect.left) / rect.width
            : (event.clientY - rect.top) / rect.height,
        );
      }}
      onPointerUp={(event) => {
        release(event);
        window.dispatchEvent(new Event('resize'));
      }}
      onPointerCancel={release}
      onKeyDown={(event) => {
        const step = STEPS[orientation][event.key];
        if (!step) return;
        event.preventDefault();
        setSplitRatio(state.splitRatio + step);
      }}
    />
  );
};
