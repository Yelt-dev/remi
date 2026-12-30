<script setup lang="ts">
import type { Component } from 'vue'
import { NBadge, NTooltip } from 'naive-ui'

// A collapsed side card: a square glass button in the card's corner with a
// count badge. Clicking it expands the card again. The root is a plain div
// (not the tooltip) so the parent's <Transition> can animate it.
defineProps<{ icon: Component; label: string; count: number }>()
defineEmits<{ expand: [] }>()
</script>

<template>
  <div class="panel-button">
    <n-tooltip placement="left">
      <template #trigger>
        <n-badge :value="count" :max="99" color="var(--purple-strong)">
          <button type="button" class="glass square" :aria-label="`Mostrar ${label}`" @click="$emit('expand')">
            <component :is="icon" weight="duotone" :size="26" />
          </button>
        </n-badge>
      </template>
      {{ label }}
    </n-tooltip>
  </div>
</template>

<style scoped>
.panel-button {
  align-self: flex-end;
}
.square {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border: 1px solid var(--glass-border);
  border-radius: 18px;
  background: var(--glass-bg);
  box-shadow: var(--shadow);
  color: var(--purple);
  cursor: pointer;
  transition: transform 150ms ease;
}
.square:hover {
  transform: scale(1.03);
}
.square:active {
  transform: scale(0.97);
}
</style>
