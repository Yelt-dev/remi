<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NSpin, useMessage } from 'naive-ui'
import { PhCalendarCheck, PhListChecks } from '@phosphor-icons/vue'
import AppHeader from './components/AppHeader.vue'
import CalendarCard from './components/CalendarCard.vue'
import PanelButton from './components/PanelButton.vue'
import ReminderList from './components/ReminderList.vue'
import ReminderModal from './components/ReminderModal.vue'
import SettingsModal from './components/SettingsModal.vue'
import TodayCard from './components/TodayCard.vue'
import { loadConfig, refresh, store, todayTitle } from './store'

const message = useMessage()
let timer: number | undefined

// The side column narrows only once the last card has folded away, so the
// card never reflows into 56px mid-animation; it widens right away on expand.
const bothCollapsed = computed(() => store.collapsed.today && store.collapsed.list)
const narrow = ref(bothCollapsed.value)
watch(bothCollapsed, (v) => {
  if (!v) narrow.value = false
})
const settle = () => (narrow.value = bothCollapsed.value)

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
    <main class="page layout" :class="{ narrow }">
      <CalendarCard class="calendar rise" />
      <aside class="side rise" style="--i: 1">
        <Transition name="fold" mode="out-in" @after-leave="settle">
          <PanelButton
            v-if="store.collapsed.today"
            :icon="PhCalendarCheck"
            :label="`Hoy · ${todayTitle}`"
            :count="store.today.length"
            @expand="store.collapsed.today = false"
          />
          <TodayCard v-else />
        </Transition>
        <Transition name="fold" mode="out-in" @after-leave="settle">
          <PanelButton
            v-if="store.collapsed.list"
            :icon="PhListChecks"
            label="Recordatorios"
            :count="store.reminders.length"
            @expand="store.collapsed.list = false"
          />
          <ReminderList v-else class="grow" />
        </Transition>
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
  transition: grid-template-columns 200ms ease;
}
/* Both side cards folded into their corner buttons: the calendar takes the width. */
.layout.narrow {
  grid-template-columns: minmax(0, 1fr) 56px;
}
.side {
  display: flex;
  flex-direction: column;
  gap: var(--space);
  /* The side doesn't size the row: the calendar does, and the side fills it. */
  contain: size;
}
/* The reminder list takes what's left and scrolls inside its card. */
.grow {
  flex: 1;
}
/* Fold: a card shrinks into its top-right corner, where its button pops in. */
.fold-enter-active,
.fold-leave-active {
  transform-origin: top right;
}
.fold-leave-active {
  transition: transform 180ms ease-in, opacity 180ms ease-in;
}
.fold-enter-active {
  transition: transform 260ms cubic-bezier(0.34, 1.56, 0.64, 1), opacity 200ms ease-out;
}
.fold-enter-from,
.fold-leave-to {
  opacity: 0;
  transform: scale(0.4);
}
@media (prefers-reduced-motion: reduce) {
  .layout,
  .fold-enter-active,
  .fold-leave-active {
    transition: none;
  }
}
@media (max-width: 980px) {
  .layout,
  .layout.narrow {
    grid-template-columns: minmax(0, 1fr);
  }
  /* Collapsed buttons line up at the right; open cards take the full row. */
  .side {
    flex-flow: row wrap;
    justify-content: flex-end;
    contain: none;
  }
  .side > .n-card {
    flex: 1 1 100%;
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
