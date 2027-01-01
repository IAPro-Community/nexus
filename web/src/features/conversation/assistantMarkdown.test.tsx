// @vitest-environment jsdom
import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import '../../i18n';
import {
  AssistantMarkdown,
  renderAssistantMarkdown,
  stripAnsiEscapeSequences,
} from './assistantMarkdown';

describe('stripAnsiEscapeSequences', () => {
  it('removes color, cursor and OSC sequences while keeping text', () => {
    const raw = '\x1B[0;32m✓\x1B[0m build ok\x1B]0;title\x07\ndone';
    expect(stripAnsiEscapeSequences(raw)).toBe('✓ build ok\ndone');
  });

  it('removes control codes but keeps tabs and newlines', () => {
    expect(stripAnsiEscapeSequences('a\x00b\x1B[2Jc\td\ne')).toBe('abc\td\ne');
  });

  it('handles empty input', () => {
    expect(stripAnsiEscapeSequences('')).toBe('');
  });
});

describe('renderAssistantMarkdown', () => {
  it('renders code blocks and lists as HTML', () => {
    const html = renderAssistantMarkdown('# Title\n\n- item\n\n```go\nfmt.Println("hi")\n```');
    expect(html).toContain('<h1>');
    expect(html).toContain('<li>');
    expect(html).toContain('<pre tabindex="0">');
    expect(html).toContain('fmt.Println');
  });

  it('strips ANSI before parsing', () => {
    const html = renderAssistantMarkdown('\x1B[1;34m**bold step**\x1B[0m done');
    expect(html).toContain('<strong>');
    expect(html).not.toContain('\x1B');
  });

  it('never lets scripts or event handlers through', () => {
    const html = renderAssistantMarkdown(
      'hello <script>alert(1)</script><img src=x onerror="alert(1)">[link](javascript:alert(1))',
    );
    expect(html).not.toContain('<script');
    expect(html).not.toContain('onerror');
    expect(html).not.toContain('javascript:');
  });

  it('keeps the original newline structure in paragraphs', () => {
    const html = renderAssistantMarkdown('line one\nline two');
    expect(html).toContain('<br');
  });
});

describe('copying an answer', () => {
  it('is offered only when there is something to copy', () => {
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText: () => Promise.resolve() },
      configurable: true,
    });
    expect(renderToStaticMarkup(<AssistantMarkdown text="pronto" />)).toContain('<button');
    expect(renderToStaticMarkup(<AssistantMarkdown text=" " />)).not.toContain('<button');
  });
});
