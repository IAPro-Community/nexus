// Ledger bookkeeping for DEV/VERIFY.md, kept pure so it can be tested without
// running the whole frontend gate.
//
// verify-report.mjs used to truncate DEV/VERIFY.md from the frontend marker to
// the end of the file, silently deleting validation records appended after it.
// The replacement below touches only the marker block.

export const FRONTEND_MARKER = '<!-- frontend-verify:latest -->';

const BLOCK_PATTERN = /<!-- frontend-verify:latest -->\n## Frontend gate — [^\n]*\n(?:[\s\S]*?)(?=\n## |\n*$)/;

/**
 * Replace the previous frontend gate block (marker plus its `## Frontend gate`
 * section) and keep every other ledger entry, including sections that follow.
 *
 * @param {string} text current DEV/VERIFY.md contents
 * @param {string} block new marker block, without trailing newline
 * @returns {string} updated contents, newline-terminated
 */
export function updateVerifyLedger(text, block) {
  const trimmedBlock = block.trimEnd();
  const next = BLOCK_PATTERN.test(text)
    ? text.replace(BLOCK_PATTERN, `${trimmedBlock}\n`)
    : `${text.trimEnd()}\n\n${trimmedBlock}\n`;
  return `${next.trimEnd()}\n`;
}

/** Build the marker block for one gate run. */
export function frontendGateBlock(stamp, verdict) {
  return [
    FRONTEND_MARKER,
    `## Frontend gate — ${stamp}`,
    '',
    `Verdict: **${verdict}**. Relatório completo: [\`DEV/validation/FRONTEND_LATEST.md\`](validation/FRONTEND_LATEST.md).`,
    '',
  ].join('\n');
}