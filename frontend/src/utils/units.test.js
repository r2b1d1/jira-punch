import { describe, expect, it } from 'vitest'
import { formatHoursInUnit, HOURS_PER_DAY } from './units'

describe('formatHoursInUnit', () => {
  it('formats hours and trims trailing zeros', () => {
    expect(formatHoursInUnit(2, 'hours')).toBe('2h')
    expect(formatHoursInUnit(2.5, 'hours')).toBe('2.5h')
    expect(formatHoursInUnit(0, 'hours')).toBe('0h')
  })

  it('converts to days using the working-day length', () => {
    expect(formatHoursInUnit(HOURS_PER_DAY, 'days')).toBe('1d')
    expect(formatHoursInUnit(12, 'days')).toBe('1.5d')
  })
})
