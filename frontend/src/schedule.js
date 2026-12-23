export const REPEAT_LABELS = {
  0: 'нет',
  1: 'год',
  2: 'месяц',
  3: 'неделя',
  4: 'день',
}

export function repeatLabel(value) {
  return REPEAT_LABELS[value] ?? String(value)
}

export function toDateInput(date) {
  const d = new Date(date)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function parseDateInput(value) {
  const [year, month, day] = String(value || '').split('-').map(Number)
  if (!year || !month || !day) return new Date()
  return new Date(year, month - 1, day)
}

export function startOfDay(date) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate())
}

export function addDays(date, days) {
  const result = new Date(date)
  result.setDate(result.getDate() + days)
  return result
}

export function startOfWeek(date) {
  const result = startOfDay(date)
  const shift = (result.getDay() + 6) % 7
  return addDays(result, -shift)
}

export function getRange(mode, anchor) {
  const day = startOfDay(anchor)
  if (mode === 'day') return { from: day, to: addDays(day, 1) }
  if (mode === 'week') {
    const from = startOfWeek(day)
    return { from, to: addDays(from, 7) }
  }
  const from = new Date(day.getFullYear(), day.getMonth(), 1)
  return { from, to: new Date(day.getFullYear(), day.getMonth() + 1, 1) }
}

export function formatRangeLabel(mode, range) {
  const fromText = range.from.toLocaleDateString('ru-RU', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
  if (mode !== 'week') return fromText
  const to = new Date(range.to.getTime() - 1)
  return `${range.from.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' })} — ${to.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short', year: 'numeric' })}`
}

export function toLocalInput(value) {
  const d = value instanceof Date ? value : new Date(value)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function defaultEventTimes(anchor) {
  const day = startOfDay(anchor)
  const start = new Date(day.getFullYear(), day.getMonth(), day.getDate(), 10, 0)
  const end = new Date(day.getFullYear(), day.getMonth(), day.getDate(), 11, 0)
  return { start_at: toLocalInput(start), end_at: toLocalInput(end) }
}

export function formatTime(value) {
  return new Date(value).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
}

export function formatDay(value) {
  return new Date(value).toLocaleDateString('ru-RU', {
    weekday: 'short',
    day: '2-digit',
    month: '2-digit',
  })
}

// Разворачивает повторяющееся событие в конкретные вхождения внутри периода.
export function eventOccurrences(event, from, to) {
  const first = new Date(event.start_at)
  const last = new Date(event.end_at)
  if (Number.isNaN(first.getTime()) || Number.isNaN(last.getTime())) return []

  const duration = Math.max(0, last.getTime() - first.getTime())
  const repeat = Number(event.repeat)
  const out = []

  if (!repeat) {
    if (first < to && last > from) out.push({ start: first, end: last })
    return out
  }

  const cursor = new Date(first)
  let guard = 0
  while (cursor < to && guard < 100000) {
    guard++
    const occurrenceEnd = new Date(cursor.getTime() + duration)
    if (occurrenceEnd > from) out.push({ start: new Date(cursor), end: occurrenceEnd })

    if (repeat === 4) cursor.setDate(cursor.getDate() + 1)
    else if (repeat === 3) cursor.setDate(cursor.getDate() + 7)
    else if (repeat === 2) cursor.setMonth(cursor.getMonth() + 1)
    else if (repeat === 1) cursor.setFullYear(cursor.getFullYear() + 1)
    else break
  }
  return out
}
