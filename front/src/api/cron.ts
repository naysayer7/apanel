import { get } from './client'

export interface CronJob {
  /** File the job is defined in, or "crontab -l" */
  source: string
  line: number
  user: string
  /** As written: "01 * * * *", "@daily", "@reboot"... */
  schedule: string
  command: string
  /** Unix timestamp in seconds, absent for @reboot jobs and invalid schedules */
  nextRun?: number
  /** Why the schedule couldn't be parsed */
  error?: string
}

/** A script in /etc/cron.{hourly,daily,weekly,monthly}, run by run-parts */
export interface CronScript {
  period: 'hourly' | 'daily' | 'weekly' | 'monthly'
  path: string
  /** run-parts skips files that aren't executable */
  executable: boolean
}

export interface AnacronJob {
  /** Days ("1", "7") or "@monthly" */
  period: string
  /** Minutes to wait after anacron starts */
  delay: string
  id: string
  command: string
}

export interface CronTables {
  jobs: CronJob[]
  scripts: CronScript[]
  anacron: AnacronJob[]
  warnings: string[]
}

export async function getCronTables(): Promise<CronTables> {
  return (await get('/cron')) as CronTables
}
