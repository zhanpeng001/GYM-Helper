<template>
  <div class="flex flex-col">
    <!-- Loading -->
    <div v-if="loading" class="p-4 space-y-4">
      <div class="h-8 w-40 bg-dark-surface rounded animate-pulse" />
      <div class="h-56 bg-dark-surface rounded-xl animate-pulse" />
      <div class="flex gap-2">
        <div class="h-6 w-14 bg-dark-surface rounded-full animate-pulse" />
        <div class="h-6 w-16 bg-dark-surface rounded-full animate-pulse" />
        <div class="h-6 w-20 bg-dark-surface rounded-full animate-pulse" />
      </div>
      <div class="space-y-2">
        <div class="h-4 w-3/4 bg-dark-surface rounded animate-pulse" />
        <div class="h-4 w-2/3 bg-dark-surface rounded animate-pulse" />
        <div class="h-4 w-4/5 bg-dark-surface rounded animate-pulse" />
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-20 px-4">
      <div class="w-14 h-14 mx-auto mb-4 rounded-full bg-dark-surface flex items-center justify-center">
        <svg class="w-6 h-6 text-text-muted" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10" />
          <path d="M12 8v4m0 4h.01" />
        </svg>
      </div>
      <p class="text-text-muted text-sm">Couldn't load this exercise</p>
      <div class="mt-4 flex gap-3 justify-center">
        <button
          @click="loadExercise"
          class="px-5 py-2 bg-dark-surface border border-dark-border rounded-lg text-sm text-text-primary active:border-accent hover:text-accent transition-all"
        >
          Retry
        </button>
        <router-link to="/" class="px-5 py-2 bg-dark-surface border border-dark-border rounded-lg text-sm text-text-muted active:text-text-primary transition-all">
          Go home
        </router-link>
      </div>
    </div>

    <!-- Content -->
    <template v-else-if="exercise">
      <!-- Back navigation -->
      <div class="px-3 pt-3 pb-1">
        <button
          @click="goBack"
          class="inline-flex items-center gap-1.5 px-2 py-1.5 -ml-2 rounded-lg text-sm text-text-muted active:text-text-primary active:bg-dark-surface transition-all"
        >
          <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <path d="M15 18l-6-6 6-6" />
          </svg>
          <span>Back</span>
        </button>
      </div>

      <!-- GIF showcase -->
      <div class="px-2 pt-2 pb-3">
        <div class="relative rounded-2xl overflow-hidden bg-dark-surface border border-dark-border shadow-xl shadow-accent/5">
          <img
            :src="heroImage"
            :alt="exercise.name"
            class="w-full h-56 object-cover"
            @error="imageFailed = true"
          />
          <!-- Gradient overlay at bottom -->
          <div class="absolute inset-x-0 bottom-0 h-20 bg-gradient-to-t from-dark-bg/80 to-transparent pointer-events-none" />

          <!-- Exercise name overlay -->
          <div class="absolute bottom-0 inset-x-0 p-4">
            <h1 class="text-lg font-bold text-white drop-shadow-lg">{{ exercise.name }}</h1>
          </div>
        </div>
      </div>

      <!-- Tags -->
      <div class="px-4 pb-4">
        <div class="flex flex-wrap gap-1.5">
          <span class="px-2.5 py-1 rounded-full text-[11px] font-semibold bg-accent/15 text-accent border border-accent/20">
            {{ exercise.muscleGroupName }}
          </span>
          <span class="px-2.5 py-1 rounded-full text-[11px] font-medium bg-dark-surface text-text-muted border border-dark-border capitalize">
            {{ exercise.equipment }}
          </span>
          <span class="px-2.5 py-1 rounded-full text-[11px] font-medium bg-dark-surface text-text-muted border border-dark-border capitalize">
            {{ exercise.type }}
          </span>
          <span class="px-2.5 py-1 rounded-full text-[11px] font-medium capitalize"
            :class="{
              'bg-green-500/10 text-green-400 border border-green-500/20': exercise.difficulty === 'beginner',
              'bg-amber-500/10 text-amber-400 border border-amber-500/20': exercise.difficulty === 'intermediate',
              'bg-red-500/10 text-red-400 border border-red-500/20': exercise.difficulty === 'advanced',
            }"
          >
            {{ exercise.difficulty }}
          </span>
        </div>
      </div>

      <!-- Instructions -->
      <div class="px-4 pb-4">
        <h2 class="text-xs font-bold text-text-primary uppercase tracking-widest mb-3 flex items-center gap-2">
          <span class="w-1 h-4 rounded-full bg-accent inline-block" />
          Instructions
        </h2>
        <ol class="space-y-2.5">
          <li
            v-for="(step, i) in exercise.instructions"
            :key="i"
            class="flex gap-3 text-sm group"
          >
            <span class="flex-shrink-0 w-6 h-6 rounded-full bg-accent/15 text-accent text-xs flex items-center justify-center font-bold mt-px border border-accent/20 group-hover:bg-accent/25 transition-colors">
              {{ i + 1 }}
            </span>
            <span class="text-text-muted leading-relaxed pt-0.5">{{ step }}</span>
          </li>
        </ol>
      </div>

      <!-- Tips -->
      <div v-if="exercise.tips" class="px-4 pb-10">
        <div class="bg-gradient-to-br from-accent/10 to-pink-400/5 border border-accent/20 rounded-xl p-3.5">
          <div class="flex items-start gap-2.5">
            <div class="flex-shrink-0 w-5 h-5 rounded-full bg-accent/20 flex items-center justify-center mt-px">
              <svg class="w-3 h-3 text-accent" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <path d="M13 16h-1v-4h-1m1-4h.01M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20z" />
              </svg>
            </div>
            <div>
              <h3 class="text-[11px] font-bold text-accent uppercase tracking-wide mb-1">Pro Tip</h3>
              <p class="text-xs text-text-muted leading-relaxed">{{ exercise.tips }}</p>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchExerciseBySlug } from '../api/exerciseApi'
import type { Exercise } from '../types/shared'

const route = useRoute()
const router = useRouter()

const exercise = ref<Exercise | null>(null)
const imageFailed = ref(false)
const fallbackImage = '/images/exercises/fallback.webp'
const heroImage = computed(() => {
  if (!exercise.value || imageFailed.value) return fallbackImage
  return exercise.value.gifUrl
})
const loading = ref(true)
const error = ref(false)
let loadRequestId = 0

async function loadExercise() {
  const requestId = ++loadRequestId
  const slug = route.params.slug as string
  const isActiveRequest = () => requestId === loadRequestId && route.params.slug === slug

  imageFailed.value = false
  loading.value = true
  error.value = false
  try {
    const loadedExercise = await fetchExerciseBySlug(slug)
    if (!isActiveRequest()) return
    exercise.value = loadedExercise
  } catch {
    if (!isActiveRequest()) return
    error.value = true
  } finally {
    if (!isActiveRequest()) return
    loading.value = false
  }
}

function goBack() {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/catalog')
  }
}

onMounted(loadExercise)
watch(() => route.params.slug, loadExercise)
</script>
