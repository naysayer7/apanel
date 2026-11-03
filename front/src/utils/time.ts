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
