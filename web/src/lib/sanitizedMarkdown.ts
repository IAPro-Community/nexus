import DOMPurify from 'dompurify';
import { marked } from 'marked';

const ANSI_PATTERN = new RegExp(
  [
    '\\x1B\\[[0-9;?]*[ -/]*[@-~]',
    '\\x1B\\][^\\x07\\x1B]*(?:\\x07|\\x1B\\\\)',
    '\\x1B[=>c78MD]',
    '[\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F\\x7F]',
  ].join('|'),
  'g',
);

export function stripAnsiEscapeSequences(input: string): string {
  if (!input) return '';
  return input.replace(ANSI_PATTERN, '');
}

const markdownRenderer = new marked.Renderer();
marked.setOptions({ gfm: true, breaks: true, renderer: markdownRenderer });

const purify = typeof window === 'undefined' ? null : DOMPurify(window);

function escapeHtml(text: string): string {
  return text.replace(/[&<>"']/g, (character) => {
    switch (character) {
      case '&':
        return '&amp;';
      case '<':
        return '&lt;';
      case '>':
        return '&gt;';
      case '"':
        return '&quot;';
      default:
        return '&#39;';
    }
  });
}

export function renderAssistantMarkdown(text: string): string {
  const clean = stripAnsiEscapeSequences(text || '');
  if (!purify) return escapeHtml(clean);
  const html = marked.parse(clean, { async: false });
  const safe = purify.sanitize(html, {
    FORBID_TAGS: ['style'],
    FORBID_ATTR: ['style'],
  });
  return safe.replaceAll('<pre>', '<pre tabindex="0">');
}
