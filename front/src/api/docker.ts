import { get } from './client'

export type DockerStatsResponse = DockerContainerStat[]

export interface DockerContainerStat {
  containerID: string
  name: string
  image: string
  status: string
  running: number
}

export async function getDockerStat(): Promise<DockerStatsResponse> {
  return (await get('/docker')) as DockerStatsResponse
}
