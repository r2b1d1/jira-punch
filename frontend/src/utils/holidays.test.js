import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

let getHolidays
let getAvailableCountries

beforeEach(async () => {
  vi.resetModules() // the module caches responses at load time
  ;({ getHolidays, getAvailableCountries } = await import('./holidays'))
})

afterEach(() => vi.unstubAllGlobals())

const ok = (body) => Promise.resolve({ ok: true, json: () => Promise.resolve(body) })

describe('getHolidays', () => {
  it('returns an empty map without a country and does not hit the network', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    expect((await getHolidays([2026], '')).size).toBe(0)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('merges years, groups names per date and fetches each year once', async () => {
    const fetchMock = vi.fn((url) =>
      ok(
        url.endsWith('/2026/FR')
          ? [
              { date: '2026-01-01', localName: 'Jour de l’an' },
              { date: '2026-01-01', localName: 'Second' },
            ]
          : [{ date: '2027-01-01', localName: 'Jour de l’an' }],
      ),
    )
    vi.stubGlobal('fetch', fetchMock)

    const map = await getHolidays([2026, 2027, 2026], 'FR')
    expect(map.get('2026-01-01')).toEqual(['Jour de l’an', 'Second'])
    expect(map.has('2027-01-01')).toBe(true)
    expect(fetchMock).toHaveBeenCalledTimes(2)

    await getHolidays([2026], 'FR')
    expect(fetchMock).toHaveBeenCalledTimes(2) // served from cache
  })

  it('degrades to no holidays on HTTP or network errors', async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({ ok: false })))
    expect((await getHolidays([2026], 'FR')).size).toBe(0)

    vi.resetModules()
    ;({ getHolidays } = await import('./holidays'))
    vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new Error('offline'))))
    expect((await getHolidays([2026], 'FR')).size).toBe(0)
  })
})

describe('getAvailableCountries', () => {
  it('maps API entries to code/name pairs', async () => {
    vi.stubGlobal('fetch', vi.fn(() => ok([{ countryCode: 'FR', name: 'France' }])))
    expect(await getAvailableCountries()).toEqual([{ code: 'FR', name: 'France' }])
  })

  it('returns an empty list when the request fails', async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new Error('offline'))))
    expect(await getAvailableCountries()).toEqual([])
  })
})
