import React from 'react';
import { useTranslation } from 'react-i18next';

import { addCodeCopyButtons } from './codeCopyButtons';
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
  // The same object between renders: React writes the HTML again for a new one,
  // and the code buttons would go with the old nodes.
  const markup = React.useMemo(() => ({ __html: html }), [html]);
  const [copied, setCopied] = React.useState(false);

  // Opened over plain HTTP on the network, the browser gives no clipboard.
  const canCopy = typeof navigator !== 'undefined' && Boolean(navigator.clipboard?.writeText);
  const body = React.useRef<HTMLDivElement>(null);
  React.useLayoutEffect(() => {
    if (canCopy && body.current) {
      addCodeCopyButtons(body.current, {
        idle: t('common.copyCode'),
        done: t('common.copied'),
        className: styles.codeCopy,
        blockClassName: styles.codeBlock,
      });
    }
  }, [html, canCopy, t]);

  const handleCopy = () => {
    void navigator.clipboard.writeText(stripAnsiEscapeSequences(text || '')).then(() => {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    });
  };

  return (
    <div className={className ? `${styles.markdownPart} ${className}` : styles.markdownPart}>
      {canCopy && text.trim() ? (
        <button type="button" className={styles.copyButton} onClick={handleCopy}>
          {copied ? t('common.copied') : t('common.copy')}
        </button>
      ) : null}
      <div ref={body} dangerouslySetInnerHTML={markup} />
    </div>
  );
};
