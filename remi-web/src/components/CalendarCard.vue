<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NCalendar, NCard } from 'naive-ui'
import { api } from '../api'
import { isoDate } from '../format'
import { KIND_ICON } from '../icons'
import { openEditor, store } from '../store'
import type { CalendarEvent } from '../types'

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
            class="chip"
            :class="{ paused: !e.active }"
            :style="{ '--c': e.color }"
            :title="`${e.title} · ${e.times.join(', ')}`"
            @click.stop="openEditor(e.id)"
          >
            <component :is="KIND_ICON[e.kind] ?? KIND_ICON.otro" class="icon" weight="duotone" :size="14" /><span class="label">{{ e.title }}</span>
          </button>
          <span v-if="(byDay.get(key(year, month, date))?.length ?? 0) > MAX_CHIPS" class="more muted">
            +{{ (byDay.get(key(year, month, date))?.length ?? 0) - MAX_CHIPS }}
          </span>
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
  min-height: 108px;
  height: auto;
  background: transparent;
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
  border: 0;
  border-left: 3px solid var(--c);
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
  padding-left: 8px;
  font-size: 12px;
}
@media (max-width: 640px) {
  .calendar :deep(.n-calendar-cell) {
    min-height: 64px;
    padding: 6px 4px;
  }
  /* Weekday names don't fit in a phone-width cell: keep just the initial. */
  .calendar :deep(.n-calendar-date__day) {
    width: 1ch;
    overflow: hidden;
    text-transform: uppercase;
    font-size: 12px;
  }
  /* Phones: keep only the icon so the grid stays readable. */
  .label {
    display: none;
  }
  .chip {
    justify-content: center;
    padding: 1px;
    border-left-width: 0;
  }
}
</style>
