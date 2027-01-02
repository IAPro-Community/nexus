import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, EmptyState, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { ComposerSkillCatalogItem, GitDiffFile } from '../../types';
import {
  SUPPORTED_HARNESS_PROFILES,
  resolveHarnessProfile,
  type HarnessCommand,
  type HarnessId,
  type HarnessShortcut,
} from './terminalProfiles';
import { TerminalOwnCommands } from './TerminalOwnCommands';
import styles from './TerminalCommandSheet.module.scss';

type SheetTab = 'commands' | 'shortcuts' | 'skills' | 'files';
const SHEET_TABS: readonly SheetTab[] = ['commands', 'shortcuts', 'skills', 'files'];

/** Mobile palette exposing every supported harness, quick commands, skills, and changed files. */
export const TerminalCommandSheet: React.FC<{
  open: boolean;
  onClose: () => void;
  provider?: string;
  projectId: string;
  canSendDirect: boolean;
  typing: boolean;
  onInsert: (text: string) => void;
  onSendCommand: (command: string) => void;
  onRunShortcut: (shortcut: HarnessShortcut) => void;
  onSelectHarness?: (harness: HarnessId) => void;
}> = ({
  open,
  onClose,
  provider,
  projectId,
  canSendDirect,
  typing,
  onInsert,
  onSendCommand,
  onRunShortcut,
  onSelectHarness,
}) => {
  const { t } = useTranslation();
  const baseId = useId();
  const tabRefs = useRef<Partial<Record<SheetTab, HTMLButtonElement | null>>>({});
  const initialHarness = resolveHarnessProfile(provider).id;
  const [selectedHarness, setSelectedHarness] = useState<HarnessId>(initialHarness);
  const [tab, setTab] = useState<SheetTab>('commands');
  const [query, setQuery] = useState('');
  const [skills, setSkills] = useState<ComposerSkillCatalogItem[] | null>(null);
  const [files, setFiles] = useState<GitDiffFile[] | null>(null);
  const [skillsLoading, setSkillsLoading] = useState(false);
  const [filesLoading, setFilesLoading] = useState(false);

  // Reset cached project resources when switching projects.
  useEffect(() => {
    setSkills(null);
    setFiles(null);
    setSkillsLoading(false);
    setFilesLoading(false);
  }, [projectId]);

  useEffect(() => {
    if (!open) return;
    setSelectedHarness(initialHarness);
    setFiles(null);
  }, [initialHarness, open]);

  useEffect(() => {
    if (!open || !projectId) return;
    let active = true;
    if (tab === 'skills' && skills === null) {
      setSkillsLoading(true);
      void nexus
        .listComposerSkillCatalog(projectId)
        .then((result) => {
          if (active) setSkills(asArray<ComposerSkillCatalogItem>(result));
        })
        .catch(() => {
          if (active) setSkills([]);
        })
        .finally(() => {
          if (active) setSkillsLoading(false);
        });
    } else if (tab === 'files' && files === null) {
      setFilesLoading(true);
      void nexus
        .getProjectGitDiff(projectId)
        .then((result) => {
          if (active) setFiles(asArray<GitDiffFile>(result?.files));
        })
        .catch(() => {
          if (active) setFiles([]);
        })
        .finally(() => {
          if (active) setFilesLoading(false);
        });
    }
    return () => {
      active = false;
    };
  }, [files, open, projectId, skills, tab]);

  const loading = (tab === 'skills' && skillsLoading) || (tab === 'files' && filesLoading);
  const profile = resolveHarnessProfile(selectedHarness);
  const commands = asArray<HarnessCommand>(profile.commands);
  const needle = query.trim().toLowerCase();

  const filteredCommands = useMemo(
    () =>
      commands.filter(
        (cmd) =>
          !needle ||
          cmd.text.toLowerCase().includes(needle) ||
          t(cmd.descriptionKey).toLowerCase().includes(needle),
      ),
    [commands, needle, t],
  );

  const filteredShortcuts = useMemo(
    () =>
      profile.shortcuts.filter(
        (shortcut) =>
          !needle ||
          shortcut.label.toLowerCase().includes(needle) ||
          t(shortcut.descriptionKey).toLowerCase().includes(needle),
      ),
    [needle, profile.shortcuts, t],
  );

  const filteredSkills = useMemo(
    () =>
      asArray<ComposerSkillCatalogItem>(skills).filter(
        (skill) =>
          !needle ||
          (skill.name || '').toLowerCase().includes(needle) ||
          (skill.id || '').toLowerCase().includes(needle) ||
          (skill.description || '').toLowerCase().includes(needle),
      ),
    [needle, skills],
  );

  const filteredFiles = useMemo(
    () =>
      asArray<GitDiffFile>(files).filter(
        (file) => !needle || (file.path || '').toLowerCase().includes(needle),
      ),
    [files, needle],
  );

  const handleTabKeyDown = (event: React.KeyboardEvent, index: number) => {
    if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return;
    event.preventDefault();
    const delta = event.key === 'ArrowRight' ? 1 : -1;
    const nextTab = SHEET_TABS[(index + delta + SHEET_TABS.length) % SHEET_TABS.length];
    setTab(nextTab);
    tabRefs.current[nextTab]?.focus();
  };

  const pickInsert = (text: string) => {
    onInsert(text);
    onClose();
  };

  const pickSend = (text: string) => {
    onSendCommand(text);
    onClose();
  };

  const pickShortcut = (shortcut: HarnessShortcut) => {
    onRunShortcut(shortcut);
    onClose();
  };

  return (
    <Dialog open={open} full title={t('mobile.commandsSheet.title')} onClose={onClose}>
      <div className={styles.sheet}>
        <div
          className={styles.harnessBar}
          role="group"
          aria-label={t('mobile.commandsSheet.harnessesLabel')}
        >
          {SUPPORTED_HARNESS_PROFILES.map((entry) => (
            <button
              key={entry.id}
              type="button"
              className={styles.harnessChip}
              aria-pressed={selectedHarness === entry.id}
              onClick={() => {
                setSelectedHarness(entry.id);
                onSelectHarness?.(entry.id);
              }}
            >
              {entry.name}
            </button>
          ))}
        </div>
        <input
          type="search"
          className={styles.search}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t('mobile.commandsSheet.searchPlaceholder')}
          aria-label={t('mobile.commandsSheet.searchPlaceholder')}
        />
        <div className={styles.tabs} role="tablist" aria-label={t('mobile.commandsSheet.title')}>
          {SHEET_TABS.map((id, index) => (
            <button
              key={id}
              ref={(el) => {
                tabRefs.current[id] = el;
              }}
              id={`${baseId}-tab-${id}`}
              type="button"
              role="tab"
              className={styles.tab}
              aria-selected={tab === id}
              aria-controls={`${baseId}-panel`}
              tabIndex={tab === id ? 0 : -1}
              onKeyDown={(event) => handleTabKeyDown(event, index)}
              onClick={() => setTab(id)}
            >
              {t(`mobile.commandsSheet.tab.${id}`)}
            </button>
          ))}
        </div>
        <div
          id={`${baseId}-panel`}
          role="tabpanel"
          aria-labelledby={`${baseId}-tab-${tab}`}
          className={styles.body}
        >
          {loading ? <Spinner /> : null}
          {!loading && tab === 'commands' ? (
            <TerminalOwnCommands
              needle={needle}
              canSendDirect={canSendDirect}
              onInsert={pickInsert}
              onSend={pickSend}
            />
          ) : null}
          {!loading && tab === 'commands' ? (
            filteredCommands.length === 0 ? (
              <EmptyState title={t('mobile.commandsSheet.empty')} />
            ) : (
              <ul className={styles.list}>
                {filteredCommands.map((cmd) => (
                  <li key={cmd.text} className={styles.row}>
                    <div className={styles.rowMeta}>
                      <code>{cmd.text.trim()}</code>
                      <span>{t(cmd.descriptionKey)}</span>
                    </div>
                    <div className={styles.rowActions}>
                      <Button onClick={() => pickInsert(cmd.text)}>
                        {t('mobile.commandsSheet.insert')}
                      </Button>
                      {cmd.canSendDirect ? (
                        <Button
                          tone="brand"
                          disabled={!canSendDirect}
                          onClick={() => pickSend(cmd.text)}
                        >
                          {t('mobile.commandsSheet.send')}
                        </Button>
                      ) : null}
                    </div>
                  </li>
                ))}
              </ul>
            )
          ) : null}
          {!loading && tab === 'shortcuts' ? (
            filteredShortcuts.length === 0 ? (
              <EmptyState title={t('mobile.commandsSheet.empty')} />
            ) : (
              <div className={styles.shortcutGrid}>
                {filteredShortcuts.map((shortcut) => (
                  <button
                    key={shortcut.id}
                    type="button"
                    className={styles.shortcutBtn}
                    disabled={!typing}
                    onClick={() => pickShortcut(shortcut)}
                  >
                    <strong>{shortcut.label}</strong>
                    <span>{t(shortcut.descriptionKey)}</span>
                  </button>
                ))}
              </div>
            )
          ) : null}
          {!loading && tab === 'skills' ? (
            filteredSkills.length === 0 ? (
              <EmptyState title={t('mobile.commandsSheet.emptySkills')} />
            ) : (
              <ul className={styles.list}>
                {filteredSkills.map((skill) => {
                  const token = asArray<string>(skill.triggers)[0] || skill.id || skill.name;
                  return (
                    <li key={skill.id || skill.name} className={styles.row}>
                      <div className={styles.rowMeta}>
                        <code>{skill.name || skill.id}</code>
                        {skill.description ? <span>{skill.description}</span> : null}
                      </div>
                      <div className={styles.rowActions}>
                        <Button onClick={() => pickInsert(`${token} `)}>
                          {t('mobile.commandsSheet.insert')}
                        </Button>
                      </div>
                    </li>
                  );
                })}
              </ul>
            )
          ) : null}
          {!loading && tab === 'files' ? (
            filteredFiles.length === 0 ? (
              <EmptyState title={t('mobile.commandsSheet.emptyFiles')} />
            ) : (
              <ul className={styles.list}>
                {filteredFiles.map((file) => (
                  <li key={file.path} className={styles.row}>
                    <div className={styles.rowMeta}>
                      <code>{file.path}</code>
                    </div>
                    <div className={styles.rowActions}>
                      <Button onClick={() => pickInsert(`${profile.attachPrefix}${file.path} `)}>
                        {t('mobile.commandsSheet.insert')}
                      </Button>
                    </div>
                  </li>
                ))}
              </ul>
            )
          ) : null}
        </div>
      </div>
    </Dialog>
  );
};

export default TerminalCommandSheet;
