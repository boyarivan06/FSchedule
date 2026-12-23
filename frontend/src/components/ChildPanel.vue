<script setup>
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '../api'
import JsonBlock from './JsonBlock.vue'

const children = ref([])
const families = ref([])
const filters = reactive({ name: '', user_id: '', family_id: '' })
const loading = ref(false)
const error = ref('')
const notice = ref('')

const createForm = reactive({ name: '', user_id: '', family_id: '' })
const lookupId = ref('')
const lookupResult = ref(null)
const edit = reactive({ id: '', name: '', user_id: '', family_id: '' })

function clearMessages() {
  error.value = ''
  notice.value = ''
}

function familyName(id) {
  return families.value.find((item) => item.id === id)?.name || ''
}

async function loadFamilies() {
  const res = await apiRequest('GET', '/families')
  if (res.ok) {
    families.value = Array.isArray(res.data) ? res.data : []
  }
}

function filterQuery() {
  return {
    name: filters.name.trim(),
    user_id: filters.user_id === '' ? undefined : Number(filters.user_id),
    family_id: filters.family_id === '' ? undefined : Number(filters.family_id),
  }
}

async function load() {
  clearMessages()
  loading.value = true
  const res = await apiRequest('GET', '/children', { query: filterQuery() })
  loading.value = false
  if (!res.ok) {
    error.value = errorMessage(res)
    children.value = []
    return
  }
  children.value = Array.isArray(res.data) ? res.data : []
  notice.value = `Детей: ${children.value.length}`
}

async function createChild() {
  clearMessages()
  if (!createForm.name.trim() || createForm.user_id === '') {
    error.value = 'Укажите имя ребёнка и user_id'
    return
  }
  const payload = {
    name: createForm.name.trim(),
    user_id: Number(createForm.user_id),
  }
  if (createForm.family_id !== '') payload.family_id = Number(createForm.family_id)

  const res = await apiRequest('POST', '/children', { body: payload })
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  createForm.name = ''
  createForm.family_id = ''
  await load()
  notice.value = `Создан ребёнок #${res.data?.id}: ${res.data?.name}`
}

async function getChild() {
  clearMessages()
  const id = lookupId.value.trim()
  if (!id) {
    error.value = 'Укажите id ребёнка'
    return
  }
  const res = await apiRequest('GET', `/children/${encodeURIComponent(id)}`)
  if (!res.ok) {
    lookupResult.value = null
    error.value = errorMessage(res)
    return
  }
  lookupResult.value = res.data
}

async function updateChild() {
  clearMessages()
  const id = edit.id.trim()
  if (!id || !edit.name.trim() || edit.user_id === '') {
    error.value = 'Укажите id, имя и user_id'
    return
  }
  const payload = { name: edit.name.trim(), user_id: Number(edit.user_id) }
  if (edit.family_id !== '') payload.family_id = Number(edit.family_id)

  const res = await apiRequest('PATCH', `/children/${encodeURIComponent(id)}`, { body: payload })
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Ребёнок #${id} обновлён`
}

async function deleteChild(child) {
  const ok = window.confirm(
    `Удалить ребёнка «${child.name}» (id ${child.id})? Его события также будут удалены (ON DELETE CASCADE).`,
  )
  if (!ok) return
  clearMessages()
  const res = await apiRequest('DELETE', `/children/${child.id}`)
  if (!res.ok) {
    error.value = errorMessage(res)
    return
  }
  await load()
  notice.value = `Ребёнок #${child.id} удалён`
}

function startEdit(child) {
  edit.id = String(child.id)
  edit.name = child.name
  edit.user_id = String(child.user_id)
  edit.family_id = child.family_id ? String(child.family_id) : ''
  document.getElementById('child-edit')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

onMounted(() => {
  load()
  loadFamilies()
})
</script>

<template>
  <div class="panel-stack">
    <p v-if="error" class="alert alert-error" role="alert">{{ error }}</p>
    <p v-if="notice" class="alert alert-info">{{ notice }}</p>

    <section class="card">
      <div class="card-head">
        <div>
          <h2>Дети</h2>
          <p class="hint">
            Список: <code>GET /api/v1/children</code> с необязательными точными фильтрами
            <code>name</code>, <code>user_id</code>, <code>family_id</code>.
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
          <span>user_id</span>
          <input v-model.number="filters.user_id" type="number" min="1" placeholder="любой" />
        </label>
        <label class="field field-narrow">
          <span>family_id</span>
          <select v-model="filters.family_id">
            <option value="">любая</option>
            <option v-for="family in families" :key="family.id" :value="family.id">
              {{ family.name }} (#{{ family.id }})
            </option>
          </select>
        </label>
        <button class="btn primary" type="submit">Показать</button>
      </form>

      <div v-if="children.length" class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Имя</th>
              <th>user_id</th>
              <th>family_id</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="child in children" :key="child.id">
              <td><code>{{ child.id }}</code></td>
              <td>{{ child.name }}</td>
              <td><code>{{ child.user_id }}</code></td>
              <td>
                <template v-if="child.family_id">
                  <code>{{ child.family_id }}</code>
                  <span v-if="familyName(child.family_id)" class="muted">
                    — {{ familyName(child.family_id) }}
                  </span>
                </template>
                <span v-else class="muted">—</span>
              </td>
              <td class="actions">
                <button type="button" class="btn small ghost" @click="startEdit(child)">Изменить</button>
                <button type="button" class="btn small danger" @click="deleteChild(child)">Удалить</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="empty">Детей нет. Создайте ребёнка в форме ниже (нужен существующий user_id).</div>
    </section>

    <div class="grid-2">
      <section class="card">
        <h2>Создать ребёнка</h2>
        <p class="hint">
          <code>POST /api/v1/children</code> · <code>{"name": "...", "user_id": 1}</code>
        </p>
        <form class="form" @submit.prevent="createChild">
          <label class="field">
            <span>name</span>
            <input v-model="createForm.name" type="text" placeholder="Например, Маша" autocomplete="off" />
          </label>
          <div class="form-row">
            <label class="field">
              <span>user_id</span>
              <input v-model.number="createForm.user_id" type="number" min="1" placeholder="ID родителя" />
            </label>
            <label class="field">
              <span>family_id <em class="muted">(необязательно)</em></span>
              <select v-model="createForm.family_id">
                <option value="">— не выбрана —</option>
                <option v-for="family in families" :key="family.id" :value="family.id">
                  {{ family.name }} (#{{ family.id }})
                </option>
              </select>
            </label>
          </div>
          <div>
            <button class="btn primary" type="submit">Создать</button>
          </div>
        </form>
        <p class="hint">
          Семьи создаются на вкладке «Семьи» и сразу появляются в списке выбора family_id.
          Поле необязательно — без него сохранится NULL.
        </p>
      </section>

      <section class="card">
        <h2>Ребёнок по ID</h2>
        <p class="hint"><code>GET /api/v1/children/{id}</code></p>
        <form class="inline-form" @submit.prevent="getChild">
          <label class="field">
            <span>id</span>
            <input v-model="lookupId" type="text" inputmode="numeric" placeholder="1" />
          </label>
          <button class="btn primary" type="submit">Найти</button>
        </form>
        <JsonBlock v-if="lookupResult" :value="lookupResult" />
      </section>
    </div>

    <section id="child-edit" class="card">
      <h2>Изменить ребёнка</h2>
      <p class="hint">
        <code>PATCH /api/v1/children/{id}</code> · незаполненный family_id не отправляется
      </p>
      <form class="form" @submit.prevent="updateChild">
        <div class="form-row">
          <label class="field field-narrow">
            <span>id</span>
            <input v-model="edit.id" type="text" inputmode="numeric" placeholder="1" />
          </label>
          <label class="field">
            <span>name</span>
            <input v-model="edit.name" type="text" placeholder="Имя" autocomplete="off" />
          </label>
          <label class="field field-narrow">
            <span>user_id</span>
            <input v-model.number="edit.user_id" type="number" min="1" placeholder="1" />
          </label>
          <label class="field field-narrow">
            <span>family_id</span>
            <select v-model="edit.family_id">
              <option value="">— не менять —</option>
              <option v-for="family in families" :key="family.id" :value="family.id">
                {{ family.name }} (#{{ family.id }})
              </option>
            </select>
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
