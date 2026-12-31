import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { EmptyState, InlineAlert, Spinner } from '../../../design-system';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import type { MissionEvidenceBundle, MissionRun, PackageRun } from '../../../types';
import { FlowRunProof } from '../../work/FlowRunProof';

type Reading =
  | { state: 'loading' | 'failed' }
  | { state: 'read'; run: MissionRun; bundle: MissionEvidenceBundle | null };

/** Evidence of the run whose result is on screen, read again when the diff is. */
export const ReviewProof: React.FC<{ runId?: string; revision?: string }> = ({
  runId,
  revision,
}) => {
  const { t } = useTranslation();
  const [reading, setReading] = useState<Reading>({ state: 'loading' });

  useEffect(() => {
    if (!runId) return;
    let active = true;
    setReading({ state: 'loading' });
    Promise.all([nexus.getRun(runId), nexus.getRunEvidenceBundle(runId).catch(() => null)])
      .then(([run, bundle]) => active && setReading({ state: 'read', run, bundle }))
      .catch(() => active && setReading({ state: 'failed' }));
    return () => {
      active = false;
    };
  }, [runId, revision]);

  if (!runId) return <EmptyState title={t('review.noProof')} hint={t('review.noProofHint')} />;
  if (reading.state === 'loading') return <Spinner />;
  if (reading.state !== 'read')
    return <InlineAlert tone="danger">{t('review.proofFailed')}</InlineAlert>;
  return (
    <FlowRunProof
      run={reading.run}
      bundle={reading.bundle}
      total={asArray<PackageRun>(reading.run.package_runs).length}
    />
  );
};
