import { getDesktopAuthToken, request } from '../../api';
import { asArray } from '../../lib/safeArray';

export const OUTPUT_KINDS = ['image', 'document', 'text', 'video', 'audio', 'download'] as const;
export type OutputKind = (typeof OUTPUT_KINDS)[number];
export type OutputFilter = 'all' | OutputKind;

export type OutputItem = {
  id: string;
  path: string;
  name: string;
  kind: OutputKind;
  size: number;
  modified: string;
  sha256?: string;
  /** `agent` only when an agent published the file itself. */
  origin: string;
  agent_id?: string;
  runtime_id?: string;
  revisions?: number;
};

export type OutputRevision = {
  number: number;
  size: number;
  modified: string;
  /** Without a stored copy there is nothing to download. */
  snapshot: boolean;
};

export type OutputList = {
  items: OutputItem[];
  total: number;
  has_more: boolean;
  truncated: boolean;
};

export type FileEntry = {
  name: string;
  path: string;
  is_dir: boolean;
  kind?: string;
  size: number;
  modified: string;
};

export const PAGE_SIZE = 48;

const projectURL = (projectId: string) => `/api/v1/projects/${encodeURIComponent(projectId)}`;
const fileURL = (projectId: string, path: string, query = '') =>
  `${projectURL(projectId)}/files?path=${encodeURIComponent(path)}${query}`;

/** The date changes the address when an agent writes the same file again. */
export const assetURL = (
  projectId: string,
  { path, modified }: Pick<OutputItem, 'path' | 'modified'>,
  mode: 'thumbnail' | 'view',
) => fileURL(projectId, path, `&${mode}=1&v=${Date.parse(modified) || 0}`);

export async function listOutputs(
  projectId: string,
  kind: OutputFilter,
  page: number,
): Promise<OutputList> {
  const result = await request<OutputList>(
    `${projectURL(projectId)}/outputs?offset=${page * PAGE_SIZE}&limit=${PAGE_SIZE}&kind=${kind}`,
  );
  return { ...result, items: asArray<OutputItem>(result.items) };
}

export async function listFolder(projectId: string, folder: string): Promise<FileEntry[]> {
  const result = await request<{ entries: FileEntry[] }>(fileURL(projectId, folder));
  return asArray<FileEntry>(result.entries);
}

export async function listRevisions(projectId: string, path: string): Promise<OutputRevision[]> {
  const result = await request<{ versions: OutputRevision[] }>(
    fileURL(projectId, path, '&history=1'),
  );
  return asArray<OutputRevision>(result.versions);
}

export const fileAsOutput = (entry: FileEntry): OutputItem => ({
  id: entry.path,
  path: entry.path,
  name: entry.name,
  kind: OUTPUT_KINDS.find((kind) => kind === entry.kind) ?? 'download',
  size: entry.size,
  modified: entry.modified,
  origin: 'filesystem',
});

// Desktop clients use a bearer bootstrap token; remote/mobile clients use the
// Nexus HttpOnly session cookie. URLs and secrets never appear together.
export async function fetchFile(
  url: string,
  { signal, firstBytes }: { signal?: AbortSignal; firstBytes?: number } = {},
): Promise<Blob> {
  const headers = new Headers();
  const token = getDesktopAuthToken();
  if (token) headers.set('Authorization', `Bearer ${token}`);
  // An empty file has no range to give; the server then answers 416.
  if (firstBytes) headers.set('Range', `bytes=0-${firstBytes - 1}`);
  const response = await fetch(url, { signal, headers });
  if (response.status === 416) return new Blob();
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  return response.blob();
}

function saveAs(href: string, filename: string) {
  const link = document.createElement('a');
  link.href = href;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
}

/** Saves the original file, or one of its stored versions. */
export async function downloadFile(
  projectId: string,
  file: { path: string; name: string },
  version?: number,
): Promise<void> {
  const url = fileURL(projectId, file.path, version ? `&version=${version}` : '&download=1');
  if (!getDesktopAuthToken()) {
    saveAs(url, file.name);
    return;
  }
  const objectURL = URL.createObjectURL(await fetchFile(url));
  saveAs(objectURL, file.name);
  window.setTimeout(() => URL.revokeObjectURL(objectURL), 5000);
}

export function formatSize(bytes: number, locale: string): string {
  const [value, unit] =
    bytes < 1024
      ? [bytes, 'byte']
      : bytes < 1024 ** 2
        ? [bytes / 1024, 'kilobyte']
        : bytes < 1024 ** 3
          ? [bytes / 1024 ** 2, 'megabyte']
          : [bytes / 1024 ** 3, 'gigabyte'];
  return new Intl.NumberFormat(locale, {
    style: 'unit',
    unit,
    unitDisplay: 'short',
    maximumFractionDigits: 1,
  }).format(value);
}
