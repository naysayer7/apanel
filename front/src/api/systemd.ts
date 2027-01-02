import { get, post } from './client'

/** "system", or "user" for the services of the user the panel runs as */
export type Scope = 'system' | 'user'

export type ServiceAction = 'start' | 'stop' | 'restart' | 'reload' | 'enable' | 'disable'

export interface Service {
  name: string
  description: string
  /** "loaded", "not-found", "masked"... or "not-loaded" for installed files systemd hasn't loaded */
  load: string
  /** "active", "inactive", "failed", "activating", "deactivating", "reloading" */
  active: string
  /** Type specific: "running", "exited", "dead"... */
  sub: string
  /** The service the panel itself runs in */
  self?: boolean
}

export interface ServiceDetails {
  name: string
  description: string
  load: string
  active: string
  sub: string
  unitFileState?: string
  preset?: string
  type?: string
  /** Result of the last run: "success", "exit-code", "signal", "timeout"... */
  result?: string
  exitStatus: number
  restart?: string
  restarts: number
  mainPid: number
  user?: string
  group?: string
  workingDirectory?: string
  /** Unix timestamps in seconds, 0 when it never happened */
  activeSince: number
  inactiveSince: number
  stateChanged: number
  /** Absent when not tracked */
  memory?: number
  cpuNanos?: number
  tasks?: number
  fragmentPath?: string
  dropInPaths: string[]
  documentation: string[]
  canStart: boolean
  canStop: boolean
  canReload: boolean
  requires: string[]
  wants: string[]
  after: string[]
  before: string[]
  wantedBy: string[]
  requiredBy: string[]
  triggeredBy: string[]
  /** Unit file with its drop-ins, as systemctl cat shows them */
  file?: string
  self?: boolean
}

export interface LogEntry {
  /** Unix time in microseconds */
  time: number
  /** 0 emergency, 1 alert, 2 critical, 3 error, 4 warning, 5 notice, 6 info, 7 debug */
  priority: number
  message: string
  pid?: number
  identifier?: string
  cursor: string
}

export interface Logs {
  entries: LogEntry[]
  /** Why entries may be missing, e.g. no permission to read the system journal */
  warning?: string
}

function servicePath(name: string, suffix = '') {
  return `/systemd/services/${encodeURIComponent(name)}${suffix}`
}

export async function getServices(scope: Scope): Promise<Service[]> {
  return (await get(`/systemd/services?scope=${scope}`)) as Service[]
}

/**
 * Startup states by service name: "enabled", "disabled", "static", "masked", "indirect"...
 * systemd takes much longer for them than for the list, so they are fetched separately.
 */
export async function getUnitFileStates(scope: Scope): Promise<Record<string, string>> {
  return (await get(`/systemd/unit-files?scope=${scope}`)) as Record<string, string>
}

export async function getService(scope: Scope, name: string): Promise<ServiceDetails> {
  return (await get(`${servicePath(name)}?scope=${scope}`)) as ServiceDetails
}

export async function serviceAction(scope: Scope, name: string, action: ServiceAction) {
  await post(`${servicePath(name, `/${action}`)}?scope=${scope}`, {})
}

/** The last `lines` entries up to `priority` (7: everything), oldest first */
export async function getLogs(
  scope: Scope,
  name: string,
  lines: number,
  priority: number,
): Promise<Logs> {
  return (await get(
    `${servicePath(name, '/logs')}?scope=${scope}&lines=${lines}&priority=${priority}`,
  )) as Logs
}

/** Server-sent events of new entries after `cursor`, for an EventSource */
export function followLogsUrl(scope: Scope, name: string, priority: number, cursor?: string) {
  const query = new URLSearchParams({ scope, priority: String(priority) })
  if (cursor) query.set('cursor', cursor)
  return `/api${servicePath(name, '/logs/follow')}?${query}`
}

export function serviceLogsDownloadUrl(scope: Scope, name: string, priority: number) {
  return `/api${servicePath(name, '/logs/download')}?scope=${scope}&priority=${priority}`
}
