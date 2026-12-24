import { reactive } from 'vue'
import { api } from './api'
import type { Config, Reminder, Session, TodayItem } from './types'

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
})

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

export const kindOf = (id: string) => store.config?.kinds.find((k) => k.id === id)
