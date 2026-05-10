import { ref, onMounted } from 'vue'
import { fetchMuscleGroups } from '../api/exerciseApi'
import type { MuscleGroup } from '../types/shared'

export function useMuscleGroups() {
  const muscleGroups = ref<MuscleGroup[]>([])
  const loading = ref(false)
  const error = ref(false)

  async function load() {
    loading.value = true
    error.value = false
    try {
      muscleGroups.value = await fetchMuscleGroups()
    } catch {
      error.value = true
    } finally {
      loading.value = false
    }
  }

  onMounted(load)

  return { muscleGroups, loading, error, reload: load }
}
