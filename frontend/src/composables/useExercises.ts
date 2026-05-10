import { ref } from 'vue'
import { fetchExercises } from '../api/exerciseApi'
import type { ExerciseSummary, ExerciseFilters } from '../types/shared'

export function useExercises() {
  const exercises = ref<ExerciseSummary[]>([])
  const loading = ref(false)
  const error = ref(false)

  async function load(filters: ExerciseFilters = {}) {
    loading.value = true
    error.value = false
    try {
      exercises.value = await fetchExercises(filters)
    } catch {
      error.value = true
    } finally {
      loading.value = false
    }
  }

  return { exercises, loading, error, load }
}

export function useSearchDebounce(onSearch: (query: string) => void, ms = 250) {
  let timer: ReturnType<typeof setTimeout>
  return {
    watch: (query: string) => {
      clearTimeout(timer)
      timer = setTimeout(() => onSearch(query), ms)
    },
  }
}
