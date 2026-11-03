import { get, post } from './client'

/**
 * R running, S sleeping, D uninterruptible (disk) sleep, Z zombie,
 * T stopped, t stopped by a debugger, I idle kernel thread, X dead
 */
export type ProcessState = 'R' | 'S' | 'D' | 'Z' | 'T' | 't' | 'I' | 'X'

export interface Process {
  pid: number
  ppid: number
  name: string
  command: string
  /** Kernel threads have no command line, it's shown as "[name]" */
  kernel: boolean
  state: ProcessState
  uid: number
  user: string
  threads: number
  priority: number
  nice: number
  /** Percent of one CPU core, may exceed 100 for multithreaded processes */
  cpu: number
  /** Resident memory in bytes */
  memory: number
  memoryPercent: number
  /** Unix timestamp in seconds */
  startTime: number
}

export interface ProcessesResponse {
  processes: Process[]
  /** Logical CPU cores */
  cores: number
}

export type ProcessSignal = 'TERM' | 'KILL'

export async function getProcesses(): Promise<ProcessesResponse> {
  return (await get('/processes')) as ProcessesResponse
}

export async function signalProcess(pid: number, signal: ProcessSignal): Promise<void> {
  await post('/processes/signal', { pid, signal })
}
