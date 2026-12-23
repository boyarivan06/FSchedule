<script setup>
defineProps({
  value: { default: null },
})

function pretty(value) {
  if (value === undefined) return 'undefined'
  try {
    return JSON.stringify(value, null, 2)
  } catch {
    return String(value)
  }
}
</script>

<template>
  <pre class="json-block">{{ pretty(value) }}</pre>
</template>
