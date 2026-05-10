import type { MuscleGroup, ExerciseSummary, Exercise, ExerciseFilters } from '../types/shared'
import { mockMuscleGroups, mockExercises } from '../data/mockData'

const USE_MOCK = true

function delay<T>(data: T): Promise<T> {
  return new Promise((resolve) => setTimeout(() => resolve(data), 200 + Math.random() * 200))
}

export async function fetchMuscleGroups(): Promise<MuscleGroup[]> {
  if (USE_MOCK) return delay(mockMuscleGroups)
  const res = await fetch('/api/muscle-groups')
  return res.json()
}

export async function fetchExercises(filters: ExerciseFilters = {}): Promise<ExerciseSummary[]> {
  if (USE_MOCK) {
    let filtered = [...mockExercises]
    if (filters.muscle) {
      filtered = filtered.filter((e) => e.muscleGroupName.toLowerCase() === filters.muscle)
    }
    if (filters.equipment) {
      filtered = filtered.filter((e) => e.equipment === filters.equipment)
    }
    if (filters.difficulty) {
      filtered = filtered.filter((e) => e.difficulty === filters.difficulty)
    }
    if (filters.search) {
      const q = filters.search.toLowerCase()
      filtered = filtered.filter(
        (e) =>
          e.name.toLowerCase().includes(q) ||
          e.muscleGroupName.toLowerCase().includes(q) ||
          e.equipment.toLowerCase().includes(q),
      )
    }
    return delay(filtered)
  }
  const params = new URLSearchParams()
  if (filters.muscle) params.set('muscle', filters.muscle)
  if (filters.equipment) params.set('equipment', filters.equipment)
  if (filters.search) params.set('search', filters.search)
  if (filters.difficulty) params.set('difficulty', filters.difficulty)
  const res = await fetch(`/api/exercises?${params}`)
  return res.json()
}

export async function fetchExerciseBySlug(slug: string): Promise<Exercise> {
  if (USE_MOCK) {
    const ex = mockExercises.find((e) => e.slug === slug)
    if (!ex) throw new Error('Exercise not found')
    return delay(ex)
  }
  const res = await fetch(`/api/exercises/${slug}`)
  if (!res.ok) throw new Error('Exercise not found')
  return res.json()
}
