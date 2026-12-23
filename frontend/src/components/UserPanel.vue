<script setup>
import { onMounted, ref } from 'vue'
import { apiRequest, errorMessage } from '../api'
import JsonBlock from './JsonBlock.vue'

const users = ref([])
const filterUsername = ref('')
const loading = ref(false)
const error = ref('')
const notice = ref('')

const newUsername = ref('')
const lookupId = ref('')
const lookupResult = ref(null)
const editId = ref('')
const editUsername = ref('')

function clearMessages() {
  error.value = ''
  notice.value = ''
}

async function load() {
  clearMessages()
  loading.value = true
  const res = await apiRequest('GET', '/users', {
    query: { username: filterUsername.value.trim() },
  })
  loading.value = false
  if (!res.ok) {
    error.value = errorMessage(res)
    users.value = []
    return
  }
  users.value = Array.isArray(res.data) ? res.data : []
  notice.value = `Пользователей: ${users.value.length}`
}

async function createUser() {
  clearMessages()
  const username = newUsername.value.trim()
  if (!username) {
    error.value = 'Укажите username'
    return
  }
  const res = await apiRequest('POST', '/users', { body: { username } })
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  newUsername.value = ''
  await load()
  notice.value = `Создан пользователь #${res.data?.id}: ${res.data?.username}`
}

async function getUser() {
  clearMessages()
  const id = lookupId.value.trim()
  if (!id) {
    error.value = 'Укажите id пользователя'
    return
  }
  const res = await apiRequest('GET', `/users/${encodeURIComponent(id)}`)
  if (!res.ok) {
    lookupResult.value = null
    error.value = errorMessage(res)
    return
  }
  lookupResult.value = res.data
}

async function updateUser() {
  clearMessages()
  const id = editId.value.trim()
  const username = editUsername.value.trim()
  if (!id || !username) {
    error.value = 'Укажите id и новый username'
    return
  }
  const res = await apiRequest('PATCH', `/users/${encodeURIComponent(id)}`, {
    body: { username },
  })
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Пользователь #${id} обновлён`
}

async function deleteUser(user) {
  const ok = window.confirm(
    `Удалить пользователя «${user.username}» (id ${user.id})? Его дети и события также будут удалены (ON DELETE CASCADE).`,
  )
  if (!ok) return
  clearMessages()
  const res = await apiRequest('DELETE', `/users/${user.id}`)
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Пользователь #${user.id} удалён`
}

function startEdit(user) {
  editId.value = String(user.id)
  editUsername.value = user.username
  document.getElementById('user-edit')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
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
          <h2>Пользователи</h2>
          <p class="hint">
            Список: <code>GET /api/v1/users?username=...</code>. Фильтр работает по точному
            совпадению, без фильтра возвращаются все пользователи.
          </p>
        </div>
        <button type="button" class="btn ghost" :disabled="loading" @click="load">
          {{ loading ? 'Загружаю…' : 'Обновить' }}
        </button>
      </div>

      <form class="inline-form" @submit.prevent="load">
        <label class="field">
          <span>Фильтр по username</span>
          <input v-model="filterUsername" type="text" placeholder="пусто — все пользователи" />
        </label>
        <button class="btn primary" type="submit">Показать</button>
      </form>

      <div v-if="users.length" class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>username</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="user in users" :key="user.id">
              <td><code>{{ user.id }}</code></td>
              <td>{{ user.username }}</td>
              <td class="actions">
                <button type="button" class="btn small ghost" @click="startEdit(user)">Изменить</button>
                <button type="button" class="btn small danger" @click="deleteUser(user)">Удалить</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="empty">Пользователей нет. Создайте первого в форме ниже.</div>
    </section>

    <div class="grid-2">
      <section class="card">
        <h2>Создать пользователя</h2>
        <p class="hint">
          <code>POST /api/v1/users</code> · тело <code>{"username": "..."}</code>
        </p>
        <form class="form" @submit.prevent="createUser">
          <label class="field">
            <span>username</span>
            <input v-model="newUsername" type="text" placeholder="Например, alice" autocomplete="off" />
          </label>
          <div>
            <button class="btn primary" type="submit">Создать</button>
          </div>
        </form>
      </section>

      <section class="card">
        <h2>Пользователь по ID</h2>
        <p class="hint"><code>GET /api/v1/users/{id}</code></p>
        <form class="inline-form" @submit.prevent="getUser">
          <label class="field">
            <span>id</span>
            <input v-model="lookupId" type="text" inputmode="numeric" placeholder="1" />
          </label>
          <button class="btn primary" type="submit">Найти</button>
        </form>
        <JsonBlock v-if="lookupResult" :value="lookupResult" />
      </section>
    </div>

    <section id="user-edit" class="card">
      <h2>Изменить пользователя</h2>
      <p class="hint">
        <code>PATCH /api/v1/users/{id}</code> · тело <code>{"username": "..."}</code>
      </p>
      <form class="inline-form" @submit.prevent="updateUser">
        <label class="field">
          <span>id</span>
          <input v-model="editId" type="text" inputmode="numeric" placeholder="1" />
        </label>
        <label class="field">
          <span>новый username</span>
          <input v-model="editUsername" type="text" placeholder="Например, alice2" autocomplete="off" />
        </label>
        <button class="btn primary" type="submit">Сохранить</button>
      </form>
      <p class="hint">Кнопка «Изменить» в строке таблицы заполнит эту форму.</p>
    </section>
  </div>
</template>
