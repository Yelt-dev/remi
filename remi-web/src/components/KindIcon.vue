<script setup lang="ts">
import { computed } from 'vue'
import { KIND_ICON } from '../icons'
import { kindOf } from '../store'

// The kind's icon inside a tinted circle of its color.
const props = withDefaults(defineProps<{ kind: string; size?: number }>(), { size: 36 })
const icon = computed(() => KIND_ICON[props.kind] ?? KIND_ICON.otro)
const color = computed(() => kindOf(props.kind)?.color ?? 'var(--purple)')
</script>

<template>
  <span class="kind-icon" :style="{ '--c': color, '--s': `${size}px` }" aria-hidden="true">
    <component :is="icon" weight="duotone" :size="Math.round(size * 0.56)" />
  </span>
</template>

<style scoped>
.kind-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: var(--s);
  height: var(--s);
  border-radius: 50%;
  background: color-mix(in srgb, var(--c) 26%, transparent);
  /* Pastels wash out on light glass: pull the stroke toward the text color. */
  color: color-mix(in srgb, var(--c) 55%, var(--text));
}
:root[data-theme='dark'] .kind-icon {
  color: var(--c);
}
</style>
