<template>
  <div class="flex flex-col">
    <!-- Header -->
    <header class="px-4 pt-5 pb-1">
      <h1 class="text-2xl font-bold text-text-primary tracking-tight">Catalog</h1>
      <p class="text-xs text-text-muted mt-0.5">Browse all exercises</p>
    </header>

    <SearchBar v-model="searchQuery" placeholder="Search exercises..." />

    <!-- Active muscle filter indicator -->
    <div v-if="activeMuscle" class="px-4 pb-2 flex items-center gap-2">
      <span class="text-[11px] text-text-muted">Filtered by:</span>
      <span class="inline-flex items-center gap-1 px-2.5 py-1 bg-accent/15 text-accent rounded-lg text-xs font-medium">
        {{ activeMuscle }}
        <button @click="clearMuscle" class="w-4 h-4 flex items-center justify-center rounded-full hover:bg-accent/20 transition-colors">
          <svg class="w-3 h-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M18 6L6 18 M6 6l12 12" />
          </svg>
        </button>
      </span>
      <span class="text-[10px] text-text-muted ml-auto">{{ exercises.length }} {{ exercises.length === 1 ? 'exercise' : 'exercises' }}</span>
    </div>

    <!-- Equipment filter -->
    <div class="px-4 pb-1.5">
      <p class="text-[11px] text-text-muted mb-1.5 font-medium tracking-wide">EQUIPMENT</p>
      <FilterBar :filters="equipmentFilters" :model-value="selectedEquipment" @select="setEquipment" />
    </div>

    <!-- Difficulty filter -->
    <div class="px-4 pb-3">
      <p class="text-[11px] text-text-muted mb-1.5 font-medium tracking-wide">DIFFICULTY</p>
      <FilterBar :filters="difficultyFilters" :model-value="selectedDifficulty" @select="setDifficulty" />
    </div>

    <!-- Results -->
    <div class="px-4 pb-6">
      <!-- Loading skeleton -->
      <div v-if="loading" class="flex flex-col gap-3">
        <div v-for="i in 5" :key="i" class="flex gap-3 p-3 bg-dark-surface rounded-xl animate-pulse">
          <div class="w-14 h-14 rounded-lg bg-dark-border flex-shrink-0" />
          <div class="flex-1 space-y-2 py-1">
            <div class="h-3.5 w-3/5 bg-dark-border rounded" />
            <div class="h-3 w-2/5 bg-dark-border rounded" />
          </div>
        </div>
      </div>

      <!-- Error state -->
      <div v-else-if="error" class="text-center py-12">
        <div class="w-12 h-12 mx-auto mb-3 rounded-full bg-dark-surface flex items-center justify-center">
          <svg class="w-5 h-5 text-text-muted" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10" />
            <path d="M12 8v4 M12 16h.01" />
          </svg>
        </div>
        <p class="text-text-muted text-sm">Couldn't load exercises</p>
        <button
          @click="loadExercises"
          class="mt-3 px-5 py-2 bg-dark-surface border border-dark-border rounded-lg text-sm text-text-primary active:border-accent hover:text-accent transition-all"
        >
          Try again
        </button>
      </div>

      <!-- Empty state -->
      <div v-else-if="exercises.length === 0" class="text-center py-12">
        <div class="w-12 h-12 mx-auto mb-3 rounded-full bg-dark-surface flex items-center justify-center">
          <svg class="w-5 h-5 text-text-muted" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="8" />
            <path d="M21 21l-4.35-4.35 M8 11h6" />
          </svg>
        </div>
        <p class="text-text-muted text-sm">No exercises found</p>
        <p class="text-text-muted text-xs mt-1">Try adjusting your search or filters</p>
        <button
          @click="resetAll"
          class="mt-3 px-4 py-2 bg-dark-surface border border-dark-border rounded-lg text-xs text-text-secondary active:border-accent hover:text-accent transition-all"
        >
          Clear all filters
        </button>
      </div>

      <!-- Exercise list -->
      <div v-else class="flex flex-col gap-2.5">
        <ExerciseCard v-for="ex in exercises" :key="ex.id" :exercise="ex" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SearchBar from '../components/SearchBar.vue'
import FilterBar from '../components/FilterBar.vue'
import ExerciseCard from '../components/ExerciseCard.vue'
import { fetchExercises } from '../api/exerciseApi'
import type { ExerciseSummary } from '../types/shared'

const route = useRoute()
const router = useRouter()

const searchQuery = ref('')
const selectedEquipment = ref('')
const selectedDifficulty = ref('')
const exercises = ref<ExerciseSummary[]>([])
const loading = ref(true)
const error = ref(false)

const activeMuscle = computed(() => route.query.muscle as string | undefined)

const equipmentFilters = [
  { label: 'All', value: '' },
  { label: 'Barbell', value: 'barbell' },
  { label: 'Dumbbell', value: 'dumbbell' },
  { label: 'Machine', value: 'machine' },
  { label: 'Cable', value: 'cable' },
  { label: 'Bodyweight', value: 'bodyweight' },
]

const difficultyFilters = [
  { label: 'All', value: '' },
  { label: 'Beginner', value: 'beginner' },
  { label: 'Intermediate', value: 'intermediate' },
  { label: 'Advanced', value: 'advanced' },
]

function setEquipment(v: string) {
  selectedEquipment.value = selectedEquipment.value === v ? '' : v
}

function setDifficulty(v: string) {
  selectedDifficulty.value = selectedDifficulty.value === v ? '' : v
}

function clearMuscle() {
  router.replace({ query: {} })
}

function resetAll() {
  searchQuery.value = ''
  selectedEquipment.value = ''
  selectedDifficulty.value = ''
  router.replace({ query: {} })
}

async function loadExercises() {
  loading.value = true
  error.value = false
  try {
    exercises.value = await fetchExercises({
      search: searchQuery.value,
      equipment: selectedEquipment.value,
      difficulty: selectedDifficulty.value,
      muscle: route.query.muscle as string | undefined,
    })
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

let debounceTimer: ReturnType<typeof setTimeout>
watch([searchQuery, selectedEquipment, selectedDifficulty, () => route.query.muscle], () => {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(loadExercises, 200)
})

onMounted(loadExercises)
</script>
