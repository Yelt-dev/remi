<script setup lang="ts">
import { computed } from 'vue'
import { NButton, NTooltip } from 'naive-ui'
import { PhGearSix, PhMoon, PhPlus, PhSignOut, PhSun } from '@phosphor-icons/vue'
import { logout, openEditor, store } from '../store'
import { useTheme } from '../theme'

const { isDark, setMode } = useTheme()
const name = computed(() => store.config?.name)
const pending = computed(() => store.today.some((t) => t.status === 'pending'))
</script>

<template>
  <header class="topbar">
    <div class="header">
    <div class="brand">
      <img src="/logo-192.png" alt="" width="64" height="64" :class="{ ring: pending }" />
      <div>
        <h1>Remi</h1>
        <p class="muted">{{ name ? `Hola, ${name}` : 'Hola' }}</p>
      </div>
    </div>
    <div class="actions">
      <n-tooltip>
        <template #trigger>
          <n-button circle quaternary :aria-label="isDark ? 'Modo claro' : 'Modo oscuro'" @click="setMode(isDark ? 'light' : 'dark')">
            <template #icon><component :is="isDark ? PhSun : PhMoon" weight="duotone" /></template>
          </n-button>
        </template>
        {{ isDark ? 'Modo claro' : 'Modo oscuro' }}
      </n-tooltip>
      <n-tooltip v-if="store.session?.required">
        <template #trigger>
          <n-button circle quaternary aria-label="Salir" @click="logout">
            <template #icon><PhSignOut weight="duotone" /></template>
          </n-button>
        </template>
        Salir
      </n-tooltip>
      <n-button secondary round aria-label="Ajustes" @click="store.settingsOpen = true">
        <template #icon><PhGearSix weight="duotone" /></template>
        <span class="label">Ajustes</span>
      </n-button>
      <n-button type="primary" round strong aria-label="Nuevo" @click="openEditor()">
        <template #icon><PhPlus weight="bold" /></template>
        <span class="label">Nuevo</span>
      </n-button>
    </div>
    </div>
  </header>
</template>

<style scoped>
/* Full-width glass bar that stays on top while the page scrolls. */
.topbar {
  position: sticky;
  top: 0;
  z-index: 10;
  animation: drop 360ms cubic-bezier(0.2, 0.8, 0.2, 1) backwards;
  background: var(--glass-bg);
  border-bottom: 1px solid var(--glass-border);
  box-shadow: var(--shadow);
  -webkit-backdrop-filter: var(--glass-blur);
  backdrop-filter: var(--glass-blur);
}
.header {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  max-width: var(--page-width);
  margin: 0 auto;
  padding: 12px var(--space);
}
.brand {
  display: flex;
  gap: 12px;
  align-items: center;
}
h1 {
  margin: 0;
  font-size: 30px;
  font-weight: 800;
  line-height: 1;
}
p {
  margin: 4px 0 0;
}
.actions {
  display: flex;
  gap: 8px;
  align-items: center;
}
/* The logo wiggles once when something is still due today. */
.ring {
  animation: ring 1.2s ease-in-out 0.4s 1;
  transform-origin: 50% 20%;
}
@keyframes ring {
  0%, 100% { transform: rotate(0); }
  20% { transform: rotate(-10deg); }
  40% { transform: rotate(8deg); }
  60% { transform: rotate(-5deg); }
  80% { transform: rotate(3deg); }
}
/* Phones: one row. Buttons keep only their icon (the aria-label names them). */
@media (max-width: 640px) {
  .label {
    display: none;
  }
  .actions {
    gap: 4px;
  }
  .actions :deep(.n-button) {
    width: 40px;
    padding: 0;
  }
  .actions :deep(.n-button__icon) {
    margin: 0;
  }
  .brand img {
    width: 48px;
    height: 48px;
  }
  h1 {
    font-size: 24px;
  }
}
@media (prefers-reduced-transparency: reduce) {
  .topbar {
    background: var(--glass-solid);
    backdrop-filter: none;
  }
}
</style>
