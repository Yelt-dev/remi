// Mirrors the JSON returned by remi-server (api.go, store.go, kinds.go).

export type Repeat = 'none' | 'daily' | 'weekly' | 'monthly' | 'yearly'
export type Channel = 'telegram' | 'email' | 'whatsapp'

export interface Kind {
  id: string
  emoji: string
  label: string
  subject: string
  placeholder: string
  required: boolean
  amount: boolean
  before: boolean
  repeat: Repeat
  time: string
  color: string
}

export interface Reminder {
  id: number
  kind: string
  subject: string
  amount: string
  date: string // YYYY-MM-DD
  end_date: string // '' = never ends
  times: string[] // HH:MM
  repeat: Repeat
  weekdays: number[] // 0 = Sunday
  before: number[]
  channels: Channel[] // [] = every configured channel
  active: boolean
}

export type ReminderInput = Omit<Reminder, 'id'>

export interface Config {
  channels: Channel[]
  configured: Channel[]
  kinds: Kind[]
  name: string
}

export interface CalendarEvent {
  id: number
  date: string
  times: string[]
  title: string
  kind: string
  emoji: string
  color: string
  active: boolean
}

export type NoticeStatus = 'pending' | 'sent' | 'failed' | 'missed' | 'paused'

export interface TodayItem {
  id: number
  time: string
  message: string
  kind: string
  emoji: string
  color: string
  active: boolean
  status: NoticeStatus
  sent?: { at: string; result: string }
}

export interface Session {
  required: boolean
  authenticated: boolean
}

/** Channel → "ok" | "error: …" */
export type SendResult = Record<string, string>
