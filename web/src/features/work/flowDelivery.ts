import type { MissionEvidenceBundle, MissionRun, PackageRun } from '../../types';
import { asArray, asStringArray } from '../../lib/safeArray';

export interface FlowDelivery {
  folder: string;
  files: string[];
  /** Brings the changes to the project folder; empty where it was not tested. */
  command: string;
  /** The server lists only the first files of a large change. */
  incomplete: boolean;
}

const MAX_STEP_FILES = 256;
const MAX_DELIVERY_FILES = 512;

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
    incomplete: steps.some(
      (step) => asStringArray(step.work_receipt?.changed_files).length >= MAX_STEP_FILES,
    ),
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
  const base = delivery?.base_revision || single?.base || '';
  const incomplete = single?.incomplete ?? files.length >= MAX_DELIVERY_FILES;
  // A Windows shell would corrupt binary files in the pipe.
  const posix = folder.startsWith('/') && projectPath?.startsWith('/');
  return {
    folder,
    files,
    incomplete,
    command:
      posix && /^[0-9a-f]{40,64}$/.test(base)
        ? applyCommand(folder, projectPath as string, base, incomplete ? [] : files)
        : '',
  };
}

/**
 * Only the listed files are brought: the folder belongs to an agent, and checks
 * leave files of their own there. The options and the root of the repository keep
 * the result the same whatever the person configured in Git and when the project
 * is a folder inside the repository.
 */
function applyCommand(folder: string, project: string, base: string, files: string[]) {
  const result = `git -C ${quote(folder)}`;
  const only = files.length ? ` -- ${files.map(quote).join(' ')}` : '';
  const diff =
    'diff --cached --binary --no-ext-diff --no-textconv --no-color --no-renames' +
    ' --submodule=short -U3 --src-prefix=a/ --dst-prefix=b/';
  return (
    `${result} add -A && ${result.replace('git ', 'git --literal-pathspecs ')} ${diff} ${base}${only}` +
    ` | git -C "$(git -C ${quote(project)} rev-parse --show-toplevel)" apply --3way --whitespace=nowarn`
  );
}
