<template>
  <div class="px-4 pb-3 overflow-x-auto">
    <div class="flex gap-1.5 min-w-max">
      <button
        v-for="filter in filters"
        :key="filter.value"
        @click="$emit('select', filter.value)"
        class="px-3.5 py-1.5 rounded-lg text-xs font-medium transition-all duration-200 whitespace-nowrap"
        :class="filter.value === modelValue
          ? 'bg-accent text-white shadow-md shadow-accent/20'
          : 'bg-dark-surface text-text-muted border border-dark-border hover:text-text-primary hover:border-text-muted active:scale-95'"
      >
        {{ filter.label }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
export interface Filter {
  label: string
  value: string
}

defineProps<{
  filters: Filter[]
  modelValue: string
}>()

defineEmits<{
  select: [value: string]
}>()
</script>

<style scoped>
div::-webkit-scrollbar {
  display: none;
}
div {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
