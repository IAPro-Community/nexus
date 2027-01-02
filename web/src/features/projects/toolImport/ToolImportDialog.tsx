import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, InlineAlert, Segmented, Spinner } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import { announceProjectsChanged } from '../../../shared/projectsChanged';
import type {
  Project,
  ToolFolder,
  ToolImportResult,
  ToolPreview,
  ToolSource,
} from '../../../types';
import { ToolImportFolder } from './ToolImportFolder';
import { ToolImportResults } from './ToolImportResults';
import {
  MAX_CONVERSATIONS,
  TOOL_NAMES,
  initialSelection,
  isFull,
  selectionCount,
  selectionItems,
  type ToolSelection,
} from './toolImportModel';
import { useFolderConversations } from './useFolderConversations';
import styles from './ToolImport.module.scss';

const words = (cause: unknown) => (cause instanceof Error ? cause.message : String(cause));

/** Chooses folders and conversations of other tools. Nothing is marked to run. */
export const ToolImportDialog: React.FC<{
  onClose: () => void;
  onDone: (projects: Project[], open: Project | null) => void;
}> = ({ onClose, onDone }) => {
  const { t } = useTranslation();
  const [preview, setPreview] = useState<ToolPreview | null>(null);
  const [selection, setSelection] = useState<ToolSelection>({ folders: [], conversations: [] });
  const [shown, setShown] = useState('');
  const [error, setError] = useState('');
  const [results, setResults] = useState<ToolImportResult[] | null>(null);
  const [projects, setProjects] = useState<Project[]>([]);
  const sending = useRef<AbortController | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const leaving = new AbortController();
    nexus.toolImport(leaving.signal).then(
      (next) => {
        if (leaving.signal.aborted) return;
        setPreview(next);
        setSelection(initialSelection(next));
      },
      (cause: unknown) => {
        if (!leaving.signal.aborted) setError(words(cause));
      },
    );
    return () => {
      leaving.abort();
      // What already began ends; the others do not start.
      sending.current?.abort();
    };
  }, []);

  const tools = asArray<ToolSource>(preview?.tools);
  const tool = tools.find((item) => item.id === shown) ?? tools[0];
  const folders = useMemo(() => asArray<ToolFolder>(tool?.folders), [tool]);
  const readable = preview?.conversations
    ? folders.filter((item) => !item.blocked).map((item) => item.path)
    : [];
  const conversations = useFolderConversations(readable);
  const count = selectionCount(selection);

  const close = () => {
    if (results || busy) onDone(projects, null);
    else onClose();
  };
  const bring = async () => {
    if (sending.current) return;
    const leaving = new AbortController();
    sending.current = leaving;
    setBusy(true);
    setError('');
    try {
      const answer = await nexus.bringFromTool(selectionItems(selection), leaving.signal);
      const items = asArray<ToolImportResult>(answer.items);
      const all = asArray<Project>(await nexus.listProjects().catch(() => []));
      if (leaving.signal.aborted) return;
      setProjects(all.filter((project) => items.some((item) => item.project_id === project.id)));
      setResults(items);
    } catch (cause) {
      if (!leaving.signal.aborted) setError(words(cause));
    } finally {
      sending.current = null;
      announceProjectsChanged();
      if (!leaving.signal.aborted) setBusy(false);
    }
  };

  const name = tool ? TOOL_NAMES[tool.id] : '';
  return (
    <Dialog open wide onClose={close} title={t('toolImport.title')}>
      <div className={styles.body}>
        {results ? (
          <ToolImportResults
            results={results}
            projects={projects}
            conversations={Object.values(conversations).flatMap((item) => asArray(item))}
            onOpen={(project) => onDone(projects, project)}
          />
        ) : (
          <>
            <p className={styles.hint}>{t('toolImport.intro')}</p>
            {tools.length > 1 ? (
              <Segmented
                ariaLabel={t('toolImport.tool')}
                value={tool?.id ?? ''}
                onChange={setShown}
                options={tools.map((item) => ({ value: item.id, label: TOOL_NAMES[item.id] }))}
              />
            ) : null}
            {!preview && !error ? <Spinner label={t('toolImport.loading')} /> : null}
            {tool?.status === 'unsupported' ? (
              <InlineAlert tone="warning">
                {t('toolImport.unsupported', { tool: name })}
              </InlineAlert>
            ) : null}
            {tool?.status === 'open_once' ? (
              <InlineAlert tone="warning">{t('toolImport.openOnce', { tool: name })}</InlineAlert>
            ) : null}
            {preview && !preview.conversations ? (
              <InlineAlert>{t('toolImport.foldersOnly')}</InlineAlert>
            ) : null}
            {tool?.status === 'ready' && folders.length === 0 ? (
              <p className={styles.hint}>{t('toolImport.empty', { tool: name })}</p>
            ) : null}
            {folders.length > 0 ? (
              <ul className={styles.folders} aria-label={t('toolImport.folders', { tool: name })}>
                {folders.map((folder) => (
                  <ToolImportFolder
                    key={`${folder.path}:${folder.blocked ?? ''}`}
                    folder={folder}
                    conversations={conversations[folder.path]}
                    withConversations={Boolean(preview?.conversations)}
                    selection={selection}
                    disabled={busy}
                    onChange={setSelection}
                  />
                ))}
              </ul>
            ) : null}
            {isFull(selection) ? (
              <p className={styles.hint} role="status">
                {t('toolImport.limit', { count: MAX_CONVERSATIONS })}
              </p>
            ) : null}
            {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
          </>
        )}
        <div className={`nx-dialog-actions ${styles.footer}`}>
          {results || count === 0 ? null : (
            // The other tool has choices that are not on screen.
            <span className={styles.chosen} role="status">
              {[
                selection.folders.length > 0
                  ? t('toolImport.folderCount', { count: selection.folders.length })
                  : '',
                selection.conversations.length > 0
                  ? t('toolImport.conversationCount', { count: selection.conversations.length })
                  : '',
              ]
                .filter(Boolean)
                .join(' · ')}
            </span>
          )}
          <Button onClick={close}>{results ? t('common.close') : t('common.cancel')}</Button>
          {results ? null : (
            <Button tone="brand" disabled={busy || count === 0} onClick={() => void bring()}>
              {busy ? t('toolImport.bringing') : t('toolImport.bring')}
            </Button>
          )}
        </div>
      </div>
    </Dialog>
  );
};
