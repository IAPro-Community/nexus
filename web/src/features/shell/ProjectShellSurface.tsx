import React, { useEffect, useState } from 'react';
import { TerminalPane } from '../../components/TerminalPane';
import { api } from '../../api';
import { useWorkspacePresentation } from '../../workspace/WorkspacePresentationProvider';
import { ShellStartupCommandModal } from './ShellStartupCommandModal';

export const ProjectShellSurface: React.FC<{
  surfaceId?: string;
  runtimeId: string;
  title?: string;
  liveTitleKey?: string;
  hostDefinitelyDead?: boolean;
  restoring?: boolean;
  startupCommand?: string;
  onSetStartupCommand?: (command: string) => void;
  onRuntimeChanged?: (title: string) => void | Promise<void>;
  onRestart?: () => void | Promise<void>;
}> = ({
  surfaceId,
  runtimeId,
  title = 'Project Shell',
  liveTitleKey,
  hostDefinitelyDead = false,
  restoring = false,
  startupCommand,
  onSetStartupCommand,
  onRuntimeChanged,
  onRestart,
}) => {
  const presentation = useWorkspacePresentation();
  const hideHeader = presentation.state.mode === 'DESKTOP' || presentation.state.mode === 'MOSAIC';
  const [startupModalOpen, setStartupModalOpen] = useState(false);

  useEffect(() => {
    if (!onSetStartupCommand || !surfaceId) return;
    const handler = (event: Event) => {
      const detail = (event as CustomEvent<{ surfaceId?: string }>).detail;
      if (detail?.surfaceId === surfaceId) {
        setStartupModalOpen(true);
      }
    };
    window.addEventListener('nexus:configure-shell-startup', handler);
    return () => window.removeEventListener('nexus:configure-shell-startup', handler);
  }, [onSetStartupCommand, surfaceId]);

  return (
    <div
      className="nx-agent-terminal-surface nx-project-shell-surface"
      data-runtime-id={runtimeId}
      data-chrome={hideHeader ? 'window' : 'full'}
    >
      <TerminalPane
        runtimeId={runtimeId}
        title={title}
        provider="shell"
        profile="local"
        hideHeader={hideHeader}
        liveTitleKey={liveTitleKey}
        hostDefinitelyDead={hostDefinitelyDead}
        restoring={restoring}
        startupCommand={startupCommand}
        onConfigureStartupCommand={
          onSetStartupCommand ? () => setStartupModalOpen(true) : undefined
        }
        onUpdateTitle={async (id, nextTitle) => {
          await api.updateRuntimeTitle(id, nextTitle);
          await onRuntimeChanged?.(nextTitle);
        }}
        onRestart={onRestart}
      />
      {onSetStartupCommand && (
        <ShellStartupCommandModal
          open={startupModalOpen}
          initialCommand={startupCommand}
          onSave={onSetStartupCommand}
          onClose={() => setStartupModalOpen(false)}
        />
      )}
    </div>
  );
};
