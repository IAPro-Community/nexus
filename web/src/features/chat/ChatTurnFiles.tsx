import React, { useEffect, useState } from 'react';
import { Download, FileText, Mic } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button } from '../../design-system';
import {
  chatAttachmentUrl,
  readChatAttachment,
  type ChatAttachment,
} from '../../nexus/chatAttachments';
import { formatBytes } from './chatFiles';
import styles from './ChatFiles.module.scss';

const ChatTurnFile: React.FC<{ projectId: string; file: ChatAttachment }> = ({
  projectId,
  file,
}) => {
  const { t, i18n } = useTranslation();
  const [url, setUrl] = useState('');
  const [failed, setFailed] = useState(false);
  const [wanted, setWanted] = useState(file.kind === 'image');
  const direct = file.kind === 'audio' ? chatAttachmentUrl(file, projectId) : null;
  useEffect(() => {
    if (!wanted) return;
    let active = true;
    let created = '';
    readChatAttachment(projectId, file.session_id, file.id).then(
      (blob) => {
        if (!active) return;
        created = URL.createObjectURL(blob);
        setUrl(created);
      },
      () => active && setFailed(true),
    );
    return () => {
      active = false;
      if (created) URL.revokeObjectURL(created);
    };
  }, [file.id, file.session_id, projectId, wanted]);

  const save = async () => {
    try {
      const saved =
        url || URL.createObjectURL(await readChatAttachment(projectId, file.session_id, file.id));
      const link = document.createElement('a');
      link.href = saved;
      link.download = file.name;
      link.click();
      if (!url) window.setTimeout(() => URL.revokeObjectURL(saved), 30_000);
    } catch {
      toast.error(t('workspaceChat.fileUnavailable', { name: file.name }));
    }
  };

  return (
    <li data-kind={file.kind}>
      {file.kind === 'image' && url ? <img src={url} alt={file.name} /> : null}
      <span className={styles.name}>
        {file.kind === 'audio' ? (
          <Mic size={16} aria-hidden="true" />
        ) : (
          <FileText size={16} aria-hidden="true" />
        )}
        <span>
          <strong>{file.name}</strong>
          <small>
            {failed
              ? t('workspaceChat.fileUnavailable', { name: file.name })
              : formatBytes(file.size_bytes, i18n.language)}
          </small>
        </span>
        <Button
          size="sm"
          aria-label={t('workspaceChat.saveFile', { name: file.name })}
          onClick={() => void save()}
        >
          <Download size={15} aria-hidden="true" />
        </Button>
      </span>
      {file.kind === 'audio' ? (
        url || direct ? (
          <audio controls preload="none" src={url || direct || undefined} aria-label={file.name} />
        ) : (
          <Button size="sm" onClick={() => setWanted(true)} disabled={wanted}>
            {t('workspaceChat.listen')}
          </Button>
        )
      ) : null}
      {file.transcript ? (
        <details>
          <summary>
            {t('workspaceChat.transcript', { service: file.transcriber || 'Nexus' })}
          </summary>
          <p>{file.transcript}</p>
        </details>
      ) : file.kind === 'audio' ? (
        <small>{t('workspaceChat.noTranscript')}</small>
      ) : null}
    </li>
  );
};

/** The files that went with a message already sent. */
export const ChatTurnFiles: React.FC<{ projectId: string; files: ChatAttachment[] }> = ({
  projectId,
  files,
}) => {
  const { t } = useTranslation();
  return (
    <ul className={styles.sent} aria-label={t('conversation.attachments')}>
      {files.map((file) => (
        <ChatTurnFile key={file.id} projectId={projectId} file={file} />
      ))}
    </ul>
  );
};
