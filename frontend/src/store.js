import { reactive } from 'vue'

export const appState = reactive({
  log: [],
  nextRequestId: 1,
  apiOnline: null,
})

export function pushLog(entry) {
  appState.log.unshift({ id: appState.nextRequestId++, ...entry })
  if (appState.log.length > 100) {
    appState.log.splice(100)
  }
}

export function clearLog() {
  appState.log.splice(0)
}
