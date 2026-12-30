<script setup lang="ts">
import { NButton, NTooltip } from 'naive-ui'
import { PhCornersIn } from '@phosphor-icons/vue'

// Sits in a side card's header corner and folds the card into a PanelButton.
defineEmits<{ collapse: [] }>()
</script>

<template>
  <n-tooltip>
    <template #trigger>
      <n-button circle quaternary size="small" aria-label="Contraer" @click="$emit('collapse')">
        <template #icon><PhCornersIn weight="bold" /></template>
      </n-button>
    </template>
    Contraer
  </n-tooltip>
</template>
