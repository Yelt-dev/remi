<script setup lang="ts">
import { NButton, NCard, NSwitch, useMessage } from 'naive-ui'
import { PhPlus } from '@phosphor-icons/vue'
import { api } from '../api'
import { summary } from '../format'
import { kindOf, openEditor, refresh, store } from '../store'
import type { Reminder } from '../types'
import CollapseButton from './CollapseButton.vue'
import KindIcon from './KindIcon.vue'

const message = useMessage()

function label(r: Reminder) {
  const k = kindOf(r.kind)
  if (!k || r.kind === 'otro') return r.subject
  return r.subject ? `${k.label} · ${r.subject}` : k.label
}

async function toggle(r: Reminder, active: boolean) {
  try {
    const { id, ...input } = r
    await api.update(id, { ...input, active })
    await refresh()
  } catch (e) {
    message.error((e as Error).message)
  }
}
</script>

<template>
  <n-card class="glass card" :bordered="false">
    <template #header>
      <h2 class="card-title">
        Recordatorios
        <span v-if="store.reminders.length" class="muted count">{{ store.reminders.length }}</span>
      </h2>
    </template>
    <template #header-extra>
      <CollapseButton @collapse="store.collapsed.list = true" />
    </template>
    <ul v-if="store.reminders.length" class="list">
      <li
        v-for="(r, i) in store.reminders"
        :key="r.id"
        class="rise"
        :class="{ paused: !r.active }"
        :style="{ '--i': Math.min(i, 8) + 3 }"
      >
        <button type="button" class="item" @click="openEditor(r.id)">
          <KindIcon :kind="r.kind" />
          <span class="text">
            <span class="title">{{ label(r) }}</span>
            <span class="muted sub">{{ summary(r) }}</span>
          </span>
        </button>
        <n-switch class="switch" :value="r.active" :aria-label="r.active ? 'Pausar' : 'Activar'" @update:value="(v: boolean) => toggle(r, v)" />
      </li>
    </ul>
    <div v-else class="empty rise" style="--i: 2">
      <p class="muted">Aún no tienes recordatorios</p>
      <n-button type="primary" round @click="openEditor()">
        <template #icon><PhPlus weight="bold" /></template>
        Crear el primero
      </n-button>
    </div>
  </n-card>
</template>

<style scoped>
.count {
  font-size: 16px;
}
/* On desktop the card is as tall as the calendar column allows; the list
   scrolls inside it instead of stretching the page. */
.card {
  min-height: 0;
}
.card :deep(.n-card-content) {
  min-height: 0;
  overflow-y: auto;
}
/* Rows bleed 12px into the card padding: their content lines up with the
   title while the hover fill keeps some air around it. */
.list {
  display: grid;
  gap: 4px;
  margin: 0 -12px;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  gap: 12px;
  align-items: center;
}
li.paused .item {
  opacity: 0.5;
}
.item {
  display: flex;
  flex: 1;
  gap: 12px;
  align-items: center;
  min-width: 0;
  padding: 8px 12px;
  border: 0;
  border-radius: 16px;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.item:hover {
  background: var(--hover);
}
.text {
  display: grid;
  min-width: 0;
}
.title,
.sub {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sub {
  font-size: 13px;
}
.switch {
  margin-right: 12px;
}
.empty {
  display: grid;
  justify-items: center;
  gap: 12px;
}
.empty p {
  margin: 0;
}
</style>
