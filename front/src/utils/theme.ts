import { ref } from 'vue'

/** "system" follows the browser's light/dark preference */
export type Theme = 'system' | 'light' | 'dark'

/** Also read by the inline script of index.html, which applies the theme before the first paint */
const STORAGE_KEY = 'apanel-theme'

function load(): Theme {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'light' || saved === 'dark') return saved
  } catch {
    // Storage may be blocked, e.g. in some private windows
  }
  return 'system'
}

/** The chosen theme, a per-browser preference */
export const theme = ref<Theme>(load())

/** Applies a theme: the colors of vars.css follow color-scheme, which data-theme overrides */
export function setTheme(value: Theme) {
  theme.value = value
  const root = document.documentElement
  if (value === 'system') root.removeAttribute('data-theme')
  else root.setAttribute('data-theme', value)
  try {
    if (value === 'system') localStorage.removeItem(STORAGE_KEY)
    else localStorage.setItem(STORAGE_KEY, value)
  } catch {
    // Applies for this visit only
  }
}
