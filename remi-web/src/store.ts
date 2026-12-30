import { reactive, watch } from 'vue'
import { api } from './api'
import type { Config, Reminder, Session, TodayItem } from './types'

type Panels = { today: boolean; list: boolean }
const PANELS_KEY = 'remi.collapsed'

// Collapsed side cards are a per-browser convenience: storage may be blocked,
// and then they simply start expanded.
function loadPanels(): Panels {
  try {
    return { today: false, list: false, ...JSON.parse(localStorage.getItem(PANELS_KEY) ?? '{}') }
  } catch {
    return { today: false, list: false }
  }
}

// A tiny shared store: the app has one screen and a handful of lists, so a
// reactive object is enough (no Pinia).
export const store = reactive({
  session: null as Session | null,
  config: null as Config | null,
  reminders: [] as Reminder[],
  today: [] as TodayItem[],
  /** Bumped after every change so the calendar refetches its range. */
  version: 0,
  editor: { show: false, id: null as number | null, date: null as string | null },
  settingsOpen: false,
  /** Side cards folded into their corner button. */
  collapsed: loadPanels(),
})

watch(
  () => ({ ...store.collapsed }),
  (v) => {
    try {
      localStorage.setItem(PANELS_KEY, JSON.stringify(v))
    } catch {
      // storage unavailable: the state just doesn't survive a reload
    }
  },
)

export async function logout() {
  await api.logout()
  store.session = { required: true, authenticated: false }
}

export async function loadConfig() {
  store.config = await api.config()
}

export async function refresh() {
  const [reminders, today] = await Promise.all([api.reminders(), api.today()])
  store.reminders = reminders
  store.today = today
  store.version++
}

export function openEditor(id: number | null = null, date: string | null = null) {
  store.editor = { show: true, id, date }
}

/** "viernes, 26 de diciembre": the "Hoy" card title and its collapsed tooltip. */
export const todayTitle = new Date().toLocaleDateString('es', { weekday: 'long', day: 'numeric', month: 'long' })

export const kindOf =(id: string) => store.config?.kinds.find((k) => k.id === id)
