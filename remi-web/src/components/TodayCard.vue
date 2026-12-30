<script setup lang="ts">
import { NCard, NTag } from 'naive-ui'
import { openEditor, store, todayTitle as title } from '../store'
import CollapseButton from './CollapseButton.vue'
import KindIcon from './KindIcon.vue'
import type { TodayItem } from '../types'

type TagType = 'success' | 'error' | 'default' | 'warning'

// The server decides the status (it owns the grace window); this only labels it.
function status(t: TodayItem): { label: string; type: TagType } {
  switch (t.status) {
    case 'sent':
      return { label: `Enviado ${t.sent?.at ?? ''}`, type: 'success' }
    case 'failed':
      return { label: t.sent?.result ?? 'Falló', type: 'error' }
    case 'missed':
      return { label: 'No se envió', type: 'default' }
    case 'paused':
      return { label: 'Pausado', type: 'default' }
    default:
      return { label: 'Pendiente', type: 'warning' }
  }
}
</script>

<template>
  <n-card class="glass" :bordered="false">
    <template #header>
      <h2 class="card-title">
        Hoy
        <span class="muted date">{{ title }}</span>
      </h2>
    </template>
    <template #header-extra>
      <CollapseButton @collapse="store.collapsed.today = true" />
    </template>
    <ul v-if="store.today.length" class="list">
      <li
        v-for="(t, i) in store.today"
        :key="`${t.id}-${t.time}`"
        class="rise"
        :style="{ '--i': Math.min(i, 8) + 2 }"
        @click="openEditor(t.id)"
      >
        <span class="time tnum">{{ t.time }}</span>
        <KindIcon :kind="t.kind" />
        <span class="msg">{{ t.message.replace(t.emoji, '').trim() }}</span>
        <n-tag class="tag" size="small" round :bordered="false" :type="status(t).type">{{ status(t).label }}</n-tag>
      </li>
    </ul>
    <div v-else class="empty rise" style="--i: 2">
      <img src="/logo-192.png" alt="" width="120" height="120" />
      <p class="muted">Nada para hoy</p>
    </div>
  </n-card>
</template>

<style scoped>
.date {
  font-size: 14px;
  font-weight: 700;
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
  display: grid;
  grid-template-columns: auto auto 1fr auto;
  gap: 12px;
  align-items: center;
  padding: 8px 12px;
  border-radius: 16px;
  cursor: pointer;
}
li:hover {
  background: var(--hover);
}
.time {
  /* Dosis has no tabular figures: a fixed column keeps the icons aligned. */
  width: 3em;
  font-weight: 800;
}
.msg {
  font-size: 15px;
}
.empty {
  display: grid;
  justify-items: center;
  gap: 4px;
  padding: 8px 0;
}
/* Phones: the status tag drops under the message so the text gets the width. */
@media (max-width: 640px) {
  li {
    grid-template-columns: auto auto 1fr;
    row-gap: 4px;
  }
  .tag {
    grid-column: 3;
    justify-self: start;
  }
}
.empty p {
  margin: 0;
}
</style>
