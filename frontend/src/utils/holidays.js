// Free, keyless, CORS-enabled public holiday API: https://date.nager.at
const HOLIDAYS_API = 'https://date.nager.at/api/v3/PublicHolidays'
const COUNTRIES_API = 'https://date.nager.at/api/v3/AvailableCountries'

const yearCache = new Map() // "year:country" -> Promise<Map<isoDate, string[]>>
let countriesPromise = null

async function fetchYear(year, country) {
  const key = `${year}:${country}`
  if (yearCache.has(key)) return yearCache.get(key)

  const promise = fetch(`${HOLIDAYS_API}/${year}/${country}`)
    .then((res) => (res.ok ? res.json() : []))
    .catch(() => [])
    .then((holidays) => {
      const map = new Map()
      for (const holiday of holidays) {
        const names = map.get(holiday.date) || []
        names.push(holiday.localName)
        map.set(holiday.date, names)
      }
      return map
    })

  yearCache.set(key, promise)
  return promise
}

// Returns a map of ISO date -> holiday name(s) for the given years, in the
// given country (an ISO 3166-1 alpha-2 code, e.g. "FR"). Returns an empty
// map if no country is set.
export async function getHolidays(years, country) {
  if (!country) return new Map()

  const maps = await Promise.all([...new Set(years)].map((year) => fetchYear(year, country)))
  const merged = new Map()
  for (const map of maps) {
    for (const [date, names] of map) merged.set(date, names)
  }
  return merged
}

// Returns the list of countries the API has holiday data for, as
// { code, name } pairs, for populating the country picker.
export async function getAvailableCountries() {
  if (!countriesPromise) {
    countriesPromise = fetch(COUNTRIES_API)
      .then((res) => (res.ok ? res.json() : []))
      .then((list) => list.map((c) => ({ code: c.countryCode, name: c.name })))
      .catch(() => [])
  }
  return countriesPromise
}
