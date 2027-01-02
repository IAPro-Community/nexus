import { useEffect, useState } from 'react';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';
import { afterLayout } from './terminalPanelModel';

/**
 * One mosaic tile shown over the others. It is only a view: the tiles keep
 * their sizes underneath, so going back restores the same mosaic. Moving to
 * another terminal (a notification, the radar) shows the mosaic again.
 */
export function useExpandedTile(mosaic: boolean, visibleIds: string[]) {
  const presentation = useWorkspacePresentation();
  const [chosen, setChosen] = useState('');
  const valid =
    mosaic &&
    visibleIds.length > 1 &&
    visibleIds.includes(chosen) &&
    presentation.state.activePtyViewId === chosen;
  const expandedId = valid ? chosen : '';

  useEffect(() => {
    if (!chosen || valid) return;
    setChosen('');
    afterLayout(() => undefined);
  }, [chosen, valid]);

  return {
    expandedId,
    toggle: (viewId: string) => {
      presentation.focus(viewId);
      setChosen(expandedId === viewId ? '' : viewId);
      afterLayout(() => undefined);
    },
  };
}
