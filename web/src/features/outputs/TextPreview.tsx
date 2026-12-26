import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Spinner } from '../../design-system';
import { fetchFile } from './outputsApi';
import styles from './OutputPreview.module.scss';

const MAX_TEXT_BYTES = 256 * 1024;

/** The server refuses to be framed, so the text is read and shown as plain text. */
export const TextPreview: React.FC<{ url: string; name: string; size: number }> = ({
  url,
  name,
  size,
}) => {
  const { t } = useTranslation();
  const [text, setText] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    setText(null);
    setFailed(false);
    fetchFile(url, { signal: controller.signal, firstBytes: MAX_TEXT_BYTES })
      .then((blob) => blob.text())
      .then((content) => {
        if (!controller.signal.aborted) setText(content);
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      });
    return () => controller.abort();
  }, [url]);

  if (failed) return <p role="alert">{t('outputs.previewFailed')}</p>;
  if (text === null) return <Spinner label={t('outputs.preparing')} />;
  return (
    <div className={styles.text}>
      {size > MAX_TEXT_BYTES ? <p>{t('outputs.textStart')}</p> : null}
      <pre tabIndex={0} aria-label={name}>
        {text}
      </pre>
    </div>
  );
};
