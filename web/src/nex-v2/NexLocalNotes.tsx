import { NexNotesPanel } from './NexNotesPanel';
import { notebookKey } from './nexNoteStorage';
import './nexNotesMessages';

interface Props {
  projectId: string;
  privacy: boolean;
}

// Unmount before reading a different scope. Drafts and selection never cross
// projects, and privacy mode neither reads storage nor registers shortcuts.
export function NexLocalNotes({ projectId, privacy }: Props) {
  if (privacy) return null;
  const scope = notebookKey(projectId);
  return <NexNotesPanel key={scope} scope={scope} personal={!projectId} />;
}

export default NexLocalNotes;
