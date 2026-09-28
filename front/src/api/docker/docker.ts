import { get, post } from '../client'

export type DockerContainersSummaryResponse = Record<string, DockerContainerSummary>

export type DockerContainerState =
  'created' | 'running' | 'paused' | 'restarting' | 'removing' | 'exited' | 'dead'

export type DockerMountType = 'bind' | 'volume' | 'tmpfs' | 'npipe' | 'cluster' | 'image'

export type DockerMountPropagation =
  'rprivate' | 'private' | 'rshared' | 'shared' | 'rslave' | 'slave'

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
  mounts: DockerMountPoint[]
}

export async function getDockerContainersSummary(): Promise<DockerContainersSummaryResponse> {
  return (await get('/docker/containers')) as DockerContainersSummaryResponse
}

export async function startDockerContainer(containerId: string): Promise<void> {
  await post(`/docker/containers/start`, { containerId })
}

export async function stopDockerContainer(containerId: string): Promise<void> {
  await post(`/docker/containers/stop`, { containerId })
}
