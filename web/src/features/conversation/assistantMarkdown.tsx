import React from 'react';
import { useTranslation } from 'react-i18next';
import DOMPurify from 'dompurify';
import { marked } from 'marked';

import styles from './ConversationSurface.module.scss';

// DOMPurify needs a window-backed DOM; jsdom provides it in tests, the real
// document exists in the app. Export the bound instance so tests share it.
const purify = DOMPurify(window);

/**
 * Strips ANSI escape sequences from CLI output before rendering. Provider
 * CLIs (codex, claude, opencode, cursor…) emit colors/cursor codes even in
 * headless turns; raw sequences rendered as text look like garbage
 * ("[0;32m✓[0m") and confuse the markdown parser.
 */
const ANSI_PATTERN = new RegExp(
  [
    // Full escape sequences: CSI (colors, cursor, erase…), OSC (title…),
    // charset, private modes.
    '\\x1B\\[[0-9;?]*[ -/]*[@-~]',
    '\\x1B\\][^\\x07\\x1B]*(?:\\x07|\\x1B\\\\)',
    '\\x1B[=>c78MD]',
    // Single-char control codes except newline/tab.
    '[\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F\\x7F]',
  ].join('|'),
  'g',
);

export function stripAnsiEscapeSequences(input: string): string {
  if (!input) return '';
  return input.replace(ANSI_PATTERN, '');
}

// marked renders table/breaks like most chat UIs; safe mode is not needed
// because the output passes through DOMPurify before insertion.
const markdownRenderer = new marked.Renderer();
marked.setOptions({
  gfm: true,
  breaks: true,
  renderer: markdownRenderer,
});

/**
 * Renders assistant CLI output as sanitized Markdown. The chain is
 * strip-ANSI → marked → DOMPurify: code blocks, lists, tables and headings
 * survive; script/style/event-handler/unknown-protocol content does not. The
 * result is inserted via dangerouslySetInnerHTML in exactly one place, with
 * the sanitizer between the untrusted CLI text and the DOM.
 */
export function renderAssistantMarkdown(text: string): string {
  const clean = stripAnsiEscapeSequences(text || '');
  const html = marked.parse(clean, { async: false });
  const safe = purify.sanitize(html, {
    FORBID_TAGS: ['style'],
    FORBID_ATTR: ['style'],
  });
  // A long line scrolls sideways inside its block: the keyboard must reach it.
  return safe.replaceAll('<pre>', '<pre tabindex="0">');
}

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
