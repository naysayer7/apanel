import { get, postWithProgress } from './client'

/** "other": devices, FIFOs and sockets, which can't be downloaded */
export type FileType = 'file' | 'dir' | 'symlink' | 'other'

export interface FileEntry {
  name: string
  type: FileType
  /** Bytes, 0 for directories */
  size: number
  /** Like ls -l: "drwxr-xr-x" */
  permissions: string
  /** Octal, like chmod takes it: "0755" */
  mode: string
  uid: number
  gid: number
  user: string
  group: string
  /** RFC 3339 date */
  modified: string
  /** For symlinks: where it points */
  target?: string
  /** For symlinks: type of what it points to, absent when the link is broken */
  targetType?: FileType
}

export interface Listing {
  /** Absolute, cleaned */
  path: string
  /** Absent for the root */
  parent?: string
  entries: FileEntry[]
}

/** Lists a directory. An empty path is the home directory of the user the panel runs as. */
export async function listFiles(path: string): Promise<Listing> {
  return (await get(`/files?path=${encodeURIComponent(path)}`)) as Listing
}

/** Link downloading a file, or a directory as .tar.gz */
export function downloadUrl(path: string): string {
  return `/api/files/download?path=${encodeURIComponent(path)}`
}

/** Uploads files into a directory. Existing files are only replaced with `overwrite`. */
export async function uploadFiles(
  dir: string,
  files: File[],
  overwrite: boolean,
  onProgress: (fraction: number) => void,
  signal?: AbortSignal,
): Promise<{ saved: string[] }> {
  const body = new FormData()
  for (const file of files) body.append('files', file, file.name)
  const query = `path=${encodeURIComponent(dir)}&overwrite=${overwrite ? 1 : 0}`
  return (await postWithProgress(`/files/upload?${query}`, body, onProgress, signal)) as {
    saved: string[]
  }
}

/** Joins a directory and a name, also for the root */
export function joinPath(dir: string, name: string): string {
  return dir === '/' ? `/${name}` : `${dir}/${name}`
}
