import React, { useCallback } from 'react';
import type { ContextMenuPoint } from '../../design-system';
import { WindowChromeMenu } from '../WindowChromeMenu';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { terminalMenuId } from './TerminalWindowMenu';

export interface CustomizeTarget {
  viewId: string;
  point: ContextMenuPoint;
}

/** Where the customization panel opens: the pointer, or the terminal's menu. */
export function customizeTarget(viewId: string, point?: ContextMenuPoint): CustomizeTarget {
  const rect = document.getElementById(terminalMenuId(viewId))?.getBoundingClientRect();
  return { viewId, point: point ?? { x: rect?.left ?? 8, y: (rect?.bottom ?? 0) + 6 } };
}

export const TerminalCustomizer: React.FC<{
  target: CustomizeTarget | null;
  onClose: () => void;
}> = ({ target, onClose }) => {
  const presentation = useWorkspacePresentation();
  const viewId = target?.viewId ?? '';
  const close = useCallback(() => {
    onClose();
    document.getElementById(terminalMenuId(viewId))?.focus();
  }, [onClose, viewId]);
  if (!target) return null;
  const win = presentation.state.windows[viewId];
  return (
    <WindowChromeMenu
      key={viewId}
      position={target.point}
      onClose={close}
      customTitle={win?.customTitle || ''}
      allowAiTitle={win?.allowAiTitle !== false}
      accent={win?.accent || ''}
      icon={win?.icon || ''}
      onPatch={(chrome) => presentation.patchChrome(viewId, chrome)}
    />
  );
};
