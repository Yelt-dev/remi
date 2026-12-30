<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NCalendar, NCard, NPopover } from 'naive-ui'
import { api } from '../api'
import { isoDate } from '../format'
import { KIND_ICON } from '../icons'
import { openEditor, store } from '../store'
import type { CalendarEvent } from '../types'
import KindIcon from './KindIcon.vue'

const MAX_CHIPS = 3
const now = new Date()
const panel = ref({ year: now.getFullYear(), month: now.getMonth() + 1 }) // month is 1-based
const events = ref<CalendarEvent[]>([])

const byDay = computed(() => {
  const map = new Map<string, CalendarEvent[]>()
  for (const e of events.value) map.set(e.date, [...(map.get(e.date) ?? []), e])
  return map
})

// The grid shows spill-over days from the adjacent months: fetch a padded range.
async function load() {
  const { year, month } = panel.value
  const start = new Date(year, month - 1, 1 - 7)
  const end = new Date(year, month, 14)
  events.value = await api.events(isoDate(start), isoDate(end))
}

watch([panel, () => store.version], () => load().catch(() => {}), { immediate: true })

const key = (y: number, m: number, d: number) => isoDate(new Date(y, m - 1, d))

// "+N" opens the whole day in a popover; only one day is open at a time.
const open = ref<string | null>(null)
const dayTitle = (y: number, m: number, d: number) =>
  new Date(y, m - 1, d).toLocaleDateString('es', { weekday: 'long', day: 'numeric', month: 'long' })

function pick(id: number) {
  open.value = null
  openEditor(id)
}
</script>

<template>
  <n-card class="glass" :bordered="false">
    <n-calendar
      class="calendar"
      @update:value="(_: number, d: { year: number; month: number; date: number }) => openEditor(null, key(d.year, d.month, d.date))"
      @panel-change="(p: { year: number; month: number }) => (panel = p)"
    >
      <template #default="{ year, month, date }">
        <div class="chips">
          <button
            v-for="e in (byDay.get(key(year, month, date)) ?? []).slice(0, MAX_CHIPS)"
            :key="e.id"
            type="button"
            class="chip pop"
            :class="{ paused: !e.active }"
            :style="{ '--c': e.color }"
            :title="`${e.title} · ${e.times.join(', ')}`"
            @click.stop="openEditor(e.id)"
          >
            <component :is="KIND_ICON[e.kind] ?? KIND_ICON.otro" class="icon" weight="duotone" :size="14" /><span class="label">{{ e.title }}</span>
          </button>
          <n-popover
            v-if="(byDay.get(key(year, month, date))?.length ?? 0) > MAX_CHIPS"
            trigger="click"
            placement="bottom"
            :show="open === key(year, month, date)"
            @update:show="(v: boolean) => (open = v ? key(year, month, date) : null)"
          >
            <template #trigger>
              <button type="button" class="more" @click.stop>
                +{{ (byDay.get(key(year, month, date))?.length ?? 0) - MAX_CHIPS }}
              </button>
            </template>
            <div class="day-list">
              <p class="day-title">{{ dayTitle(year, month, date) }}</p>
              <ul>
                <li v-for="(e, i) in byDay.get(key(year, month, date))" :key="e.id" class="rise" :style="{ '--i': Math.min(i, 8) }">
                  <button type="button" class="day-item" :class="{ paused: !e.active }" @click="pick(e.id)">
                    <KindIcon :kind="e.kind" :size="28" />
                    <span class="name">{{ e.title }}</span>
                    <span class="muted times">{{ e.times.join(' · ') }}</span>
                  </button>
                </li>
              </ul>
            </div>
          </n-popover>
        </div>
      </template>
    </n-calendar>
  </n-card>
</template>

<style scoped>
/* Naive fixes the calendar at 720px; let the cells set its height. */
.calendar {
  height: auto;
}
/* Same title size, height and gap below as the other cards (.card-title). */
.calendar :deep(.n-calendar-header) {
  min-height: 34px;
  padding: 0;
  margin-bottom: 16px;
}
.calendar :deep(.n-calendar-header__title) {
  font-size: 22px;
  font-weight: 800;
  line-height: 34px;
  text-transform: capitalize;
}
.calendar :deep(.n-calendar-dates) {
  border-radius: 16px;
  overflow: hidden;
}
.calendar :deep(.n-calendar-cell) {
  position: relative;
  isolation: isolate; /* keeps the today tint (z-index -1) inside the cell */
  min-height: 108px;
  height: auto;
  background: transparent;
}
/* Naive marks the selected day with a bottom bar and today with a filled
   circle: two languages. Keep the circle, tint today's cell, and show the
   selection as a rounded ring like the rest of the UI. */
.calendar :deep(.n-calendar-cell__bar) {
  display: none;
}
.calendar :deep(.n-calendar-cell--current)::before,
.calendar :deep(.n-calendar-cell--selected)::after {
  position: absolute;
  inset: 2px;
  border-radius: 14px;
  content: '';
  pointer-events: none;
}
.calendar :deep(.n-calendar-cell--current)::before {
  z-index: -1;
  background: color-mix(in srgb, var(--purple) 10%, transparent);
}
.calendar :deep(.n-calendar-cell--selected)::after {
  border: 2px solid var(--purple-soft);
}
.chips {
  display: grid;
  gap: 3px;
  margin-top: 4px;
}
.chip {
  display: flex;
  gap: 4px;
  align-items: center;
  width: 100%;
  min-width: 0;
  padding: 2px 8px;
  border: 1px solid var(--c);
  border-radius: 999px;
  background: color-mix(in srgb, var(--c) 22%, transparent);
  color: var(--text);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
  transition: transform 150ms ease;
}
.chip:hover {
  transform: scale(1.03);
}
.icon {
  flex: none;
  color: color-mix(in srgb, var(--c) 60%, var(--text));
}
.chip.paused {
  opacity: 0.45;
}
.label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.more {
  justify-self: start;
  padding: 1px 8px;
  border: 0;
  border-radius: 999px;
  background: none;
  color: var(--text-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.more:hover {
  background: var(--hover);
  color: var(--text);
}
/* The popover lists every reminder of the day; a long day scrolls. */
.day-list {
  width: min(300px, calc(100vw - 2 * var(--space)));
}
.day-title {
  margin: 0 0 8px;
  font-weight: 800;
}
.day-title::first-letter {
  text-transform: uppercase;
}
.day-list ul {
  display: grid;
  gap: 2px;
  max-height: 320px;
  margin: 0 -8px;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}
.day-item {
  display: flex;
  gap: 8px;
  align-items: center;
  width: 100%;
  padding: 6px 8px;
  border: 0;
  border-radius: 12px;
  background: none;
  color: var(--text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.day-item:hover {
  background: var(--hover);
}
.day-item.paused {
  opacity: 0.45;
}
.name {
  flex: 1;
  min-width: 0;
}
.times {
  flex: none;
  font-size: 12px;
}
@media (max-width: 640px) {
  .calendar :deep(.n-calendar-cell) {
    min-height: 64px;
    padding: 6px 4px;
  }
  /* Weekday names don't fit in a phone-width cell: keep just the initial. */
  .calendar :deep(.n-calendar-date__day) {
    display: inline-block;
    font-size: 0;
  }
  .calendar :deep(.n-calendar-date__day)::first-letter {
    font-size: 12px;
    text-transform: uppercase;
  }
  /* Phones: keep only the icon so the grid stays readable. */
  .label {
    display: none;
  }
  .chip {
    justify-content: center;
    padding: 1px;
  }
}
</style>
