const DAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
const DAY_NAMES = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat']
const MONTHS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
]

const MACROS: Record<string, string> = {
  '@reboot': 'At boot',
  '@hourly': 'Every hour',
  '@daily': 'Every day at 00:00',
  '@midnight': 'Every day at 00:00',
  '@weekly': 'Every Sunday at 00:00',
  '@monthly': 'On the 1st of every month at 00:00',
  '@yearly': 'Every year on January 1 at 00:00',
  '@annually': 'Every year on January 1 at 00:00',
}

const NUMBER = /^\d+$/
const NUMBER_LIST = /^\d+(,\d+)*$/

/**
 * Describes common cron schedules in words, e.g. "Every day at 03:00".
 * Returns an empty string for schedules too unusual to describe.
 */
export function describeSchedule(schedule: string): string {
  const macro = MACROS[schedule.toLowerCase()]
  if (macro) return macro

  const fields = schedule.trim().split(/\s+/)
  if (fields.length !== 5) return ''
  const [minute, hour, dom, month, dow] = fields as [string, string, string, string, string]

  let time: string
  if (minute === '*' && hour === '*') {
    time = 'every minute'
  } else if (/^\*\/\d+$/.test(minute) && hour === '*') {
    time = `every ${minute.slice(2)} minutes`
  } else if (NUMBER.test(minute) && hour === '*') {
    time = `every hour at :${pad(minute)}`
  } else if (NUMBER.test(minute) && /^\*\/\d+$/.test(hour)) {
    time = `every ${hour.slice(2)} hours at :${pad(minute)}`
  } else if (NUMBER.test(minute) && NUMBER_LIST.test(hour)) {
    time =
      'at ' +
      hour
        .split(',')
        .map((h) => `${pad(h)}:${pad(minute)}`)
        .join(', ')
  } else {
    return ''
  }

  let days: string
  if (dom === '*' && month === '*' && dow === '*') {
    days = time.startsWith('every') ? '' : 'every day'
  } else if (dom === '*' && month === '*') {
    const names = describeWeekdays(dow)
    if (!names) return ''
    days = `every ${names}`
  } else if (NUMBER_LIST.test(dom) && dow === '*') {
    const dates = dom.split(',').map(ordinal).join(', ')
    if (month === '*') {
      days = `on the ${dates} of every month`
    } else if (NUMBER.test(month) && MONTHS[Number(month) - 1]) {
      days = `on ${MONTHS[Number(month) - 1]} ${dom.split(',').join(', ')}`
    } else {
      return ''
    }
  } else {
    return ''
  }

  const text = [days, time].filter(Boolean).join(' ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}

/** "1-5" → "Monday–Friday", "sat,sun" → "Saturday, Sunday" */
function describeWeekdays(field: string): string {
  const parts = field.split(',').map((part) => {
    const [from, to] = part.split('-')
    const fromName = weekday(from)
    if (to === undefined) return fromName
    const toName = weekday(to)
    return fromName && toName ? `${fromName}–${toName}` : ''
  })
  return parts.every(Boolean) ? parts.join(', ') : ''
}

function weekday(value: string | undefined): string {
  if (value === undefined) return ''
  const index = NUMBER.test(value) ? Number(value) % 7 : DAY_NAMES.indexOf(value.toLowerCase())
  return DAYS[index] ?? ''
}

function ordinal(value: string): string {
  const n = Number(value)
  const suffix =
    n % 10 === 1 && n !== 11
      ? 'st'
      : n % 10 === 2 && n !== 12
        ? 'nd'
        : n % 10 === 3 && n !== 13
          ? 'rd'
          : 'th'
  return n + suffix
}

function pad(value: string): string {
  return value.padStart(2, '0')
}
