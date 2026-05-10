<template>
  <div class="flex flex-col">
    <!-- Header -->
    <header class="px-4 pt-5 pb-4">
      <h1 class="text-2xl font-bold text-text-primary tracking-tight">GYM Helper</h1>
      <p class="text-xs text-text-muted mt-0.5">Choose a muscle group to find exercises</p>
    </header>

    <!-- Muscle group cards -->
    <div class="px-4 pb-6">
      <div v-if="loading" class="grid grid-cols-2 gap-3">
        <div v-for="i in 8" :key="i" class="bg-dark-surface rounded-2xl overflow-hidden animate-pulse">
          <div class="h-36 bg-dark-border" />
          <div class="p-3.5 space-y-2">
            <div class="h-3.5 w-3/4 bg-dark-border rounded" />
            <div class="h-3 w-1/2 bg-dark-border rounded" />
          </div>
        </div>
      </div>

      <div v-else class="grid grid-cols-2 gap-3">
        <button
          v-for="group in muscleGroups"
          :key="group.slug"
          @click="goToMuscle(group.slug)"
          class="bg-dark-surface border border-dark-border rounded-2xl overflow-hidden text-left active:border-accent transition-all duration-150 group"
        >
          <!-- Muscle image -->
          <div class="relative h-36 bg-dark-border/30 overflow-hidden">
            <img
              :src="`/images/${group.slug}.webp`"
              :alt="`${group.name} muscle group`"
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
              loading="lazy"
            />
            <!-- Gradient overlay -->
            <div class="absolute inset-0 bg-gradient-to-t from-dark-surface/80 via-transparent to-transparent" />
            <!-- Name on image -->
            <h2 class="absolute bottom-2 left-3 text-sm font-bold text-white drop-shadow-lg">
              {{ group.name }}
            </h2>
          </div>

          <!-- Exercise count -->
          <div class="px-3.5 py-2.5 flex items-center justify-between">
            <p class="text-[11px] text-text-muted">
              {{ group.exerciseCount }} {{ group.exerciseCount === 1 ? 'exercise' : 'exercises' }}
            </p>
            <svg class="w-4 h-4 text-text-muted group-hover:text-accent group-hover:translate-x-0.5 transition-all" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
              <path d="M5 12h14 M12 5l7 7-7 7" />
            </svg>
          </div>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { fetchMuscleGroups, fetchExercises } from '../api/exerciseApi'

const router = useRouter()

interface MuscleGroupCard {
  name: string
  slug: string
  exerciseCount: number
}

const muscleGroups = ref<MuscleGroupCard[]>([])
const loading = ref(true)

onMounted(async () => {
  const [groups, exercises] = await Promise.all([
    fetchMuscleGroups(),
    fetchExercises(),
  ])

  const counts: Record<string, number> = {}
  for (const ex of exercises) {
    const slug = groups.find((g) => g.name === ex.muscleGroupName)?.slug
    if (slug) counts[slug] = (counts[slug] || 0) + 1
  }

  muscleGroups.value = groups.map((g) => ({
    name: g.name,
    slug: g.slug,
    exerciseCount: counts[g.slug] || 0,
  }))

  loading.value = false
})

function goToMuscle(slug: string) {
  router.push({ path: '/catalog', query: { muscle: slug } })
}
</script>
