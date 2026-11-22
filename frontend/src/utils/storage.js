// Thin wrapper around localStorage for persisted user preferences (locale,
// theme, etc). Failures (private browsing, storage disabled) are swallowed -
// the preference just won't persist, which is better than breaking the app.

export function loadPreference(key, fallback) {
  try {
    return localStorage.getItem(key) ?? fallback
  } catch {
    return fallback
  }
}

export function savePreference(key, value) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // ignore
  }
}
