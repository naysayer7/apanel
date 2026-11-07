import { get, post, postWithProgress } from './client'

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

/**
 * Deletes files and directories, directories with everything inside. Every path is tried,
 * the error lists all that failed.
 */
export async function deleteFiles(paths: string[]): Promise<void> {
  await post('/files/delete', { paths })
}

/** Disk usage of a directory tree, counted like du -x */
export interface Usage {
  /** Bytes of allocated blocks, what du shows */
  size: number
  /** Sum of the file sizes, du --apparent-size */
  apparentSize: number
  files: number
  dirs: number
  /** Entries that couldn't be read: the sizes are lower bounds */
  skipped: number
  /** Mounted filesystems inside, not entered */
  mounts: number
}

export interface UsageReport extends Usage {
  path: string
  /** Usage of each direct subdirectory, like du -d 1 */
  children: Record<string, Usage>
}

/** Measures a directory and its subdirectories. It may take long, cancel it with `signal`. */
export async function getDiskUsage(path: string, signal?: AbortSignal): Promise<UsageReport> {
  return (await get(`/files/usage?path=${encodeURIComponent(path)}`, signal)) as UsageReport
}

/** Extensions the server previews, see internal/files/preview.go */
const IMAGE_EXTENSIONS = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'avif', 'bmp', 'ico', 'svg']

export function isImageName(name: string): boolean {
  const dot = name.lastIndexOf('.')
  return dot > 0 && IMAGE_EXTENSIONS.includes(name.slice(dot + 1).toLowerCase())
}

/** Link showing an image in the page, unlike downloadUrl */
export function previewUrl(path: string): string {
  return `/api/files/preview?path=${encodeURIComponent(path)}`
}
