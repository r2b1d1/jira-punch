import { describe, expect, it } from 'vitest'
import {
  enumerateDays,
  getCustomRange,
  getMonthRange,
  getPeriodDays,
  getWeekRange,
  isWeekend,
  shiftReferenceDate,
  toISODate,
} from './period'

describe('toISODate', () => {
  it('zero-pads month and day', () => {
    expect(toISODate(new Date(2026, 0, 5))).toBe('2026-01-05')
  })
})

describe('getWeekRange', () => {
  it('starts on Monday and ends on Sunday', () => {
    // 2026-03-04 is a Wednesday
    const { start, end } = getWeekRange('2026-03-04')
    expect(toISODate(start)).toBe('2026-03-02')
    expect(toISODate(end)).toBe('2026-03-08')
  })

  it('treats Sunday as the last day of its week', () => {
    const { start, end } = getWeekRange('2026-03-08')
    expect(toISODate(start)).toBe('2026-03-02')
    expect(toISODate(end)).toBe('2026-03-08')
  })

  it('crosses month and year boundaries', () => {
    const { start, end } = getWeekRange('2026-01-01') // Thursday
    expect(toISODate(start)).toBe('2025-12-29')
    expect(toISODate(end)).toBe('2026-01-04')
  })
})

describe('getMonthRange', () => {
  it('covers the whole month, including leap February', () => {
    const { start, end } = getMonthRange('2028-02-10')
    expect(toISODate(start)).toBe('2028-02-01')
    expect(toISODate(end)).toBe('2028-02-29')
  })
})

describe('getCustomRange', () => {
  it('swaps a reversed range', () => {
    const { start, end } = getCustomRange('2026-03-10', '2026-03-01')
    expect(toISODate(start)).toBe('2026-03-01')
    expect(toISODate(end)).toBe('2026-03-10')
  })
})

describe('enumerateDays', () => {
  it('includes both endpoints', () => {
    const days = enumerateDays(new Date(2026, 2, 1), new Date(2026, 2, 3))
    expect(days.map(toISODate)).toEqual(['2026-03-01', '2026-03-02', '2026-03-03'])
  })
})

describe('getPeriodDays', () => {
  it('returns 7 days for a week, a full month, and a custom range', () => {
    expect(getPeriodDays('week', '2026-03-04')).toHaveLength(7)
    expect(getPeriodDays('month', '2026-03-04')).toHaveLength(31)
    expect(getPeriodDays('custom', '2026-03-04', '2026-03-01', '2026-03-05')).toHaveLength(5)
  })

  it('falls back to the week when the custom range is incomplete', () => {
    expect(getPeriodDays('custom', '2026-03-04', null, null)).toHaveLength(7)
  })
})

describe('shiftReferenceDate', () => {
  it('moves by one week or one month', () => {
    expect(toISODate(shiftReferenceDate('2026-03-04', 'week', 1))).toBe('2026-03-11')
    expect(toISODate(shiftReferenceDate('2026-03-04', 'week', -1))).toBe('2026-02-25')
    expect(toISODate(shiftReferenceDate('2026-12-15', 'month', 1))).toBe('2027-01-01')
  })
})

describe('isWeekend', () => {
  it('flags Saturday and Sunday only', () => {
    expect(isWeekend(new Date(2026, 2, 7))).toBe(true)
    expect(isWeekend(new Date(2026, 2, 8))).toBe(true)
    expect(isWeekend(new Date(2026, 2, 9))).toBe(false)
  })
})
