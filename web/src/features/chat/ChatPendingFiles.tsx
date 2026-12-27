import React from 'react';
import { FileText, Mic, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { IconButton } from '../../design-system';
import { formatBytes } from './chatFiles';
import type { useChatFiles } from './useChatFiles';
import { useAudioNotice } from './useAudioNotice';
import styles from './ChatFiles.module.scss';

/** What goes with the next message, with a way back for each file. */
export const ChatPendingFiles: React.FC<{
  chatFiles: ReturnType<typeof useChatFiles>;
  disabled: boolean;
}> = ({ chatFiles, disabled }) => {
  const { t, i18n } = useTranslation();
  const { files, problems, remove } = chatFiles;
  const audioNotice = useAudioNotice(files.some(({ kind }) => kind === 'audio'));
  if (files.length === 0 && problems.length === 0) return null;
  return (
    <div className={styles.pending}>
      {files.length > 0 ? (
        <ul aria-label={t('conversation.attachments')}>
          {files.map((item) => (
            <li key={item.id} data-state={item.state} data-kind={item.kind}>
              {item.previewUrl ? (
                <img src={item.previewUrl} alt="" />
              ) : item.kind === 'audio' ? (
                <Mic size={18} aria-hidden="true" />
              ) : (
                <FileText size={18} aria-hidden="true" />
              )}
              <span>
                <strong>{item.file.name}</strong>
                <small>
                  {item.state === 'waiting'
                    ? formatBytes(item.file.size, i18n.language)
                    : t(`workspaceChat.fileState.${item.state}`)}
                </small>
                {item.state === 'uploading' ? (
                  <progress
                    value={item.progress}
                    max={1}
                    aria-label={t('workspaceChat.uploading', { name: item.file.name })}
                  />
                ) : null}
              </span>
              <IconButton
                label={t('workspaceChat.removeFile', { name: item.file.name })}
                disabled={disabled}
                onClick={() => remove(item.id)}
              >
                <X size={16} aria-hidden="true" />
              </IconButton>
            </li>
          ))}
        </ul>
      ) : null}
      {audioNotice ? <p role="status">{audioNotice}</p> : null}
      {problems.map(({ name, reason }, index) => (
        <p key={`${name}-${index}`} role="alert" className={styles.problem}>
          {t(`workspaceChat.fileProblem.${reason}`, { name })}
        </p>
      ))}
    </div>
  );
};
