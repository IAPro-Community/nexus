import React, { useEffect, useMemo, useState } from 'react';
import {
  Bot,
  Command,
  CornerDownLeft,
  FolderKanban,
  Gauge,
  Hand,
  MessageSquare,
  PanelsTopLeft,
  Square,
  Workflow,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Dialog, SearchInput } from '../../design-system';
import { useCompactViewport } from '../../shared/useCompactViewport';
import { SCOPES, filterCommands, type NexusCommand, type NexusCommandKind } from './registry';
import styles from './CommandPalette.module.scss';

/** More rows than this are a reason to type, not to scroll. */
const SHOWN = 60;

const ICONS: Record<NexusCommandKind, React.ElementType> = {
  action: Command,
  agent: Bot,
  conversation: MessageSquare,
  mission: Workflow,
  project: FolderKanban,
  resource: Gauge,
  surface: PanelsTopLeft,
};

/** Finds anything by name, in every project, and runs commands. */
export const CommandPalette: React.FC<{
  open: boolean;
  onClose: () => void;
  commands: NexusCommand[];
}> = ({ open, onClose, commands }) => {
  const { t } = useTranslation();
  const phone = useCompactViewport();
  const [query, setQuery] = useState('');
  const [active, setActive] = useState(0);
  const filtered = useMemo(() => filterCommands(commands, query), [commands, query]);
  const shown = filtered.slice(0, SHOWN);
  // Commands can change while the palette is open (agent removal, project
  // switch). Never execute a stale index from the previous result set.
  const safeActive = Math.min(active, Math.max(0, shown.length - 1));
  const prefix = SCOPES.find((scope) => scope.prefix === query[0]);
  const scopes = SCOPES.filter(({ kind }) =>
    commands.some((command) => (command.kind ?? 'action') === kind),
  );
  useEffect(() => {
    if (open) {
      setQuery('');
      setActive(0);
    }
  }, [open]);
  useEffect(() => setActive(0), [query]);
  const execute = (command: NexusCommand | undefined) => {
    if (!command) return;
    command.run();
    onClose();
  };
  const scopeTo = (next: string) => {
    const words = prefix ? query.slice(1) : query;
    setQuery(prefix?.prefix === next ? words : next + words);
  };
  return (
    <Dialog open={open} onClose={onClose} title={t('commands.title')} wide full={phone}>
      <div
        className={`nx-command-palette ${styles.palette}`}
        onKeyDown={(event) => {
          if (event.key === 'ArrowDown') {
            event.preventDefault();
            setActive((value) => Math.min(Math.max(0, shown.length - 1), value + 1));
          } else if (event.key === 'ArrowUp') {
            event.preventDefault();
            setActive((value) => Math.max(0, value - 1));
          } else if (event.key === 'Enter' && event.target instanceof HTMLInputElement) {
            event.preventDefault();
            if (!event.nativeEvent.isComposing) execute(shown[safeActive]);
          }
        }}
      >
        <SearchInput
          value={query}
          onChange={setQuery}
          placeholder={t('commands.placeholder')}
          autoFocus
        />
        <div className={styles.scopes} role="group" aria-label={t('commands.searchScopes')}>
          {scopes.map((scope) => (
            <button
              key={scope.kind}
              type="button"
              aria-pressed={prefix?.kind === scope.kind}
              onClick={() => scopeTo(scope.prefix)}
            >
              <kbd aria-hidden="true">{scope.prefix}</kbd> {t(scope.labelKey)}
            </button>
          ))}
        </div>
        <div
          className={`nx-command-list ${styles.list}`}
          role="listbox"
          aria-label={t('commands.available')}
        >
          {shown.map((command, index) => {
            const Icon = command.urgent
              ? Hand
              : command.stops
                ? Square
                : ICONS[command.kind ?? 'action'];
            return (
              <button
                type="button"
                role="option"
                aria-selected={index === safeActive}
                data-active={index === safeActive ? 'true' : 'false'}
                data-kind={command.kind ?? 'action'}
                data-urgent={command.urgent || undefined}
                data-stops={command.stops || undefined}
                key={command.id}
                onMouseEnter={() => setActive(index)}
                onClick={() => execute(command)}
              >
                <span className="nx-command-icon">
                  <Icon size={15} aria-hidden="true" />
                </span>
                <span className="nx-command-copy">
                  <strong>{command.label}</strong>
                  <small>{command.description || command.group}</small>
                </span>
                <span className={`nx-command-meta ${styles.meta}`}>
                  {command.shortcut || command.group}
                  {index === safeActive && <CornerDownLeft size={12} aria-hidden="true" />}
                </span>
              </button>
            );
          })}
        </div>
        <p className={styles.count} role="status">
          {shown.length === 0
            ? t('commands.none')
            : filtered.length > shown.length
              ? t('commands.moreResults', { shown: shown.length, total: filtered.length })
              : ''}
        </p>
      </div>
    </Dialog>
  );
};
