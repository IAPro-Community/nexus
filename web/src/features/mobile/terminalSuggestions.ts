import { findHarnessProfile } from './terminalProfiles';

const shellCommands = [
  'git status',
  'git diff',
  'git log --oneline -n 5',
  'git pull',
  'go test ./...',
  'make test',
  'npm run build',
  'npm test',
  'ls -la',
  'pwd',
  'cd',
  'clear',
];

function nativeCommands(provider?: string): readonly string[] {
  const profile = findHarnessProfile(provider);
  if (!profile || profile.id === 'shell') return [];
  return profile.commands
    .map((command) => command.text.trimEnd())
    .filter((command) => command.startsWith('/'));
}

/** Local draft replacements only. Never trim away whitespace or control characters. */
export function terminalSuggestions(draft: string, provider?: string): string[] {
  if (!draft) return [];
  const commands = draft.startsWith('/') ? nativeCommands(provider) : shellCommands;
  const prefix = draft.toLowerCase();
  return commands.filter((command) => command !== prefix && command.startsWith(prefix)).slice(0, 4);
}
