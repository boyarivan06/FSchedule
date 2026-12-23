<script setup>
import { appState, clearLog } from '../store'
import JsonBlock from './JsonBlock.vue'

function statusClass(entry) {
  if (entry.status === 0) return 'offline'
  return entry.ok ? 'ok' : 'err'
}

function timeOf(entry) {
  return new Date(entry.time).toLocaleTimeString('ru-RU')
}
</script>

<template>
  <section class="card">
    <div class="card-head">
      <div>
        <h2>Журнал запросов</h2>
        <p class="hint">Последние 100 запросов к API — метод, путь, статус и тело ответа.</p>
      </div>
      <button type="button" class="btn ghost" :disabled="appState.log.length === 0" @click="clearLog">
        Очистить
      </button>
    </div>

    <div v-if="appState.log.length === 0" class="empty">
      Журнал пуст. Выполните любой запрос на вкладках «Пользователи», «Дети» или «События».
    </div>

    <ul v-else class="log-list">
      <li v-for="entry in appState.log" :key="entry.id" class="log-item">
        <details>
          <summary>
            <span class="method" :class="'method-' + entry.method.toLowerCase()">{{ entry.method }}</span>
            <code class="log-url">{{ entry.path }}</code>
            <span class="status-badge" :class="statusClass(entry)">{{ entry.status || 'ERR' }}</span>
            <span class="muted log-duration">{{ entry.durationMs }} мс</span>
            <span class="muted log-time">{{ timeOf(entry) }}</span>
          </summary>
          <div class="log-detail">
            <div>
              <span class="log-label">Тело запроса</span>
              <JsonBlock :value="entry.requestBody" />
            </div>
            <div>
              <span class="log-label">Ответ</span>
              <JsonBlock :value="entry.data" />
            </div>
            <p v-if="entry.error" class="log-error">{{ entry.error }}</p>
          </div>
        </details>
      </li>
    </ul>
  </section>
</template>
