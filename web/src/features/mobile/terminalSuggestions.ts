const shellCommands = [
  'git status',
  'git diff',
  'go test ./...',
  'npm run build',
  'ls -la',
  'pwd',
  'cd',
];

function nativeCommands(provider?: string): readonly string[] {
  switch (provider?.toLowerCase()) {
    case 'codex':
      // https://learn.chatgpt.com/docs/developer-commands?surface=cli
      return ['/diff', '/skills', '/mention', '/model'];
    case 'claude':
      // https://code.claude.com/docs/en/commands
      return ['/help', '/status', '/usage', '/context'];
    case 'opencode':
      // https://opencode.ai/docs/cli/tui/
      return ['/sessions', '/models', '/agents'];
    default:
      return [];
  }
}

/** Local draft replacements only. Never trim away whitespace or control characters. */
export function terminalSuggestions(draft: string, provider?: string): string[] {
  if (!draft) return [];
  const commands = draft.startsWith('/') ? nativeCommands(provider) : shellCommands;
  const prefix = draft.toLowerCase();
  return commands.filter((command) => command !== prefix && command.startsWith(prefix));
}
