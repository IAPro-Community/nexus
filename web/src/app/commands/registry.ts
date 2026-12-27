export type NexusCommandKind =
  'action' | 'project' | 'agent' | 'conversation' | 'mission' | 'resource' | 'surface';

/** The first letter typed, or the chip tapped, that narrows the search. */
export const SCOPES: readonly { prefix: string; kind: NexusCommandKind; labelKey: string }[] = [
  { prefix: '@', kind: 'agent', labelKey: 'commands.scopeAgents' },
  { prefix: '%', kind: 'conversation', labelKey: 'commands.scopeConversations' },
  { prefix: '#', kind: 'project', labelKey: 'commands.scopeProjects' },
  { prefix: '!', kind: 'mission', labelKey: 'commands.scopeMissions' },
  { prefix: '$', kind: 'resource', labelKey: 'commands.scopeResources' },
  { prefix: '>', kind: 'action', labelKey: 'commands.scopeActions' },
  { prefix: '~', kind: 'surface', labelKey: 'commands.scopeSurfaces' },
];

export interface NexusCommand {
  id: string;
  label: string;
  group: string;
  description?: string;
  shortcut?: string;
  keywords?: string[];
  kind?: NexusCommandKind;
  /** Someone waits for an answer there: listed before everything else. */
  urgent?: boolean;
  /** An action on one thing: listed only when its own name was typed, with no typo guessed. */
  onlyWhenTyped?: boolean;
  /** The name it acts on: with `onlyWhenTyped`, some word typed must be from here. */
  subject?: string;
  /** Shown with the stop sign. Its `run` must still ask before stopping. */
  stops?: boolean;
  run: () => void;
}

const normalizeSearch = (value: string): string =>
  value
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLocaleLowerCase()
    .trim();

/** Only tolerate one edit (including swapped adjacent letters) in tokens with
 * four or more characters. Short tokens and paths keep precise matching. */
function oneEditApart(left: string, right: string): boolean {
  if (Math.abs(left.length - right.length) > 1) return false;
  let i = 0;
  let j = 0;
  let edits = 0;
  while (i < left.length && j < right.length) {
    if (left[i] === right[j]) {
      i++;
      j++;
      continue;
    }
    edits++;
    if (edits > 1) return false;
    if (left.length === right.length && left[i] === right[j + 1] && left[i + 1] === right[j]) {
      i += 2;
      j += 2;
    } else if (left.length > right.length) {
      i++;
    } else if (left.length < right.length) {
      j++;
    } else {
      i++;
      j++;
    }
  }
  return edits + Number(i < left.length || j < right.length) <= 1;
}

function termMatches(term: string, haystack: string): boolean {
  if (haystack.includes(term)) return true;
  if (term.length < 4 || /[^a-z0-9]/i.test(term)) return false;
  return haystack.split(/[^a-z0-9]+/).some((word) => word.length >= 4 && oneEditApart(term, word));
}

export function filterCommands(commands: NexusCommand[], query: string): NexusCommand[] {
  const value = query.trim();
  const prefix = value[0];
  const kind = SCOPES.find((scope) => scope.prefix === prefix)?.kind ?? null;
  const needle = normalizeSearch(kind ? value.slice(1) : value);
  const terms = needle.split(/\s+/).filter(Boolean);
  return commands
    .filter((command) => !kind || (command.kind ?? 'action') === kind)
    .filter((command) => !command.onlyWhenTyped || needle)
    .map((command, index) => {
      const label = normalizeSearch(command.label);
      const haystack = normalizeSearch(
        (command.onlyWhenTyped
          ? [command.label, ...(command.keywords ?? [])]
          : [command.label, command.group, command.description, ...(command.keywords ?? [])]
        )
          .filter(Boolean)
          .join(' '),
      );
      if (!terms.every((term) => termMatches(term, haystack))) {
        return { command, index, score: 0 };
      }
      const exactTerms = terms.every((term) => haystack.includes(term));
      if (command.onlyWhenTyped) {
        // The words that every such entry shares ("stop", "new") name nothing.
        const subject = normalizeSearch(command.subject ?? '');
        const named = terms.some((term) => term.length > 1 && subject.includes(term));
        if (!exactTerms || !named) return { command, index, score: 0 };
      }
      const score = !needle
        ? command.urgent
          ? 2
          : 1
        : label === needle
          ? 100
          : label.startsWith(needle)
            ? 80
            : label.includes(needle)
              ? 60
              : 30 + terms.length;
      return { command, index, score: exactTerms ? score : 10 + terms.length };
    })
    .filter((entry) => entry.score > 0)
    .sort((a, b) => b.score - a.score || a.index - b.index)
    .map((entry) => entry.command);
}
