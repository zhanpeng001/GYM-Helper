<template>
  <router-link
    :to="`/exercise/${exercise.slug}`"
    class="flex gap-3 p-3 bg-dark-surface rounded-xl border border-dark-border active:border-accent active:bg-dark-border/30 transition-all duration-150 group"
  >
    <!-- Thumbnail -->
    <div class="w-14 h-14 rounded-lg bg-dark-border flex-shrink-0 overflow-hidden relative">
      <img
        :src="imageFailed ? fallbackImage : exercise.gifUrl"
        :alt="exercise.name"
        class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
        loading="lazy"
        @error="imageFailed = true"
      />
      <div class="absolute inset-0 bg-accent/10 opacity-0 group-hover:opacity-100 transition-opacity" />
    </div>

    <!-- Info -->
    <div class="flex-1 min-w-0 flex flex-col justify-center">
      <div class="text-sm font-semibold text-text-primary truncate group-hover:text-accent transition-colors">
        {{ exercise.name }}
      </div>
      <div class="flex items-center gap-1.5 mt-1">
        <span class="px-1.5 py-0.5 rounded text-[10px] font-medium bg-accent/10 text-accent">
          {{ exercise.muscleGroupName }}
        </span>
        <span class="text-[10px] text-text-muted capitalize">{{ exercise.equipment }}</span>
        <span class="text-text-muted/40">·</span>
        <span class="text-[10px] text-text-muted capitalize">{{ exercise.difficulty }}</span>
      </div>
    </div>

    <!-- Chevron -->
    <div class="flex items-center">
      <svg class="w-4 h-4 text-text-muted group-hover:text-accent transition-colors" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
        <path d="M9 18l6-6-6-6" />
      </svg>
    </div>
  </router-link>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { ExerciseSummary } from '../types/shared'

defineProps<{
  exercise: ExerciseSummary
}>()

const fallbackImage = '/images/exercises/fallback.webp'
const imageFailed = ref(false)
</script>
