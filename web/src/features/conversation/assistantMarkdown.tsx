import React from 'react';
import { useTranslation } from 'react-i18next';

import styles from './ConversationSurface.module.scss';
import { renderAssistantMarkdown, stripAnsiEscapeSequences } from '../../lib/sanitizedMarkdown';

export { renderAssistantMarkdown, stripAnsiEscapeSequences } from '../../lib/sanitizedMarkdown';

/** Markdown + copy affordance for assistant text parts. */
export const AssistantMarkdown: React.FC<{ text: string; className?: string }> = ({
  text,
  className,
}) => {
  const { t } = useTranslation();
  const html = React.useMemo(() => renderAssistantMarkdown(text), [text]);
  const [copied, setCopied] = React.useState(false);

  const handleCopy = () => {
    void navigator.clipboard.writeText(stripAnsiEscapeSequences(text || '')).then(() => {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    });
  };

  return (
    <div className={className ? `${styles.markdownPart} ${className}` : styles.markdownPart}>
      {text.trim() ? (
        <button type="button" className={styles.copyButton} onClick={handleCopy}>
          {copied ? t('common.copied') : t('common.copy')}
        </button>
      ) : null}
      <div dangerouslySetInnerHTML={{ __html: html }} />
    </div>
  );
};
