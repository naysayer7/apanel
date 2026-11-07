const relativeTimeFormat = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })
const relativeTimeUnits: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 24 * 3600],
  ['month', 30 * 24 * 3600],
  ['week', 7 * 24 * 3600],
  ['day', 24 * 3600],
  ['hour', 3600],
  ['minute', 60],
  ['second', 1],
]

/** Formats a date as "3 weeks ago". Numbers are Unix timestamps in seconds. */
export function formatRelativeTime(date: number | string): string {
  const time = typeof date === 'number' ? date * 1000 : Date.parse(date)
  if (!time || time <= 0) return '-'
  const seconds = (time - Date.now()) / 1000
  for (const [unit, unitSeconds] of relativeTimeUnits) {
    if (Math.abs(seconds) >= unitSeconds || unit === 'second') {
      return relativeTimeFormat.format(Math.round(seconds / unitSeconds), unit)
    }
  }
  return '-'
}

/** Formats a date as a full local date and time. Numbers are Unix timestamps in seconds. */
export function formatDate(date: number | string): string {
  const time = typeof date === 'number' ? date * 1000 : Date.parse(date)
  if (!time || time <= 0) return '-'
  return new Date(time).toLocaleString()
}

/** Formats a duration in seconds as "45.2s", "12m 5s", "3h 20m" or "2d 4h" */
export function formatDuration(seconds: number): string {
  if (seconds < 60) return `${seconds.toFixed(seconds < 10 ? 2 : 1)}s`
  const units: [string, number][] = [
    ['d', 86400],
    ['h', 3600],
    ['m', 60],
    ['s', 1],
  ]
  const parts: string[] = []
  let rest = Math.floor(seconds)
  for (const [unit, size] of units) {
    const value = Math.floor(rest / size)
    rest -= value * size
    if (value > 0 || parts.length > 0) parts.push(`${value}${unit}`)
    if (parts.length === 2) break
  }
  return parts.join(' ')
}
