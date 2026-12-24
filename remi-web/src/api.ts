import type { CalendarEvent, Config, Reminder, ReminderInput, SendResult, Session, TodayItem } from './types'

/** Called on any 401 so the app can show the login screen. */
let onUnauthorized = () => {}
export const setUnauthorizedHandler = (fn: () => void) => (onUnauthorized = fn)

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 401 && path !== '/api/login') onUnauthorized()
  if (!res.ok) {
    // The server sends user-facing Spanish messages as {"error": "..."}.
    const data = (await res.json().catch(() => null)) as { error?: string } | null
    throw new Error(data?.error ?? `Error ${res.status}`)
  }
  return (res.status === 204 ? undefined : await res.json()) as T
}

export const api = {
  session: () => request<Session>('GET', '/api/session'),
  login: (password: string) => request<void>('POST', '/api/login', { password }),
  logout: () => request<void>('POST', '/api/logout'),
  config: () => request<Config>('GET', '/api/config'),
  saveSettings: (name: string) => request<void>('PUT', '/api/settings', { name }),
  reminders: () => request<Reminder[]>('GET', '/api/reminders'),
  create: (r: ReminderInput) => request<Reminder>('POST', '/api/reminders', r),
  update: (id: number, r: ReminderInput) => request<Reminder>('PUT', `/api/reminders/${id}`, r),
  remove: (id: number) => request<void>('DELETE', `/api/reminders/${id}`),
  sendNow: (id: number) => request<SendResult>('POST', `/api/reminders/${id}/send`),
  preview: (r: Partial<ReminderInput>) => request<string[]>('POST', '/api/preview', r),
  events: (start: string, end: string) => request<CalendarEvent[]>('GET', `/api/events?start=${start}&end=${end}`),
  today: () => request<TodayItem[]>('GET', '/api/today'),
  testChannels: () => request<SendResult>('POST', '/api/test'),
}
