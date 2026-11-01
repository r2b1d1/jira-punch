// Monday-based week, following French/EU convention.
const START_OF_WEEK = 1

function parseISODate(value) {
  if (value instanceof Date) return new Date(value)
  const [y, m, d] = String(value).split('-').map(Number)
  return new Date(y, m - 1, d)
}

export function toISODate(date) {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

export function getWeekRange(referenceDate) {
  const date = parseISODate(referenceDate)
  const day = date.getDay() // 0 = Sunday .. 6 = Saturday
  const diff = (day === 0 ? 7 : day) - START_OF_WEEK
  const start = new Date(date.getFullYear(), date.getMonth(), date.getDate() - diff)
  const end = new Date(start.getFullYear(), start.getMonth(), start.getDate() + 6)
  return { start, end }
}

export function getMonthRange(referenceDate) {
  const date = parseISODate(referenceDate)
  const start = new Date(date.getFullYear(), date.getMonth(), 1)
  const end = new Date(date.getFullYear(), date.getMonth() + 1, 0)
  return { start, end }
}

export function getCustomRange(rangeStart, rangeEnd) {
  const start = parseISODate(rangeStart)
  const end = parseISODate(rangeEnd)
  return end < start ? { start: end, end: start } : { start, end }
}

export function enumerateDays(start, end) {
  const days = []
  const cursor = new Date(start)
  while (cursor <= end) {
    days.push(new Date(cursor))
    cursor.setDate(cursor.getDate() + 1)
  }
  return days
}

export function getPeriodDays(periodType, referenceDate, rangeStart, rangeEnd) {
  if (periodType === 'month') {
    const { start, end } = getMonthRange(referenceDate)
    return enumerateDays(start, end)
  }
  if (periodType === 'custom' && rangeStart && rangeEnd) {
    const { start, end } = getCustomRange(rangeStart, rangeEnd)
    return enumerateDays(start, end)
  }
  const { start, end } = getWeekRange(referenceDate)
  return enumerateDays(start, end)
}

export function shiftReferenceDate(referenceDate, periodType, direction) {
  const date = parseISODate(referenceDate)
  if (periodType === 'month') {
    return new Date(date.getFullYear(), date.getMonth() + direction, 1)
  }
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + direction * 7)
}

export function isWeekend(date) {
  const day = date.getDay()
  return day === 0 || day === 6
}

function capitalize(s) {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export function formatPeriodLabel(periodType, start, end, locale) {
  if (periodType === 'month') {
    return capitalize(new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric' }).format(start))
  }
  const sameYear = start.getFullYear() === end.getFullYear()
  const startFmt = new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short', year: sameYear ? undefined : 'numeric' })
  const endFmt = new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short', year: 'numeric' })
  return `${startFmt.format(start)} – ${endFmt.format(end)}`
}

export { parseISODate }
