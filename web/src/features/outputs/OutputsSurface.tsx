import React, { useRef, useState } from 'react';
import { FolderOpen, Images } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, SearchInput, Segmented } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { Agent } from '../../types';
import { FeatureTour } from '../work/FeatureTour';
import { OutputPreview } from './OutputPreview';
import { OutputsGallery } from './OutputsGallery';
import { ProjectFiles } from './ProjectFiles';
import { downloadFile, OUTPUT_KINDS, type OutputFilter, type OutputItem } from './outputsApi';
import styles from './OutputsSurface.module.scss';

export const OutputsSurface: React.FC<{ projectId: string; agents: Agent[] }> = ({
  projectId,
  agents,
}) => {
  const { t } = useTranslation();
  const [browsing, setBrowsing] = useState(false);
  const [kind, setKind] = useState<OutputFilter>('all');
  const [query, setQuery] = useState('');
  const [selected, setSelected] = useState<OutputItem | null>(null);

  const opener = useRef<Element | null>(null);

  const open = (item: OutputItem) => {
    opener.current = document.activeElement;
    setSelected(item);
  };
  // The dialog has no trigger of its own to give the focus back to.
  const close = () => {
    setSelected(null);
    window.setTimeout(() => {
      if (opener.current instanceof HTMLElement) opener.current.focus();
    }, 0);
  };

  const people = asArray<Agent>(agents);
  const author =
    selected?.origin === 'agent'
      ? people.find((agent) => agent.id === selected.agent_id)?.name || t('outputs.anAgent')
      : '';
  const download = (item: OutputItem, version?: number) => {
    downloadFile(projectId, item, version).catch(() =>
      toast.error(t('outputs.downloadFailed', { name: item.name })),
    );
  };

  return (
    <div className="nx-surface-scroll">
      <div className={styles.page} data-feature-tour-scope="outputs">
        <h1 className="nx-sr-only">{t('nav.outputs')}</h1>
        <div className={styles.toolbar} data-tour="outputs-toolbar">
          {browsing ? null : (
            <div className={styles.filters}>
              <Segmented
                ariaLabel={t('outputs.filterLabel')}
                value={kind}
                onChange={(value) => setKind(value as OutputFilter)}
                options={(['all', ...OUTPUT_KINDS] as const).map((id) => ({
                  value: id,
                  label: t(`outputs.filter.${id}`),
                }))}
              />
            </div>
          )}
          <div className={styles.search}>
            <SearchInput
              value={query}
              onChange={setQuery}
              placeholder={t('outputs.searchPlaceholder')}
            />
          </div>
          <Button
            onClick={() => {
              setBrowsing(!browsing);
              setQuery('');
            }}
          >
            {browsing ? (
              <Images size={15} aria-hidden="true" />
            ) : (
              <FolderOpen size={15} aria-hidden="true" />
            )}{' '}
            {t(browsing ? 'outputs.showResults' : 'outputs.showFolders')}
          </Button>
        </div>

        {browsing ? (
          <ProjectFiles
            key={projectId}
            projectId={projectId}
            query={query}
            onOpen={open}
            onDownload={download}
          />
        ) : (
          <OutputsGallery
            key={`${projectId}:${kind}`}
            projectId={projectId}
            agents={people}
            kind={kind}
            query={query}
            onOpen={open}
          />
        )}

        <p className={styles.note}>{t(browsing ? 'outputs.noteFolders' : 'outputs.note')}</p>
        <FeatureTour projectId={projectId} surface="outputs" />
        {selected ? (
          <OutputPreview
            projectId={projectId}
            item={selected}
            author={author}
            onDownload={download}
            onClose={close}
          />
        ) : null}
      </div>
    </div>
  );
};
