export const REPEAT_LABELS = {
  0: 'Без повторения',
  1: 'Каждый год',
  2: 'Каждый месяц',
  3: 'Каждую неделю',
  4: 'Каждый день',
}

export function repeatLabel(value) {
  return REPEAT_LABELS[value] ?? `repeat=${value}`
}

export function formatDateTime(value) {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function toLocalInput(value) {
  const date = value ? new Date(value) : new Date()
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function fromLocalInput(value) {
  if (!value) return ''
  return new Date(value).toISOString()
}

export function toNumberOrUndefined(value) {
  if (value === '' || value === null || value === undefined) return undefined
  const number = Number(value)
  return Number.isNaN(number) ? undefined : number
}

export function defaultEventTimes() {
  const start = new Date(Date.now() + 60 * 60 * 1000)
  start.setMinutes(0, 0, 0)
  const end = new Date(start.getTime() + 60 * 60 * 1000)
  return { start_at: toLocalInput(start), end_at: toLocalInput(end) }
}
