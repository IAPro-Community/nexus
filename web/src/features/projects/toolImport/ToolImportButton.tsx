import React, { useEffect, useState } from 'react';
import { Import } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import { useSessionRole } from '../../../shared/useSessionRole';
import type { Project, ToolSource } from '../../../types';
import { ToolImportDialog } from './ToolImportDialog';
import styles from './ToolImport.module.scss';

/**
 * Offers what Herdr and Orca have on this computer. It is not shown where there
 * is nothing to offer.
 */
export const ToolImportButton: React.FC<{
  /** The projects that were brought and the one to open, if the person chose one. */
  onDone: (projects: Project[], open: Project | null) => void;
  /** Say why it does not work from another device, instead of hiding. */
  explainRemote?: boolean;
}> = ({ onDone, explainRemote = false }) => {
  const { t } = useTranslation();
  const canBring = useSessionRole() === 'controller';
  const [state, setState] = useState<'hidden' | 'remote' | 'ready'>('hidden');
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (!canBring) return;
    const leaving = new AbortController();
    nexus.toolImport(leaving.signal).then(
      (preview) => {
        if (!leaving.signal.aborted && asArray<ToolSource>(preview.tools).length > 0) {
          setState('ready');
        }
      },
      (error: { code?: string }) => {
        if (!leaving.signal.aborted && error?.code === 'LOCAL_ONLY') setState('remote');
      },
    );
    return () => leaving.abort();
  }, [canBring]);

  if (!canBring || state === 'hidden') return null;
  if (state === 'remote') {
    return explainRemote ? <p className={styles.hint}>{t('apiErrors.LOCAL_ONLY')}</p> : null;
  }
  return (
    <>
      <Button size="sm" tone="ghost" data-tour="tool-import" onClick={() => setOpen(true)}>
        <Import size={13} aria-hidden="true" />
        <span>{t('toolImport.open')}</span>
      </Button>
      {open ? (
        <ToolImportDialog
          onClose={() => setOpen(false)}
          onDone={(projects, chosen) => {
            setOpen(false);
            onDone(projects, chosen);
          }}
        />
      ) : null}
    </>
  );
};
