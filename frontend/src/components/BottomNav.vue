<template>
  <nav class="fixed bottom-0 left-0 right-0 bg-dark-surface/95 backdrop-blur-lg border-t border-dark-border z-40 safe-area-pb">
    <div class="max-w-md mx-auto flex px-4">
      <router-link
        v-for="tab in tabs"
        :key="tab.to"
        :to="tab.to"
        class="flex-1 flex flex-col items-center py-2.5 text-xs font-medium transition-colors tap-highlight-none"
        :class="isActive(tab.to) ? 'text-accent' : 'text-text-muted hover:text-text-primary'"
      >
        <!-- Active indicator dot -->
        <div class="relative flex items-center justify-center h-6 w-6 mb-0.5">
          <svg v-html="tab.icon" class="w-5 h-5" :class="{ 'drop-shadow-[0_0_6px_rgba(168,85,247,0.5)]': isActive(tab.to) }" />
        </div>
        <span>{{ tab.label }}</span>

        <!-- Active indicator bar -->
        <div
          class="h-0.5 rounded-full mt-1 transition-all duration-300"
          :class="isActive(tab.to) ? 'w-5 bg-accent' : 'w-0 bg-transparent'"
        />
      </router-link>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()

function isActive(path: string): boolean {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}

const tabs = [
  {
    to: '/',
    label: 'Muscles',
    icon: `<path d="M8 5a4 4 0 0 1 8 0v1a1 1 0 0 1-1 1H9a1 1 0 0 1-1-1V5z M4 8h16a1 1 0 0 1 1 1v3a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1z M12 13v2 M9 13v2 M15 13v2" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>`,
  },
  {
    to: '/catalog',
    label: 'Catalog',
    icon: `<circle cx="11" cy="11" r="7" fill="none" stroke="currentColor" stroke-width="1.8"/>
      <path d="M16.5 16.5L21 21" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
      <line x1="8" y1="11" x2="14" y2="11" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
      <line x1="11" y1="8" x2="11" y2="14" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>`,
  },
]
</script>

<style scoped>
.tap-highlight-none {
  -webkit-tap-highlight-color: transparent;
}
</style>
