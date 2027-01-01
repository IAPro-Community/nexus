import type { MissionEvidenceBundle, MissionRun, PackageRun } from '../../types';
import { asArray, asStringArray } from '../../lib/safeArray';

export interface FlowDelivery {
  folder: string;
  files: string[];
  /** Brings the changes to the project folder; empty where it was not tested. */
  command: string;
}

const quote = (value: string) => `'${value.replace(/'/g, `'\\''`)}'`;

/** With one folder there is nothing to bring together: that folder is the result. */
function singleWorkspace(run: MissionRun) {
  const steps = asArray<PackageRun>(run.package_runs).filter(
    (step) => step.workspace && step.workspace !== run.workspace && step.work_receipt,
  );
  const folders = new Set(steps.map((step) => step.workspace as string));
  if (folders.size !== 1) return null;
  return {
    folder: [...folders][0],
    files: [...new Set(steps.flatMap((step) => asStringArray(step.work_receipt?.changed_files)))],
    base: steps[0].context_capsule?.head,
  };
}

/** The verified code of a finished run, which waits in a folder of its own. */
export function flowDelivery(
  run: MissionRun,
  bundle: MissionEvidenceBundle | null,
  projectPath: string | undefined,
): FlowDelivery | null {
  if (run.state !== 'COMPLETED_VERIFIED') return null;
  const delivery = run.delivery_integration ?? bundle?.delivery_integration;
  const single = delivery ? null : singleWorkspace(run);
  const folder =
    run.integrated_workspace ||
    bundle?.integrated_workspace ||
    delivery?.workspace ||
    single?.folder ||
    '';
  const files = single?.files ?? asStringArray(delivery?.changed_files);
  if (!folder || !files.length) return null;
  const base = delivery?.base_revision || single?.base;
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
