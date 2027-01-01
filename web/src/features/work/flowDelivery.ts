import type { MissionEvidenceBundle, MissionRun } from '../../types';
import { asStringArray } from '../../lib/safeArray';

export interface FlowDelivery {
  folder: string;
  files: string[];
  /** Brings the changes to the project folder; empty where it was not tested. */
  command: string;
}

const quote = (value: string) => `'${value.replace(/'/g, `'\\''`)}'`;

/** The verified code of a finished run, which waits in a folder of its own. */
export function flowDelivery(
  run: MissionRun,
  bundle: MissionEvidenceBundle | null,
  projectPath: string | undefined,
): FlowDelivery | null {
  if (run.state !== 'COMPLETED_VERIFIED') return null;
  const delivery = run.delivery_integration ?? bundle?.delivery_integration;
  const folder =
    run.integrated_workspace || bundle?.integrated_workspace || delivery?.workspace || '';
  const files = asStringArray(delivery?.changed_files);
  if (!folder || !files.length) return null;
  const base = delivery?.base_revision;
  // A Windows shell would corrupt binary files in the pipe.
  const posix = folder.startsWith('/') && projectPath?.startsWith('/');
  return {
    folder,
    files,
    command:
      posix && base
        ? `git -C ${quote(folder)} add -A && git -C ${quote(folder)} diff --cached --binary ${base} | git -C ${quote(projectPath as string)} apply --3way`
        : '',
  };
}
