<script setup lang="ts">
import { ref, watch } from 'vue'
import { NButton, NForm, NFormItem, NInput, NModal, NRadioButton, NRadioGroup, NTag, useMessage } from 'naive-ui'
import { api } from '../api'
import { CHANNEL_LABEL, describeResult } from '../format'
import { CHANNEL_ICON } from '../icons'
import { loadConfig, refresh, store } from '../store'
import { useTheme, type ThemeMode } from '../theme'
import { PhCheck, PhDesktop, PhMoon, PhPaperPlaneTilt, PhSun, PhUser } from '@phosphor-icons/vue'

const message = useMessage()
const { mode, setMode } = useTheme()
const name = ref('')
const saving = ref(false)
const testing = ref(false)

watch(
  () => store.settingsOpen,
  (open) => {
    if (open) name.value = store.config?.name ?? ''
  },
)

async function save() {
  saving.value = true
  try {
    await api.saveSettings(name.value)
    await loadConfig()
    await refresh() // today's messages include the name
    message.success('Guardado')
    store.settingsOpen = false
  } catch (e) {
    message.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function test() {
  testing.value = true
  try {
    message.info(describeResult(await api.testChannels()))
  } catch (e) {
    message.error((e as Error).message)
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="store.settingsOpen"
    preset="card"
    title="Ajustes"
    :style="{ width: 'min(480px, calc(100vw - 2 * var(--space)))' }"
    :bordered="false"
  >
    <n-form label-placement="top" :show-feedback="false" class="form">
      <n-form-item label="Tu nombre">
        <n-input v-model:value="name" placeholder="Alex" :maxlength="40">
          <template #prefix><PhUser weight="duotone" :size="18" /></template>
        </n-input>
      </n-form-item>
      <p class="hint muted">Encabeza cada mensaje: “{{ name || 'Alex' }}, ¿ya tomaste tu Ibuprofeno?”</p>

      <n-form-item label="Tema">
        <n-radio-group :value="mode" @update:value="(m: ThemeMode) => setMode(m)">
          <n-radio-button value="auto"><span class="with-icon"><PhDesktop weight="duotone" :size="16" /> Sistema</span></n-radio-button>
          <n-radio-button value="light"><span class="with-icon"><PhSun weight="duotone" :size="16" /> Claro</span></n-radio-button>
          <n-radio-button value="dark"><span class="with-icon"><PhMoon weight="duotone" :size="16" /> Oscuro</span></n-radio-button>
        </n-radio-group>
      </n-form-item>

      <n-form-item label="Canales">
        <div class="channels">
          <n-tag
            v-for="ch in store.config?.channels"
            :key="ch"
            round
            :bordered="false"
            :type="store.config?.configured.includes(ch) ? 'success' : 'default'"
          >
            <template #icon><component :is="CHANNEL_ICON[ch]" weight="duotone" :size="16" /></template>
            {{ CHANNEL_LABEL[ch] }} · {{ store.config?.configured.includes(ch) ? 'listo' : 'sin configurar' }}
          </n-tag>
        </div>
      </n-form-item>
      <p class="hint muted">Los canales se configuran en el archivo <code>.env</code> del servidor.</p>
    </n-form>

    <template #footer>
      <div class="footer">
        <n-button secondary round :loading="testing" @click="test">
          <template #icon><PhPaperPlaneTilt weight="duotone" /></template>
          Probar canales
        </n-button>
        <span class="spacer" />
        <n-button round @click="store.settingsOpen = false">Cancelar</n-button>
        <n-button type="primary" round strong :loading="saving" @click="save">
          <template #icon><PhCheck weight="bold" /></template>
          Guardar
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.form {
  display: grid;
  gap: 16px;
}
.hint {
  margin: -8px 0 0;
  font-size: 13px;
}
.channels {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.footer {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.spacer {
  flex: 1;
}
</style>
