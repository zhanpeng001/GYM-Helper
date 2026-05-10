<template>
  <div class="flex flex-wrap gap-1.5">
    <span
      v-for="tag in tags"
      :key="tag.label"
      class="px-2.5 py-1 rounded-full text-[11px] font-medium transition-all duration-200 cursor-pointer select-none"
      :class="tag.active
        ? 'bg-accent text-white shadow-sm shadow-accent/20'
        : 'bg-dark-surface text-text-muted border border-dark-border hover:text-text-primary active:scale-95'"
      @click="$emit('toggle', tag)"
    >
      {{ tag.label }}
    </span>
  </div>
</template>

<script setup lang="ts">
export interface Tag {
  label: string
  value: string
  active: boolean
}

defineProps<{
  tags: Tag[]
}>()

defineEmits<{
  toggle: [tag: Tag]
}>()
</script>
