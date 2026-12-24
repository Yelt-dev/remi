<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { NSpin, useMessage } from 'naive-ui'
import AppHeader from './components/AppHeader.vue'
import CalendarCard from './components/CalendarCard.vue'
import ReminderList from './components/ReminderList.vue'
import ReminderModal from './components/ReminderModal.vue'
import SettingsModal from './components/SettingsModal.vue'
import TodayCard from './components/TodayCard.vue'
import { loadConfig, refresh, store } from './store'

const message = useMessage()
let timer: number | undefined

onMounted(async () => {
  try {
    await loadConfig()
    await refresh()
  } catch (e) {
    message.error((e as Error).message)
  }
  // Keep "Hoy" statuses fresh while the tab stays open.
  timer = window.setInterval(() => refresh().catch(() => {}), 60_000)
})
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <template v-if="store.config">
    <AppHeader />
    <main class="page layout">
      <CalendarCard class="calendar" />
      <aside class="side">
        <TodayCard />
        <ReminderList />
      </aside>
    </main>
    <ReminderModal />
    <SettingsModal />
  </template>
  <div v-else class="loading"><n-spin size="large" /></div>
</template>

<style scoped>
.page {
  max-width: var(--page-width);
  margin: 0 auto;
  padding: var(--space);
}
/* Both columns end at the same line: the side stretches to the calendar's
   height and the reminder list scrolls inside its card. */
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 380px;
  gap: var(--space);
  align-items: stretch;
}
.side {
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  gap: var(--space);
  /* The side doesn't size the row: the calendar does, and the side fills it. */
  contain: size;
}
@media (max-width: 980px) {
  .layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .side {
    grid-template-rows: auto auto;
    contain: none;
  }
  /* On phones, today's list matters more than the month grid. */
  .side {
    order: -1;
  }
}
.loading {
  display: grid;
  place-items: center;
  min-height: 100vh;
}
</style>
