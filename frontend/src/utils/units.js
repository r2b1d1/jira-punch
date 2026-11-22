export const HOURS_PER_DAY = 8

function trimTrailingZero(value) {
  return parseFloat(value.toFixed(1)).toString()
}

// Formats a duration given in hours as either "Xh" or "Xd", so a logged
// total and an estimate can always be shown side by side in the same unit.
export function formatHoursInUnit(hours, unit) {
  if (unit === 'days') {
    return `${trimTrailingZero(hours / HOURS_PER_DAY)}d`
  }
  return `${trimTrailingZero(hours)}h`
}
