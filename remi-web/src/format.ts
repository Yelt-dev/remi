import type { Reminder } from './types'

export const CHANNEL_LABEL: Record<string, string> = { telegram: 'Telegram', email: 'Email', whatsapp: 'WhatsApp' }
const channelName = (c: string) => CHANNEL_LABEL[c] ?? c

const DAYS = ['Dom', 'Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb']

/** Local date as YYYY-MM-DD (not toISOString, which is UTC). */
export function isoDate(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** "2027-05-10" → "10/05" (or "10/05/2027" with the year). */
export function shortDate(iso: string, withYear = false): string {
  const [y, m, d] = iso.split('-')
  return withYear ? `${d}/${m}/${y}` : `${d}/${m}`
}

/** One-line summary for lists: "Lun, Mié · 20:00 · hasta 21/01". */
export function summary(r: Reminder): string {
  const day = Number(r.date.split('-')[2])
  const start = new Date(`${r.date}T12:00:00`)
  const when = {
    none: `El ${shortDate(r.date, true)}`,
    daily: 'Cada día',
    weekly: (r.weekdays.length ? r.weekdays : [start.getDay()])
      // show Monday first, Sunday last
      .slice()
      .sort((a, b) => ((a + 6) % 7) - ((b + 6) % 7))
      .map((d) => DAYS[d])
      .join(', '),
    monthly: `Cada mes el ${day}`,
    yearly: `Cada año el ${shortDate(r.date)}`,
  }[r.repeat]
  const parts = [when, r.times.join(', ')]
  const early = r.before.filter((n) => n > 0)
  if (early.length) parts.push(`aviso ${early.join(', ')} ${early.length === 1 && early[0] === 1 ? 'día' : 'días'} antes`)
  if (r.end_date) parts.push(`hasta ${shortDate(r.end_date)}`)
  return parts.join(' · ')
}

export function describeResult(result: Record<string, string>): string {
  const entries = Object.entries(result)
  if (!entries.length) return 'No hay canales configurados'
  const ok = entries.filter(([, v]) => v === 'ok').map(([k]) => channelName(k))
  const failed = entries.filter(([, v]) => v !== 'ok').map(([k]) => channelName(k))
  return [ok.length ? `Enviado por ${ok.join(', ')}` : '', failed.length ? `falló ${failed.join(', ')}` : '']
    .filter(Boolean)
    .join(' · ')
}
