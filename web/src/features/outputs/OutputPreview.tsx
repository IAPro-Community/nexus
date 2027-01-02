import React, { useEffect, useState } from 'react';
import { Download } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, Spinner } from '../../design-system';
import { formatLocaleDateTime } from '../../lib/localeDate';
import {
  assetURL,
  formatSize,
  listRevisions,
  type OutputItem,
  type OutputKind,
  type OutputRevision,
} from './outputsApi';
import { TextPreview } from './TextPreview';
import { useAsset } from './useAsset';
import styles from './OutputPreview.module.scss';

const MEDIA_KINDS: OutputKind[] = ['image', 'video', 'audio'];
const MAX_PREVIEW_BYTES = 50 * 1024 * 1024;

export const OutputPreview: React.FC<{
  projectId: string;
  item: OutputItem;
  author: string;
  onDownload: (item: OutputItem, version?: number) => void;
  onClose: () => void;
}> = ({ projectId, item, author, onDownload, onClose }) => {
  const { t, i18n } = useTranslation();
  // SVG and PDF would need a frame, which the server's security policy refuses.
  const canPreview =
    item.kind === 'text' || (MEDIA_KINDS.includes(item.kind) && item.size <= MAX_PREVIEW_BYTES);
  const url = assetURL(projectId, item, 'view');
  const { src, failed, onError } = useAsset(canPreview && item.kind !== 'text' ? url : null);
  const [versions, setVersions] = useState<OutputRevision[]>([]);

  const hasVersions = (item.revisions ?? 0) > 1;
  useEffect(() => {
    let current = true;
    setVersions([]);
    if (hasVersions) {
      listRevisions(projectId, item.path)
        .then((list) => current && setVersions(list))
        .catch(() => undefined);
    }
    return () => {
      current = false;
    };
  }, [projectId, item.path, hasVersions]);

  const media = () => {
    if (!canPreview) return <p>{t('outputs.noPreview')}</p>;
    if (item.kind === 'text') return <TextPreview url={url} name={item.name} size={item.size} />;
    if (failed) return <p role="alert">{t('outputs.previewFailed')}</p>;
    if (!src) return <Spinner label={t('outputs.preparing')} />;
    if (item.kind === 'image') return <img src={src} alt={item.name} onError={onError} />;
    if (item.kind === 'video') return <video src={src} controls playsInline onError={onError} />;
    return <audio src={src} controls onError={onError} />;
  };

  return (
    <Dialog open full title={item.name} onClose={onClose}>
      <div className={styles.preview}>
        <div className={styles.bar}>
          <p>
            {[
              t(`outputs.kind.${item.kind}`),
              formatSize(item.size, i18n.language),
              formatLocaleDateTime(item.modified, i18n.language),
              author && t('outputs.madeBy', { name: author }),
            ]
              .filter(Boolean)
              .join(', ')}
          </p>
          <Button tone="brand" onClick={() => onDownload(item)}>
            <Download size={15} aria-hidden="true" /> {t('outputs.download')}
          </Button>
        </div>
        <div className={styles.viewer}>{media()}</div>
        <details className={styles.details}>
          <summary>{t('outputs.details')}</summary>
          <dl>
            <dt>{t('outputs.path')}</dt>
            <dd>{item.path}</dd>
            {item.runtime_id ? (
              <>
                <dt>{t('outputs.session')}</dt>
                <dd>{item.runtime_id}</dd>
              </>
            ) : null}
            {item.sha256 ? (
              <>
                <dt>SHA-256</dt>
                <dd>{item.sha256}</dd>
              </>
            ) : null}
          </dl>
          {versions.length > 0 ? (
            <>
              <h3>{t('outputs.versions')}</h3>
              <ul>
                {versions.map((version) => (
                  <li key={version.number}>
                    <Button
                      size="sm"
                      disabled={!version.snapshot}
                      onClick={() => onDownload(item, version.number)}
                    >
                      <Download size={14} aria-hidden="true" />{' '}
                      {t('outputs.version', {
                        number: version.number,
                        size: formatSize(version.size, i18n.language),
                      })}
                    </Button>
                    {version.snapshot ? null : <span>{t('outputs.versionNotKept')}</span>}
                  </li>
                ))}
              </ul>
            </>
          ) : null}
        </details>
      </div>
    </Dialog>
  );
};
