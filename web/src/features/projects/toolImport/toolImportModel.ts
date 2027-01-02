import { asArray } from '../../../lib/safeArray';
import type {
  ToolConversation,
  ToolFolder,
  ToolImportItem,
  ToolPreview,
  ToolSource,
  TypedAgentAccount,
} from '../../../types';

/** Each one opens an agent; the server refuses more. */
export const MAX_CONVERSATIONS = 5;
/** Conversations shown of a folder before asking for the others. */
export const FIRST_CONVERSATIONS = 10;

/** Names of products, the same in every language. */
export const TOOL_NAMES: Record<ToolSource['id'], string> = { herdr: 'Herdr', orca: 'Orca' };

interface ChosenConversation {
  path: string;
  provider: string;
  id: string;
  profile: string;
}

export interface ToolSelection {
  /** New folders. One that is a project already has nothing to bring. */
  folders: string[];
  conversations: ChosenConversation[];
}

export const conversationKey = (item: { provider: string; id: string }) =>
  `${item.provider}:${item.id}`;

export function suggestedAccount(conversation: ToolConversation): string {
  const accounts = asArray<TypedAgentAccount>(conversation.accounts);
  return (accounts.find((item) => item.suggested) ?? accounts[0])?.profile_id ?? '';
}

export function initialSelection(preview: ToolPreview): ToolSelection {
  const suggested = asArray<ToolSource>(preview.tools)
    .flatMap((tool) => asArray<ToolFolder>(tool.folders))
    .filter((item) => item.suggested && !item.blocked && !item.project_id)
    .map((item) => item.path);
  return { folders: [...new Set(suggested)], conversations: [] };
}

export const isFull = (selection: ToolSelection) =>
  selection.conversations.length >= MAX_CONVERSATIONS;

export const chosenConversation = (selection: ToolSelection, conversation: ToolConversation) =>
  selection.conversations.find((item) => conversationKey(item) === conversationKey(conversation));

export function toggleFolder(selection: ToolSelection, folder: ToolFolder): ToolSelection {
  if (!selection.folders.includes(folder.path)) {
    return { ...selection, folders: [...selection.folders, folder.path] };
  }
  return {
    folders: selection.folders.filter((path) => path !== folder.path),
    conversations: selection.conversations.filter((item) => item.path !== folder.path),
  };
}

export function toggleConversation(
  selection: ToolSelection,
  folder: ToolFolder,
  conversation: ToolConversation,
): ToolSelection {
  const chosen = chosenConversation(selection, conversation);
  if (chosen) {
    return {
      ...selection,
      conversations: selection.conversations.filter((item) => item !== chosen),
    };
  }
  if (isFull(selection)) return selection;
  const needsProject = !folder.project_id && !selection.folders.includes(folder.path);
  return {
    folders: needsProject ? [...selection.folders, folder.path] : selection.folders,
    conversations: [
      ...selection.conversations,
      {
        path: folder.path,
        provider: conversation.provider,
        id: conversation.id,
        profile: suggestedAccount(conversation),
      },
    ],
  };
}

export function chooseAccount(
  selection: ToolSelection,
  conversation: ToolConversation,
  profile: string,
): ToolSelection {
  const chosen = chosenConversation(selection, conversation);
  return {
    ...selection,
    conversations: selection.conversations.map((item) =>
      item === chosen ? { ...item, profile } : item,
    ),
  };
}

/** A conversation creates the project it needs, so its folder is not repeated. */
export function selectionItems(selection: ToolSelection): ToolImportItem[] {
  const withConversation = new Set(selection.conversations.map((item) => item.path));
  return [
    ...selection.folders.filter((path) => !withConversation.has(path)).map((path) => ({ path })),
    ...selection.conversations.map((item) => ({
      path: item.path,
      provider: item.provider,
      conversation_id: item.id,
      profile_id: item.profile,
    })),
  ];
}

export const selectionCount = (selection: ToolSelection) =>
  selection.folders.length + selection.conversations.length;
