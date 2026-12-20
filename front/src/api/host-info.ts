import { get } from './client'

export interface HostInfoResponse {
  temporarySession: boolean
  hostname: string
  uptime: number
  bootTime: number
  procs: number
  os: string
  platform: string
  platformFamily: string
  platformVersion: string
  kernelVersion: string
  kernelArch: string
  virtualizationSystem: string
  virtualizationRole: string
  hostID: string
}

export async function getHostInfo(): Promise<HostInfoResponse> {
  return (await get('/host-info')) as HostInfoResponse
}
