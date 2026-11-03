import { get, post } from './client'

export interface Release {
  /** Tag, e.g. "v0.2.0" */
  version: string
  /** Markdown */
  notes: string
  url: string
  /** RFC 3339 date */
  publishedAt: string
}

export interface UpdateStatus {
  /** "dev" for development builds */
  current: string
  /** Absent until the first successful check */
  latest?: Release
  updateAvailable: boolean
  /** Why the panel can't update itself, if it can't */
  cannotUpdate?: string
  /** RFC 3339 date */
  checkedAt?: string
  checkError?: string
  autoUpdate: boolean
}

/** Returns the update status, `check` asks GitHub instead of using the last result (cached for an hour). */
export async function getUpdateStatus(check = false): Promise<UpdateStatus> {
  return (await get(check ? '/update?check' : '/update')) as UpdateStatus
}

/** Installs the latest release. The server restarts right after responding. */
export async function applyUpdate(): Promise<void> {
  await post('/update/apply', {})
}

export async function setAutoUpdate(enabled: boolean): Promise<void> {
  await post('/update/auto', { enabled })
}
