<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import { NButton, NCard, NFormItem, NInput } from 'naive-ui'
import { PhLockSimple, PhSignIn } from '@phosphor-icons/vue'
import { api } from './api'

const emit = defineEmits<{ done: [] }>()
const password = ref('')
const error = ref('')
const loading = ref(false)
const input = ref<InstanceType<typeof NInput> | null>(null)

onMounted(() => nextTick(() => input.value?.focus()))

async function submit() {
  if (!password.value || loading.value) return
  loading.value = true
  error.value = ''
  try {
    await api.login(password.value)
    emit('done')
  } catch (e) {
    error.value = (e as Error).message
    password.value = ''
    input.value?.focus()
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="login">
    <n-card class="glass card rise" :bordered="false">
      <form class="form" @submit.prevent="submit">
        <img src="/logo-192.png" alt="" width="96" height="96" />
        <div class="title">
          <h1>Hola de nuevo</h1>
          <p class="muted">Entra para ver tus recordatorios</p>
        </div>
        <n-form-item
          :show-label="false"
          :validation-status="error ? 'error' : undefined"
          :feedback="error"
          :show-feedback="!!error"
          class="field"
        >
          <n-input
            ref="input"
            v-model:value="password"
            type="password"
            show-password-on="click"
            placeholder="Contraseña"
            size="large"
            round
            :input-props="{ autocomplete: 'current-password', name: 'password' }"
            @update:value="error = ''"
          >
            <template #prefix><PhLockSimple weight="duotone" :size="20" /></template>
          </n-input>
        </n-form-item>
        <n-button type="primary" attr-type="submit" size="large" round strong block :loading="loading" :disabled="!password">
          <template #icon><PhSignIn weight="bold" /></template>
          Entrar
        </n-button>
      </form>
    </n-card>
  </main>
</template>

<style scoped>
.login {
  display: grid;
  place-items: center;
  min-height: 100vh;
  min-height: 100dvh;
  padding: var(--space);
}
.card {
  width: min(380px, 100%);
}
.form {
  display: grid;
  justify-items: center;
  gap: 16px;
}
.title {
  text-align: center;
}
h1 {
  margin: 0;
  font-size: 28px;
  font-weight: 800;
  line-height: 1.1;
}
.title p {
  margin: 4px 0 0;
}
.field {
  width: 100%;
}
</style>
