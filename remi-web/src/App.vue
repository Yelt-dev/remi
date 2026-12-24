<script setup lang="ts">
import { onMounted } from 'vue'
import { NConfigProvider, NDialogProvider, NMessageProvider, NSpin, esES, dateEsES } from 'naive-ui'
import { api, setUnauthorizedHandler } from './api'
import HomeView from './HomeView.vue'
import LoginView from './LoginView.vue'
import { store } from './store'
import { useTheme } from './theme'

const { theme, overrides } = useTheme()

// Any 401 (e.g. the session expired with the tab open) drops back to the login.
setUnauthorizedHandler(() => (store.session = { required: true, authenticated: false }))

async function loadSession() {
  try {
    store.session = await api.session()
  } catch {
    window.setTimeout(loadSession, 3000) // server restarting: retry
  }
}
onMounted(loadSession)
</script>

<template>
  <n-config-provider :theme="theme" :theme-overrides="overrides" :locale="esES" :date-locale="dateEsES">
    <n-message-provider placement="bottom">
      <n-dialog-provider>
        <HomeView v-if="store.session?.authenticated" />
        <LoginView v-else-if="store.session" @done="store.session = { required: true, authenticated: true }" />
        <div v-else class="loading"><n-spin size="large" /></div>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<style scoped>
.loading {
  display: grid;
  place-items: center;
  min-height: 100vh;
}
</style>
