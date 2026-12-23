<script setup>
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '../api'
import {
  defaultEventTimes,
  formatDateTime,
  fromLocalInput,
  repeatLabel,
  toLocalInput,
} from '../utils'
import JsonBlock from './JsonBlock.vue'

const events = ref([])
const filters = reactive({ name: '', child_id: '', repeat: '' })
const loading = ref(false)
const error = ref('')
const notice = ref('')

const initialTimes = defaultEventTimes()
const createForm = reactive({
  name: '',
  child_id: '',
  start_at: initialTimes.start_at,
  end_at: initialTimes.end_at,
  repeat: 0,
})

const lookupId = ref('')
const lookupResult = ref(null)
const edit = reactive({
  id: '',
  name: '',
  child_id: '',
  start_at: '',
  end_at: '',
  repeat: 0,
})

function clearMessages() {
  error.value = ''
  notice.value = ''
}

function filterQuery() {
  return {
    name: filters.name.trim(),
    child_id: filters.child_id === '' ? undefined : Number(filters.child_id),
    repeat: filters.repeat === '' ? undefined : Number(filters.repeat),
  }
}

async function load() {
  clearMessages()
  loading.value = true
  const res = await apiRequest('GET', '/events', { query: filterQuery() })
  loading.value = false
  if (!res.ok) {
    error.value = errorMessage(res)
    events.value = []
    return
  }
  events.value = Array.isArray(res.data) ? res.data : []
  notice.value = `Событий: ${events.value.length}`
}

function validRange(startValue, endValue) {
  const start = new Date(startValue)
  const end = new Date(endValue)
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime())) {
    return 'Укажите корректные дату и время начала и окончания'
  }
  if (end <= start) return 'end_at должен быть позже start_at'
  return ''
}

async function createEvent() {
  clearMessages()
  if (!createForm.name.trim() || createForm.child_id === '') {
    error.value = 'Укажите название события и child_id'
    return
  }
  const rangeError = validRange(createForm.start_at, createForm.end_at)
  if (rangeError) {
    error.value = rangeError
    return
  }
  const payload = {
    name: createForm.name.trim(),
    child_id: Number(createForm.child_id),
    start_at: fromLocalInput(createForm.start_at),
    end_at: fromLocalInput(createForm.end_at),
    repeat: Number(createForm.repeat),
  }
  const res = await apiRequest('POST', '/events', { body: payload })
  if (!res.ok) {
    error.value = errorMessage(res) + ' — проверьте, что child_id существует'
    return
  }
  createForm.name = ''
  await load()
  notice.value = `Создано событие #${res.data?.id}: ${res.data?.name}`
}

async function getEvent() {
  clearMessages()
  const id = lookupId.value.trim()
  if (!id) {
    error.value = 'Укажите id события'
    return
  }
  const res = await apiRequest('GET', `/events/${encodeURIComponent(id)}`)
  if (!res.ok) {
    lookupResult.value = null
    error.value = errorMessage(res)
    return
  }
  lookupResult.value = res.data
}

async function updateEvent() {
  clearMessages()
  const id = edit.id.trim()
  if (!id || !edit.name.trim() || edit.child_id === '') {
    error.value = 'Укажите id, название и child_id'
    return
  }
  const rangeError = validRange(edit.start_at, edit.end_at)
  if (rangeError) {
    error.value = rangeError
    return
  }
  const payload = {
    name: edit.name.trim(),
    child_id: Number(edit.child_id),
    start_at: fromLocalInput(edit.start_at),
    end_at: fromLocalInput(edit.end_at),
    repeat: Number(edit.repeat),
  }
  const res = await apiRequest('PATCH', `/events/${encodeURIComponent(id)}`, { body: payload })
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Событие #${id} обновлено`
}

async function deleteEvent(event) {
  const ok = window.confirm(`Удалить событие «${event.name}» (id ${event.id})?`)
  if (!ok) return
  clearMessages()
  const res = await apiRequest('DELETE', `/events/${event.id}`)
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Событие #${event.id} удалено`
}

function startEdit(event) {
  edit.id = String(event.id)
  edit.name = event.name
  edit.child_id = String(event.child_id)
  edit.start_at = toLocalInput(event.start_at)
  edit.end_at = toLocalInput(event.end_at)
  edit.repeat = event.repeat
  document.getElementById('event-edit')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

onMounted(load)
</script>

<template>
  <div class="panel-stack">
    <p v-if="error" class="alert alert-error" role="alert">{{ error }}</p>
    <p v-if="notice" class="alert alert-info">{{ notice }}</p>

    <section class="card">
      <div class="card-head">
        <div>
          <h2>События</h2>
          <p class="hint">
            Список: <code>GET /api/v1/events</code> с необязательными точными фильтрами
            <code>name</code>, <code>child_id</code>, <code>repeat</code>. Без фильтров — все события.
          </p>
        </div>
        <button type="button" class="btn ghost" :disabled="loading" @click="load">
          {{ loading ? 'Загружаю…' : 'Обновить' }}
        </button>
      </div>

      <form class="inline-form" @submit.prevent="load">
        <label class="field">
          <span>name</span>
          <input v-model="filters.name" type="text" placeholder="точное совпадение" />
        </label>
        <label class="field field-narrow">
          <span>child_id</span>
          <input v-model.number="filters.child_id" type="number" min="1" placeholder="любой" />
        </label>
        <label class="field field-narrow">
          <span>repeat</span>
          <select v-model.number="filters.repeat">
            <option value="">любой</option>
            <option :value="0">0 — нет</option>
            <option :value="1">1 — год</option>
            <option :value="2">2 — месяц</option>
            <option :value="3">3 — неделя</option>
            <option :value="4">4 — день</option>
          </select>
        </label>
        <button class="btn primary" type="submit">Показать</button>
      </form>

      <div v-if="events.length" class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Название</th>
              <th>child_id</th>
              <th>Начало</th>
              <th>Конец</th>
              <th>repeat</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="event in events" :key="event.id">
              <td><code>{{ event.id }}</code></td>
              <td>{{ event.name }}</td>
              <td><code>{{ event.child_id }}</code></td>
              <td>{{ formatDateTime(event.start_at) }}</td>
              <td>{{ formatDateTime(event.end_at) }}</td>
              <td :title="repeatLabel(event.repeat)"><code>{{ event.repeat }}</code> {{ repeatLabel(event.repeat) }}</td>
              <td class="actions">
                <button type="button" class="btn small ghost" @click="startEdit(event)">Изменить</button>
                <button type="button" class="btn small danger" @click="deleteEvent(event)">Удалить</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="empty">Событий нет. Создайте событие в форме ниже (нужен существующий child_id).</div>
    </section>

    <div class="grid-2">
      <section class="card">
        <h2>Создать событие</h2>
        <p class="hint">
          <code>POST /api/v1/events</code> · время отправляется в ISO 8601 (RFC3339)
        </p>
        <form class="form" @submit.prevent="createEvent">
          <label class="field">
            <span>name</span>
            <input v-model="createForm.name" type="text" placeholder="Например, футбол" autocomplete="off" />
          </label>
          <div class="form-row">
            <label class="field field-narrow">
              <span>child_id</span>
              <input v-model.number="createForm.child_id" type="number" min="1" placeholder="1" />
            </label>
            <label class="field field-narrow">
              <span>repeat</span>
              <select v-model.number="createForm.repeat">
                <option :value="0">0 — без повторения</option>
                <option :value="1">1 — каждый год</option>
                <option :value="2">2 — каждый месяц</option>
                <option :value="3">3 — каждую неделю</option>
                <option :value="4">4 — каждый день</option>
              </select>
            </label>
          </div>
          <div class="form-row">
            <label class="field">
              <span>start_at</span>
              <input v-model="createForm.start_at" type="datetime-local" />
            </label>
            <label class="field">
              <span>end_at</span>
              <input v-model="createForm.end_at" type="datetime-local" />
            </label>
          </div>
          <div>
            <button class="btn primary" type="submit">Создать</button>
          </div>
        </form>
      </section>

      <section class="card">
        <h2>Событие по ID</h2>
        <p class="hint"><code>GET /api/v1/events/{id}</code></p>
        <form class="inline-form" @submit.prevent="getEvent">
          <label class="field">
            <span>id</span>
            <input v-model="lookupId" type="text" inputmode="numeric" placeholder="1" />
          </label>
          <button class="btn primary" type="submit">Найти</button>
        </form>
        <JsonBlock v-if="lookupResult" :value="lookupResult" />
      </section>
    </div>

    <section id="event-edit" class="card">
      <h2>Изменить событие</h2>
      <p class="hint"><code>PATCH /api/v1/events/{id}</code></p>
      <form class="form" @submit.prevent="updateEvent">
        <div class="form-row">
          <label class="field field-narrow">
            <span>id</span>
            <input v-model="edit.id" type="text" inputmode="numeric" placeholder="1" />
          </label>
          <label class="field">
            <span>name</span>
            <input v-model="edit.name" type="text" placeholder="Название" autocomplete="off" />
          </label>
          <label class="field field-narrow">
            <span>child_id</span>
            <input v-model.number="edit.child_id" type="number" min="1" placeholder="1" />
          </label>
          <label class="field field-narrow">
            <span>repeat</span>
            <select v-model.number="edit.repeat">
              <option :value="0">0 — нет</option>
              <option :value="1">1 — год</option>
              <option :value="2">2 — месяц</option>
              <option :value="3">3 — неделя</option>
              <option :value="4">4 — день</option>
            </select>
          </label>
        </div>
        <div class="form-row">
          <label class="field">
            <span>start_at</span>
            <input v-model="edit.start_at" type="datetime-local" />
          </label>
          <label class="field">
            <span>end_at</span>
            <input v-model="edit.end_at" type="datetime-local" />
          </label>
        </div>
        <div>
          <button class="btn primary" type="submit">Сохранить</button>
        </div>
      </form>
      <p class="hint">Кнопка «Изменить» в строке таблицы заполнит эту форму.</p>
    </section>
  </div>
</template>
