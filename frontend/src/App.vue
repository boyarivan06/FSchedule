<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage, getToken, setAuthToken } from './api'
import {
  addDays,
  defaultEventTimes,
  eventOccurrences,
  formatDay,
  formatRangeLabel,
  formatTime,
  getRange,
  parseDateInput,
  repeatLabel,
  toDateInput,
  toLocalInput,
} from './schedule'

const authed = ref(Boolean(getToken()))
const user = ref(JSON.parse(localStorage.getItem('fs_user') || 'null'))
const authMode = ref('login')
const creds = reactive({ username: '', password: '' })
const authError = ref('')
const busy = ref(false)

const loading = ref(false)
const pageError = ref('')
const formError = ref('')
const notice = ref('')

const family = ref(null)
const children = ref([])
const events = ref([])
const newFamilyName = ref('')
const newChildName = ref('')

const viewMode = ref('month')
const modes = [
  { id: 'month', label: 'Месяц' },
  { id: 'week', label: 'Неделя' },
  { id: 'day', label: 'День' },
]
const anchor = ref(toDateInput(new Date()))

const eventForm = reactive({
  id: null,
  name: '',
  child_id: '',
  start_at: '',
  end_at: '',
  repeat: 0,
})

const anchorDate = computed(() => parseDateInput(anchor.value))
const range = computed(() => getRange(viewMode.value, anchorDate.value))
const periodLabel = computed(() => formatRangeLabel(viewMode.value, range.value))

const scheduleRows = computed(() => {
  const rows = []
  for (const event of events.value) {
    for (const occurrence of eventOccurrences(event, range.value.from, range.value.to)) {
      rows.push({ event, start: occurrence.start, end: occurrence.end })
    }
  }
  rows.sort((a, b) => a.start - b.start)
  return rows
})

function clearMessages() {
  pageError.value = ''
  formError.value = ''
  notice.value = ''
}

function logout() {
  setAuthToken('')
  authed.value = false
  user.value = null
  localStorage.removeItem('fs_user')
  family.value = null
  children.value = []
  events.value = []
  creds.password = ''
  pageError.value = ''
  formError.value = ''
  notice.value = ''
}

function signOut() {
  authError.value = ''
  logout()
}

async function call(method, path, body) {
  const result = await apiRequest(method, path, body)
  if (result.status === 401) {
    authError.value = 'Сессия истекла. Войдите снова.'
    logout()
  }
  return result
}

async function submitAuth() {
  authError.value = ''
  if (!creds.username.trim() || !creds.password) {
    authError.value = 'Введите имя пользователя и пароль'
    return
  }
  busy.value = true
  const endpoint = authMode.value === 'login' ? '/auth/login' : '/auth/register'
  const result = await apiRequest('POST', endpoint, {
    username: creds.username.trim(),
    password: creds.password,
  })
  busy.value = false
  if (!result.ok) {
    authError.value = errorMessage(result)
    return
  }
  setAuthToken(result.data.token)
  user.value = result.data.user
  localStorage.setItem('fs_user', JSON.stringify(result.data.user))
  authed.value = true
  creds.password = ''
  await loadAll()
}

function switchAuthMode(mode) {
  authMode.value = mode
  authError.value = ''
}

async function loadAll() {
  clearMessages()
  loading.value = true
  const result = await call('GET', '/families')
  loading.value = false
  if (result.status === 401) return
  if (!result.ok) {
    pageError.value = errorMessage(result)
    return
  }
  family.value = Array.isArray(result.data) && result.data.length ? result.data[0] : null
  children.value = []
  events.value = []
  if (family.value) {
    await Promise.all([loadChildren(), loadEvents()])
    resetEventForm()
  }
}

async function loadChildren() {
  const result = await call('GET', '/children')
  if (!result.ok) {
    if (result.status !== 401) formError.value = errorMessage(result)
    return
  }
  children.value = Array.isArray(result.data) ? result.data : []
}

async function loadEvents() {
  const result = await call('GET', '/events')
  if (!result.ok) {
    if (result.status !== 401) formError.value = errorMessage(result)
    return
  }
  events.value = Array.isArray(result.data) ? result.data : []
}

async function createFamily() {
  clearMessages()
  const name = newFamilyName.value.trim()
  if (!name) {
    formError.value = 'Укажите название семьи'
    return
  }
  const result = await call('POST', '/families', { name })
  if (!result.ok) {
    formError.value = errorMessage(result)
    return
  }
  family.value = result.data
  newFamilyName.value = ''
  await Promise.all([loadChildren(), loadEvents()])
  resetEventForm()
  notice.value = 'Семья создана'
}

function childName(id) {
  return children.value.find((child) => child.id === id)?.name || `#${id}`
}

async function addChild() {
  clearMessages()
  const name = newChildName.value.trim()
  if (!name) return
  const result = await call('POST', '/children', { name })
  if (!result.ok) {
    formError.value = errorMessage(result)
    return
  }
  newChildName.value = ''
  await loadChildren()
  if (!eventForm.child_id && children.value.length) eventForm.child_id = children.value[0].id
  notice.value = 'Ребёнок добавлен'
}

async function renameChild(child) {
  clearMessages()
  const value = window.prompt('Новое имя ребёнка', child.name)
  if (value === null) return
  const name = value.trim()
  if (!name || name === child.name) return
  const result = await call('PATCH', `/children/${child.id}`, { name })
  if (!result.ok) {
    formError.value = errorMessage(result)
    return
  }
  await loadChildren()
  notice.value = 'Имя ребёнка изменено'
}

async function deleteChild(child) {
  clearMessages()
  if (!window.confirm(`Удалить ребёнка «${child.name}»? Его события тоже удалятся.`)) return
  const result = await call('DELETE', `/children/${child.id}`)
  if (!result.ok) {
    formError.value = errorMessage(result)
    return
  }
  if (eventForm.child_id === child.id) resetEventForm()
  await Promise.all([loadChildren(), loadEvents()])
  notice.value = 'Ребёнок удалён'
}

function resetEventForm() {
  const times = defaultEventTimes(anchorDate.value)
  Object.assign(eventForm, {
    id: null,
    name: '',
    child_id: children.value[0]?.id ?? '',
    start_at: times.start_at,
    end_at: times.end_at,
    repeat: 0,
  })
}

function startEdit(event) {
  Object.assign(eventForm, {
    id: event.id,
    name: event.name,
    child_id: event.child_id,
    start_at: toLocalInput(new Date(event.start_at)),
    end_at: toLocalInput(new Date(event.end_at)),
    repeat: event.repeat,
  })
  document.getElementById('event-form')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

async function saveEvent() {
  clearMessages()
  if (!eventForm.name.trim() || !eventForm.child_id || !eventForm.start_at || !eventForm.end_at) {
    formError.value = 'Заполните все поля события'
    return
  }
  const start = new Date(eventForm.start_at)
  const end = new Date(eventForm.end_at)
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()) || end <= start) {
    formError.value = 'Время окончания должно быть позже начала'
    return
  }
  const payload = {
    name: eventForm.name.trim(),
    child_id: Number(eventForm.child_id),
    start_at: start.toISOString(),
    end_at: end.toISOString(),
    repeat: Number(eventForm.repeat),
  }
  const editing = eventForm.id
  const result = editing
    ? await call('PATCH', `/events/${editing}`, payload)
    : await call('POST', '/events', payload)
  if (!result.ok) {
    formError.value = errorMessage(result)
    return
  }
  await loadEvents()
  resetEventForm()
  notice.value = editing ? 'Событие изменено' : 'Событие добавлено'
}

async function deleteEvent(event) {
  clearMessages()
  if (!window.confirm(`Удалить событие «${event.name}»?`)) return
  const result = await call('DELETE', `/events/${event.id}`)
  if (!result.ok) {
    formError.value = errorMessage(result)
    return
  }
  if (eventForm.id === event.id) resetEventForm()
  await loadEvents()
  notice.value = 'Событие удалено'
}

function shift(direction) {
  const date = anchorDate.value
  if (viewMode.value === 'month') {
    anchor.value = toDateInput(new Date(date.getFullYear(), date.getMonth() + direction, 1))
  } else {
    anchor.value = toDateInput(addDays(date, direction * (viewMode.value === 'week' ? 7 : 1)))
  }
}

function goToday() {
  anchor.value = toDateInput(new Date())
}

onMounted(() => {
  if (authed.value) loadAll()
})
</script>

<template>
  <div class="app">
    <header v-if="authed" class="topbar">
      <div class="topbar-inner">
        <div class="brand">
          <span class="brand-mark">FS</span>
          <h1>FSchedule</h1>
        </div>
        <div class="user-box">
          <span>{{ user?.username || 'пользователь' }}</span>
          <button class="link-button" @click="signOut">Выйти</button>
        </div>
      </div>
    </header>

    <main v-if="!authed" class="auth-page">
      <section class="card auth-card">
        <div class="brand auth-brand">
          <span class="brand-mark">FS</span>
          <h1>FSchedule</h1>
        </div>
        <p class="muted">Семейное расписание</p>
        <div class="mode-switch">
          <button :class="{ active: authMode === 'login' }" @click="switchAuthMode('login')">Вход</button>
          <button :class="{ active: authMode === 'register' }" @click="switchAuthMode('register')">Регистрация</button>
        </div>
        <form class="form" @submit.prevent="submitAuth">
          <label>
            Имя пользователя
            <input v-model="creds.username" autocomplete="username" />
          </label>
          <label>
            Пароль
            <input v-model="creds.password" type="password" :autocomplete="authMode === 'login' ? 'current-password' : 'new-password'" />
          </label>
          <p v-if="authError" class="error">{{ authError }}</p>
          <button class="primary" :disabled="busy">
            {{ busy ? '…' : authMode === 'login' ? 'Войти' : 'Зарегистрироваться' }}
          </button>
        </form>
      </section>
    </main>

    <main v-else class="container">
      <p v-if="pageError" class="error">{{ pageError }}</p>

      <p v-if="loading" class="muted">Загрузка…</p>

      <section v-else-if="!family" class="card narrow">
        <h2>Создать семью</h2>
        <p class="muted">У вас ещё нет семьи. Создать можно только одну.</p>
        <form class="inline-form" @submit.prevent="createFamily">
          <input v-model="newFamilyName" placeholder="Название семьи" />
          <button class="primary">Создать</button>
        </form>
        <p v-if="formError" class="error">{{ formError }}</p>
      </section>

      <template v-else>
        <div class="card toolbar">
          <div class="toolbar-title">
            <h2>{{ family.name }}</h2>
            <span class="muted">Расписание детей семьи</span>
          </div>
          <div class="view-switch">
            <button
              v-for="mode in modes"
              :key="mode.id"
              :class="{ active: viewMode === mode.id }"
              @click="viewMode = mode.id"
            >
              {{ mode.label }}
            </button>
          </div>
          <div class="period">
            <button class="small" @click="shift(-1)">‹</button>
            <input v-model="anchor" type="date" />
            <button class="small" @click="shift(1)">›</button>
            <button class="small" @click="goToday">Сегодня</button>
          </div>
        </div>

        <p v-if="formError" class="error">{{ formError }}</p>
        <p v-if="notice" class="notice">{{ notice }}</p>

        <section class="card">
          <h2>Расписание · {{ periodLabel }}</h2>
          <div v-if="scheduleRows.length" class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Дата</th>
                  <th>Время</th>
                  <th>Ребёнок</th>
                  <th>Событие</th>
                  <th>Повтор</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in scheduleRows" :key="row.event.id + '-' + row.start.getTime()">
                  <td>{{ formatDay(row.start) }}</td>
                  <td>{{ formatTime(row.start) }}–{{ formatTime(row.end) }}</td>
                  <td>{{ childName(row.event.child_id) }}</td>
                  <td>{{ row.event.name }}</td>
                  <td>{{ repeatLabel(row.event.repeat) }}</td>
                  <td class="actions">
                    <button class="small" @click="startEdit(row.event)">Изменить</button>
                    <button class="small danger" @click="deleteEvent(row.event)">Удалить</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="muted">Событий за этот период нет.</p>
        </section>

        <div class="grid-2">
          <section class="card">
            <h2>Дети</h2>
            <form class="inline-form" @submit.prevent="addChild">
              <input v-model="newChildName" placeholder="Имя ребёнка" />
              <button class="primary">Добавить</button>
            </form>
            <ul v-if="children.length" class="simple-list">
              <li v-for="child in children" :key="child.id">
                <span>{{ child.name }}</span>
                <span class="actions">
                  <button class="small" @click="renameChild(child)">Изменить</button>
                  <button class="small danger" @click="deleteChild(child)">Удалить</button>
                </span>
              </li>
            </ul>
            <p v-else class="muted">Детей пока нет.</p>
          </section>

          <section id="event-form" class="card">
            <h2>{{ eventForm.id ? 'Изменить событие' : 'Новое событие' }}</h2>
            <form class="form" @submit.prevent="saveEvent">
              <label>
                Название
                <input v-model="eventForm.name" autocomplete="off" />
              </label>
              <label>
                Ребёнок
                <select v-model="eventForm.child_id">
                  <option value="" disabled>Выберите ребёнка</option>
                  <option v-for="child in children" :key="child.id" :value="child.id">{{ child.name }}</option>
                </select>
              </label>
              <div class="row">
                <label>
                  Начало
                  <input v-model="eventForm.start_at" type="datetime-local" />
                </label>
                <label>
                  Конец
                  <input v-model="eventForm.end_at" type="datetime-local" />
                </label>
              </div>
              <label>
                Повтор
                <select v-model.number="eventForm.repeat">
                  <option :value="0">Нет</option>
                  <option :value="1">Каждый год</option>
                  <option :value="2">Каждый месяц</option>
                  <option :value="3">Каждую неделю</option>
                  <option :value="4">Каждый день</option>
                </select>
              </label>
              <div class="actions">
                <button class="primary">{{ eventForm.id ? 'Сохранить' : 'Добавить' }}</button>
                <button v-if="eventForm.id" type="button" @click="resetEventForm">Отмена</button>
              </div>
            </form>
            <p v-if="!children.length" class="muted">Сначала добавьте ребёнка.</p>
          </section>
        </div>
      </template>
    </main>
  </div>
</template>
