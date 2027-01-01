import { get, getStream, post } from '../client'

export type DockerContainersSummaryResponse = Record<string, DockerContainerSummary>

export type DockerContainerState =
  'created' | 'running' | 'paused' | 'restarting' | 'removing' | 'exited' | 'dead'

export type DockerMountType = 'bind' | 'volume' | 'tmpfs' | 'npipe' | 'cluster' | 'image'

export type DockerMountPropagation =
  'rprivate' | 'private' | 'rshared' | 'shared' | 'rslave' | 'slave'

export interface DockerEngine {
  name: 'docker' | 'podman'
  version: string
  apiVersion: string
  host: string
}

export interface DockerPort {
  ip?: string
  privatePort: number
  publicPort?: number
  type: string
}

export interface DockerHostConfig {
  networkMode?: string
  annotations?: Record<string, string>
}

export interface DockerMountPoint {
  type?: DockerMountType
  name?: string
  source: string
  destination: string
  driver?: string
  mode: string
  rw: boolean
  propagation: DockerMountPropagation | ''
}

export interface DockerContainerSummary {
  id: string
  names: string[]
  image: string
  imageId: string
  command: string
  /** Unix timestamp in seconds */
  created: number
  ports: DockerPort[]
  sizeRw?: number
  sizeRootFs?: number
  labels: Record<string, string> | null
  state: DockerContainerState
  status: string
  hostConfig: DockerHostConfig
  networks: string[]
  mounts: DockerMountPoint[]
}

export interface DockerImageSummary {
  id: string
  parentId?: string
  repoTags: string[]
  repoDigests: string[]
  /** Unix timestamp in seconds */
  created: number
  size: number
  labels: Record<string, string> | null
  /** Names of containers created from the image */
  containers: string[]
}

export interface DockerVolumeSummary {
  name: string
  driver: string
  mountpoint: string
  scope: string
  /** RFC 3339 date */
  createdAt?: string
  labels: Record<string, string> | null
  /** Size in bytes, -1 if unknown */
  size: number
  /** Names of containers using the volume */
  containers: string[]
}

export interface DockerNetworkSummary {
  id: string
  name: string
  driver: string
  scope: string
  /** RFC 3339 date */
  created: string
  internal: boolean
  enableIPv6: boolean
  subnets: { subnet: string; gateway?: string }[]
  labels: Record<string, string> | null
  /** Names of containers attached to the network */
  containers: string[]
}

export interface DockerPruneResponse {
  deleted: number
  spaceReclaimed: number
}

/** Raw inspect response of the daemon, see the Docker Engine API reference */
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type DockerInspect = Record<string, any>

export type DockerContainerAction = 'start' | 'stop' | 'restart' | 'remove'

export async function getDockerInfo(): Promise<DockerEngine> {
  return (await get('/docker/info')) as DockerEngine
}

export async function getDockerContainersSummary(): Promise<DockerContainersSummaryResponse> {
  return (await get('/docker/containers')) as DockerContainersSummaryResponse
}

export async function inspectDockerContainer(id: string): Promise<DockerInspect> {
  return (await get(`/docker/containers/${encodeURIComponent(id)}`)) as DockerInspect
}

export type LogStream = 'all' | 'stdout' | 'stderr'

function logsPath(id: string, stream: LogStream) {
  return `/docker/containers/${encodeURIComponent(id)}/logs?stream=${stream}`
}

export async function getContainerLogs(
  id: string,
  stream: LogStream,
  tail: number,
  follow: boolean,
  signal: AbortSignal,
) {
  const { stream: body, headers } = await getStream(
    `${logsPath(id, stream)}&tail=${tail}&follow=${follow ? 1 : 0}`,
    signal,
  )
  const size = headers.get('X-Log-File-Size')
  return { stream: body, fileSize: size === null ? undefined : Number(size) }
}

export function containerLogsDownloadUrl(id: string, stream: LogStream) {
  return `/api${logsPath(id, stream)}&download=1`
}

export async function dockerContainersAction(
  action: DockerContainerAction,
  ids: string[],
  force = false,
): Promise<void> {
  await post(`/docker/containers/${action}`, { ids, force })
}

export async function getDockerImages(): Promise<DockerImageSummary[]> {
  return (await get('/docker/images')) as DockerImageSummary[]
}

export async function inspectDockerImage(id: string): Promise<DockerInspect> {
  return (await get(`/docker/images/${encodeURIComponent(id)}`)) as DockerInspect
}

/** Removes images by ID or reference. Removing one of several tags of an image only untags it. */
export async function removeDockerImages(ids: string[], force = false): Promise<void> {
  await post('/docker/images/remove', { ids, force })
}

/** Removes dangling images, or every image without containers if `all` is set. */
export async function pruneDockerImages(all: boolean): Promise<DockerPruneResponse> {
  return (await post('/docker/images/prune', { all })) as DockerPruneResponse
}

export async function getDockerVolumes(): Promise<DockerVolumeSummary[]> {
  return (await get('/docker/volumes')) as DockerVolumeSummary[]
}

export async function inspectDockerVolume(name: string): Promise<DockerInspect> {
  return (await get(`/docker/volumes/${encodeURIComponent(name)}`)) as DockerInspect
}

export async function removeDockerVolumes(names: string[], force = false): Promise<void> {
  await post('/docker/volumes/remove', { names, force })
}

/** Removes every volume not used by a container. */
export async function pruneDockerVolumes(): Promise<DockerPruneResponse> {
  return (await post('/docker/volumes/prune', {})) as DockerPruneResponse
}

export async function getDockerNetworks(): Promise<DockerNetworkSummary[]> {
  return (await get('/docker/networks')) as DockerNetworkSummary[]
}

export async function inspectDockerNetwork(id: string): Promise<DockerInspect> {
  return (await get(`/docker/networks/${encodeURIComponent(id)}`)) as DockerInspect
}

export type CpuSamples = Record<string, { total: number; read: string }>
export async function getDockerCpu(): Promise<CpuSamples> {
  return (await get('/docker/cpu')) as CpuSamples
}
