import { get } from './client'

export interface MemoryStats {
  total: number
  available: number
  used: number
  usedPercent: number
  free: number
  swapTotal: number
  swapFree: number
}

export interface SystemStatsResponse {
  memoryStats: MemoryStats
  cpuUsage: number[]
}

export async function getSystemStats(): Promise<SystemStatsResponse> {
  return (await get('/system-stats')) as SystemStatsResponse
}
