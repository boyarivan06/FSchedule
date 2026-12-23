<script setup>
import { computed, onMounted, ref } from 'vue'
import { API_BASE, apiRequest } from './api'
import { appState } from './store'
import ChildPanel from './components/ChildPanel.vue'
import EventPanel from './components/EventPanel.vue'
import FamilyPanel from './components/FamilyPanel.vue'
import RequestLog from './components/RequestLog.vue'
import UserPanel from './components/UserPanel.vue'

const activeTab = ref('users')

const tabs = computed(() => [
  { id: 'users', label: 'Пользователи' },
  { id: 'children', label: 'Дети' },
  { id: 'families', label: 'Семьи' },
  { id: 'events', label: 'События' },
  { id: 'log', label: appState.log.length ? `Журнал (${appState.log.length})` : 'Журнал' },
])

const statusClass = computed(() => {
  if (appState.apiOnline === null) return 'pending'
  return appState.apiOnline ? 'online' : 'offline'
})

const statusText = computed(() => {
  if (appState.apiOnline === null) return 'Проверяю API…'
  return appState.apiOnline ? 'API доступен' : 'API недоступен'
})

async function checkApi() {
  // Любой HTTP-ответ (даже ошибка) означает, что сервер доступен.
  const result = await apiRequest('GET', '/children')
  appState.apiOnline = result.status !== 0
}

onMounted(checkApi)
</script>

<template>
  <div class="app-shell">
    <header class="topbar">
      <div class="topbar-inner">
        <div class="brand">
          <div class="brand-mark" aria-hidden="true">FS</div>
          <div>
            <h1 class="brand-title">FSchedule</h1>
            <p class="brand-sub">Панель проверки REST API семейного расписания</p>
          </div>
        </div>
        <div class="topbar-meta">
          <span class="status-pill" :class="statusClass">
            <span class="status-dot"></span>
            {{ statusText }}
          </span>
          <code class="api-base">{{ API_BASE }}</code>
        </div>
      </div>
    </header>

    <main class="container">
      <nav class="tabs" role="tablist" aria-label="Разделы API">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          role="tab"
          class="tab"
          :class="{ active: activeTab === tab.id }"
          :aria-selected="activeTab === tab.id"
          @click="activeTab = tab.id"
        >
          {{ tab.label }}
        </button>
      </nav>

      <UserPanel v-if="activeTab === 'users'" />
      <ChildPanel v-else-if="activeTab === 'children'" />
      <FamilyPanel v-else-if="activeTab === 'families'" />
      <EventPanel v-else-if="activeTab === 'events'" />
      <RequestLog v-else />
    </main>

    <footer class="footer">
      <span>FSchedule · Vue 3 + Vite</span>
      <span>Backend: Go · chi · PostgreSQL</span>
    </footer>
  </div>
</template>
