<template>
  <div class="px-4">
    <div class="flex flex-wrap gap-1.5 justify-center">
      <button
        v-for="group in muscleGroups"
        :key="group.slug"
        @click="$emit('select', group.slug)"
        class="px-3 py-1.5 rounded-lg text-[11px] font-medium bg-dark-surface text-text-muted border border-dark-border active:bg-accent active:text-white active:border-accent active:scale-95 hover:text-text-primary transition-all duration-150"
      >
        {{ group.name }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { MuscleGroup } from '../types/shared'

defineProps<{
  muscleGroups: MuscleGroup[]
}>()

defineEmits<{
  select: [slug: string]
}>()
</script>
