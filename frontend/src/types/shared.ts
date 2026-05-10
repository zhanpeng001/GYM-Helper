export interface MuscleGroup {
  id: number
  name: string
  slug: string
  bodyMapZone: string
}

export interface ExerciseSummary {
  id: number
  name: string
  slug: string
  muscleGroupId: number
  muscleGroupName: string
  equipment: string
  type: 'compound' | 'isolation'
  difficulty: 'beginner' | 'intermediate' | 'advanced'
  gifUrl: string
}

export interface Exercise extends ExerciseSummary {
  instructions: string[]
  tips: string | null
}

export interface ExerciseFilters {
  muscle?: string
  equipment?: string
  search?: string
  difficulty?: string
}
