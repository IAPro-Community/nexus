import React from 'react';
import { useTranslation } from 'react-i18next';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { kindIcons } from './kindIcons';
import { assetURL, type OutputItem } from './outputsApi';
import { useAsset } from './useAsset';
import styles from './OutputsGallery.module.scss';

export const OutputCard: React.FC<{
  projectId: string;
  item: OutputItem;
  /** Only when an agent published the file. */
  author: string;
  onOpen: (item: OutputItem) => void;
}> = ({ projectId, item, author, onOpen }) => {
  const { t, i18n } = useTranslation();
  const { src, failed, onError } = useAsset(
    item.kind === 'image' ? assetURL(projectId, item, 'thumbnail') : null,
  );
  const Icon = kindIcons[item.kind] ?? kindIcons.download;
  const folder = item.path.split('/').slice(0, -1).join('/');
  return (
    <li>
      <button type="button" className={styles.card} title={item.path} onClick={() => onOpen(item)}>
        <span className={styles.thumb}>
          {src && !failed ? (
            <img src={src} alt="" loading="lazy" onError={onError} />
          ) : (
            <Icon size={32} aria-hidden="true" />
          )}
        </span>
        <span className={styles.text}>
          <strong>{item.name}</strong>
          <span>
            {[
              t(`outputs.kind.${item.kind}`),
              author,
              formatOpenedAgo(item.modified, i18n.language, ''),
            ]
              .filter(Boolean)
              .join(', ')}
          </span>
          {folder ? <span className={styles.folder}>{folder}</span> : null}
        </span>
      </button>
    </li>
  );
};
