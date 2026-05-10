import type { MuscleGroup } from '../types/shared'
import { exerciseCatalog } from './exerciseCatalog'

export const mockMuscleGroups: MuscleGroup[] = [
  { id: 1, name: 'Chest', slug: 'chest', bodyMapZone: 'chest' },
  { id: 2, name: 'Back', slug: 'back', bodyMapZone: 'back' },
  { id: 3, name: 'Shoulders', slug: 'shoulders', bodyMapZone: 'shoulders' },
  { id: 4, name: 'Biceps', slug: 'biceps', bodyMapZone: 'biceps' },
  { id: 5, name: 'Triceps', slug: 'triceps', bodyMapZone: 'triceps' },
  { id: 6, name: 'Abs', slug: 'abs', bodyMapZone: 'abs' },
  { id: 7, name: 'Quads', slug: 'quads', bodyMapZone: 'quads' },
  { id: 8, name: 'Hamstrings', slug: 'hamstrings', bodyMapZone: 'hamstrings' },
  { id: 9, name: 'Calves', slug: 'calves', bodyMapZone: 'calves' },
  { id: 10, name: 'Glutes', slug: 'glutes', bodyMapZone: 'glutes' },
]

export const mockExercises = exerciseCatalog
