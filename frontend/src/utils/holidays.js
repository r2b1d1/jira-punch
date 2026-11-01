// Free, keyless, CORS-enabled public holiday API: https://date.nager.at
const API_BASE = 'https://date.nager.at/api/v3/PublicHolidays'
const COUNTRIES = ['FR']

const yearCache = new Map() // year -> Promise<Map<isoDate, string[]>>

async function fetchYear(year) {
  if (yearCache.has(year)) return yearCache.get(year)

  const promise = Promise.all(
    COUNTRIES.map((country) =>
      fetch(`${API_BASE}/${year}/${country}`)
        .then((res) => (res.ok ? res.json() : []))
        .catch(() => [])
    )
  ).then((results) => {
    const map = new Map()
    for (const holidays of results) {
      for (const holiday of holidays) {
        const names = map.get(holiday.date) || []
        names.push(holiday.localName)
        map.set(holiday.date, names)
      }
    }
    return map
  })

  yearCache.set(year, promise)
  return promise
}

export async function getHolidays(years) {
  const maps = await Promise.all([...new Set(years)].map(fetchYear))
  const merged = new Map()
  for (const map of maps) {
    for (const [date, names] of map) merged.set(date, names)
  }
  return merged
}
