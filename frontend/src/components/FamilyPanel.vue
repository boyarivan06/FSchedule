<script setup>
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '../api'
import JsonBlock from './JsonBlock.vue'

const families = ref([])
const filters = reactive({ name: '', admin_id: '' })
const loading = ref(false)
const error = ref('')
const notice = ref('')

const createForm = reactive({ name: '', admin_id: '' })
const lookupId = ref('')
const lookupResult = ref(null)
const edit = reactive({ id: '', name: '', admin_id: '' })

function clearMessages() {
  error.value = ''
  notice.value = ''
}

function filterQuery() {
  return {
    name: filters.name.trim(),
    admin_id: filters.admin_id === '' ? undefined : Number(filters.admin_id),
  }
}

async function load() {
  clearMessages()
  loading.value = true
  const res = await apiRequest('GET', '/families', { query: filterQuery() })
  loading.value = false
  if (!res.ok) {
    error.value = errorMessage(res)
    families.value = []
    return
  }
  families.value = Array.isArray(res.data) ? res.data : []
  notice.value = `Семей: ${families.value.length}`
}

async function createFamily() {
  clearMessages()
  if (!createForm.name.trim() || createForm.admin_id === '') {
    error.value = 'Укажите название семьи и admin_id'
    return
  }
  const res = await apiRequest('POST', '/families', {
    body: {
      name: createForm.name.trim(),
      admin_id: Number(createForm.admin_id),
    },
  })
  if (!res.ok) {
    error.value = errorMessage(res) + ' — проверьте, что такой admin_id существует'
    return
  }
  createForm.name = ''
  await load()
  notice.value = `Создана семья #${res.data?.id}: ${res.data?.name}`
}

async function getFamily() {
  clearMessages()
  const id = lookupId.value.trim()
  if (!id) {
    error.value = 'Укажите id семьи'
    return
  }
  const res = await apiRequest('GET', `/families/${encodeURIComponent(id)}`)
  if (!res.ok) {
    lookupResult.value = null
    error.value = errorMessage(res)
    return
  }
  lookupResult.value = res.data
}

async function updateFamily() {
  clearMessages()
  const id = edit.id.trim()
  if (!id || !edit.name.trim() || edit.admin_id === '') {
    error.value = 'Укажите id, название и admin_id'
    return
  }
  const res = await apiRequest('PATCH', `/families/${encodeURIComponent(id)}`, {
    body: {
      name: edit.name.trim(),
      admin_id: Number(edit.admin_id),
    },
  })
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Семья #${id} обновлена`
}

async function deleteFamily(family) {
  const ok = window.confirm(
    `Удалить семью «${family.name}» (id ${family.id})? Её дети и их события также будут удалены (ON DELETE CASCADE).`,
  )
  if (!ok) return
  clearMessages()
  const res = await apiRequest('DELETE', `/families/${family.id}`)
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Семья #${family.id} удалена`
}

function startEdit(family) {
  edit.id = String(family.id)
  edit.name = family.name
  edit.admin_id = String(family.admin_id)
  document.getElementById('family-edit')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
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
          <h2>Семьи</h2>
          <p class="hint">
            Список: <code>GET /api/v1/families</code> с необязательными точными фильтрами
            <code>name</code> и <code>admin_id</code>. Без фильтров — все семьи.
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
          <span>admin_id</span>
          <input v-model.number="filters.admin_id" type="number" min="1" placeholder="любой" />
        </label>
        <button class="btn primary" type="submit">Показать</button>
      </form>

      <div v-if="families.length" class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Название</th>
              <th>admin_id</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="family in families" :key="family.id">
              <td><code>{{ family.id }}</code></td>
              <td>{{ family.name }}</td>
              <td><code>{{ family.admin_id }}</code></td>
              <td class="actions">
                <button type="button" class="btn small ghost" @click="startEdit(family)">Изменить</button>
                <button type="button" class="btn small danger" @click="deleteFamily(family)">Удалить</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="empty">Семей нет. Создайте первую в форме ниже (нужен существующий user_id).</div>
    </section>

    <div class="grid-2">
      <section class="card">
        <h2>Создать семью</h2>
        <p class="hint">
          <code>POST /api/v1/families</code> · <code>{"name": "Ивановы", "admin_id": 1}</code>
        </p>
        <form class="form" @submit.prevent="createFamily">
          <label class="field">
            <span>name</span>
            <input v-model="createForm.name" type="text" placeholder="Например, Ивановы" autocomplete="off" />
          </label>
          <label class="field">
            <span>admin_id</span>
            <input v-model.number="createForm.admin_id" type="number" min="1" placeholder="ID пользователя-администратора" />
          </label>
          <div>
            <button class="btn primary" type="submit">Создать</button>
          </div>
        </form>
        <p class="hint">
          admin_id — это ID существующего пользователя. Затем его можно указать как
          family_id у ребёнка на вкладке «Дети».
        </p>
      </section>

      <section class="card">
        <h2>Семья по ID</h2>
        <p class="hint"><code>GET /api/v1/families/{id}</code></p>
        <form class="inline-form" @submit.prevent="getFamily">
          <label class="field">
            <span>id</span>
            <input v-model="lookupId" type="text" inputmode="numeric" placeholder="1" />
          </label>
          <button class="btn primary" type="submit">Найти</button>
        </form>
        <JsonBlock v-if="lookupResult" :value="lookupResult" />
      </section>
    </div>

    <section id="family-edit" class="card">
      <h2>Изменить семью</h2>
      <p class="hint">
        <code>PATCH /api/v1/families/{id}</code> · можно изменить название и/или admin_id
      </p>
      <form class="form" @submit.prevent="updateFamily">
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
            <span>admin_id</span>
            <input v-model.number="edit.admin_id" type="number" min="1" placeholder="1" />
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
