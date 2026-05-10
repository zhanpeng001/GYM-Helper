<template>
  <div class="flex flex-col items-center py-3">
    <!-- View toggle -->
    <div class="flex bg-dark-surface rounded-xl p-0.5 mb-4 border border-dark-border">
      <button
        v-for="view in views"
        :key="view.value"
        @click="currentView = view.value"
        class="px-4 py-1.5 rounded-lg text-xs font-medium transition-all duration-200"
        :class="currentView === view.value
          ? 'bg-accent text-white shadow-lg shadow-accent/25'
          : 'text-text-muted hover:text-text-primary'"
      >
        {{ view.label }}
      </button>
    </div>

    <!-- Body map SVG -->
    <div class="relative">
      <svg
        viewBox="0 0 220 440"
        class="w-[200px] h-[400px] sm:w-[220px] sm:h-[440px] drop-shadow-lg"
      >
        <defs>
          <filter id="glow">
            <feGaussianBlur stdDeviation="2" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
          <radialGradient id="zone-glow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stop-color="#a855f7" stop-opacity="0.25" />
            <stop offset="100%" stop-color="#a855f7" stop-opacity="0" />
          </radialGradient>
        </defs>

        <!-- Silhouette outline -->
        <g v-if="currentView === 'front'">
          <!-- Head -->
          <ellipse cx="110" cy="28" rx="22" ry="26"
            class="fill-dark-surface stroke-dark-border"
            stroke-width="1.5" />

          <!-- Neck -->
          <path d="M96 54 L96 64 L124 64 L124 54"
            class="fill-dark-surface stroke-dark-border"
            stroke-width="1.5" />

          <!-- Full body silhouette -->
          <path d="
            M 56 64
            C 46 72, 36 82, 30 94
            C 24 106, 20 120, 20 134
            L 20 160
            C 20 170, 18 175, 24 178
            L 52 192
            C 56 194, 60 196, 60 220
            C 60 240, 56 270, 56 300
            C 56 310, 58 320, 60 334
            C 62 344, 64 350, 68 356
            L 72 362
            M 164 64
            C 174 72, 184 82, 190 94
            C 196 106, 200 120, 200 134
            L 200 160
            C 200 170, 202 175, 196 178
            L 168 192
            C 164 194, 160 196, 160 220
            C 160 240, 164 270, 164 300
            C 164 310, 162 320, 160 334
            C 158 344, 156 350, 152 356
            L 148 362
          "
            class="fill-dark-surface/60 stroke-dark-border"
            stroke-width="1" />

          <!-- Center line hint -->
          <line x1="110" y1="72" x2="110" y2="175"
            class="stroke-dark-border"
            stroke-width="0.5" stroke-dasharray="3,4" opacity="0.3" />

          <!-- ======== Chest ======== -->
          <g
            @click="$emit('select-zone', 'chest')"
            class="cursor-pointer group"
          >
            <path d="
              M 62 72
              C 72 68, 86 70, 96 74
              L 96 106
              C 90 108, 78 110, 62 106
              Z
            "
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="
              M 158 72
              C 148 68, 134 70, 124 74
              L 124 106
              C 130 108, 142 110, 158 106
              Z
            "
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="110" y="94" text-anchor="middle"
              class="fill-accent text-[11px] font-bold tracking-wider pointer-events-none opacity-80 group-hover:opacity-100 transition-opacity">CHEST</text>
          </g>

          <!-- ======== Shoulders ======== -->
          <!-- Left -->
          <g @click="$emit('select-zone', 'shoulders')" class="cursor-pointer group">
            <ellipse cx="34" cy="78" rx="18" ry="15"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="34" y="75" text-anchor="middle" class="fill-accent/60 text-[7px] font-semibold pointer-events-none">L</text>
          </g>
          <!-- Right -->
          <g @click="$emit('select-zone', 'shoulders')" class="cursor-pointer group">
            <ellipse cx="186" cy="78" rx="18" ry="15"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="186" y="75" text-anchor="middle" class="fill-accent/60 text-[7px] font-semibold pointer-events-none">R</text>
          </g>

          <!-- ======== Arms outline ======== -->
          <!-- Left arm -->
          <path d="
            M 22 66 C 18 78, 16 90, 16 110
            C 16 130, 18 150, 20 168
            L 24 176 C 26 178, 28 178, 30 176
            L 34 168
            C 36 150, 38 130, 38 110
            C 38 90, 36 78, 32 66
            Z
          "
            class="fill-dark-surface/80 stroke-dark-border"
            stroke-width="1" />
          <!-- Right arm -->
          <path d="
            M 198 66 C 202 78, 204 90, 204 110
            C 204 130, 202 150, 200 168
            L 196 176 C 194 178, 192 178, 190 176
            L 186 168
            C 184 150, 182 130, 182 110
            C 182 90, 184 78, 188 66
            Z
          "
            class="fill-dark-surface/80 stroke-dark-border"
            stroke-width="1" />

          <!-- Biceps -->
          <g @click="$emit('select-zone', 'biceps')" class="cursor-pointer group">
            <path d="M 18 78 C 17 90, 18 100, 20 110 L 36 110 C 38 100, 39 90, 38 78 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 202 78 C 203 90, 202 100, 200 110 L 184 110 C 182 100, 181 90, 182 78 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
          </g>

          <!-- Triceps -->
          <g @click="$emit('select-zone', 'triceps')" class="cursor-pointer group">
            <path d="M 20 114 C 19 128, 20 142, 22 156 L 36 152 C 38 140, 39 128, 38 116 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 200 114 C 201 128, 200 142, 198 156 L 184 152 C 182 140, 181 128, 182 116 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
          </g>

          <!-- ======== Abs ======== -->
          <g @click="$emit('select-zone', 'abs')" class="cursor-pointer group">
            <path d="
              M 68 114
              C 80 110, 88 112, 96 114
              C 96 130, 94 146, 92 162
              C 90 170, 86 174, 74 174
              C 64 174, 60 168, 60 160
              C 60 144, 62 128, 62 114
              Z
            "
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="
              M 152 114
              C 140 110, 132 112, 124 114
              C 124 130, 126 146, 128 162
              C 130 170, 134 174, 146 174
              C 156 174, 160 168, 160 160
              C 160 144, 158 128, 158 114
              Z
            "
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="110" y="148" text-anchor="middle"
              class="fill-accent text-[10px] font-bold tracking-wider pointer-events-none opacity-80 group-hover:opacity-100 transition-opacity">ABS</text>
          </g>

          <!-- ======== Quads ======== -->
          <g @click="$emit('select-zone', 'quads')" class="cursor-pointer group">
            <path d="M 46 194 C 42 200, 40 210, 40 225 L 40 260 C 40 272, 44 278, 52 278 L 72 278 C 78 278, 82 272, 82 260 L 82 225 C 82 210, 80 200, 76 194 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 174 194 C 178 200, 180 210, 180 225 L 180 260 C 180 272, 176 278, 168 278 L 148 278 C 142 278, 138 272, 138 260 L 138 225 C 138 210, 140 200, 144 194 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="110" y="242" text-anchor="middle"
              class="fill-accent text-[10px] font-bold tracking-wider pointer-events-none opacity-80 group-hover:opacity-100 transition-opacity">QUADS</text>
          </g>

          <!-- ======== Calves ======== -->
          <g @click="$emit('select-zone', 'calves')" class="cursor-pointer group">
            <path d="M 52 282 C 48 290, 48 300, 50 318 C 52 330, 56 336, 60 336 L 70 336 C 74 336, 76 330, 76 318 C 76 300, 74 290, 70 282 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 168 282 C 172 290, 172 300, 170 318 C 168 330, 164 336, 160 336 L 150 336 C 146 336, 144 330, 144 318 C 144 300, 146 290, 150 282 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="110" y="315" text-anchor="middle"
              class="fill-accent text-[9px] font-semibold tracking-wide pointer-events-none opacity-80 group-hover:opacity-100 transition-opacity">CALVES</text>
          </g>

          <!-- Feet -->
          <path d="M 48 338 C 42 340, 28 340, 28 344 C 28 348, 42 348, 50 346 Z"
            class="fill-dark-surface/80 stroke-dark-border" stroke-width="0.8" />
          <path d="M 172 338 C 178 340, 192 340, 192 344 C 192 348, 178 348, 170 346 Z"
            class="fill-dark-surface/80 stroke-dark-border" stroke-width="0.8" />

          <!-- Arm labels -->
          <text x="28" y="98" text-anchor="middle"
            class="fill-accent text-[7px] font-bold tracking-tight pointer-events-none opacity-70">BICEP</text>
          <text x="192" y="98" text-anchor="middle"
            class="fill-accent text-[7px] font-bold tracking-tight pointer-events-none opacity-70">BICEP</text>
          <text x="28" y="140" text-anchor="middle"
            class="fill-accent text-[7px] font-bold tracking-tight pointer-events-none opacity-70">TRICEP</text>
          <text x="192" y="140" text-anchor="middle"
            class="fill-accent text-[7px] font-bold tracking-tight pointer-events-none opacity-70">TRICEP</text>

          <!-- Shoulder labels -->
          <text x="34" y="98" text-anchor="middle"
            class="fill-text-muted text-[7px] font-medium pointer-events-none">DELT</text>
          <text x="186" y="98" text-anchor="middle"
            class="fill-text-muted text-[7px] font-medium pointer-events-none">DELT</text>
        </g>

        <!-- Back view -->
        <g v-if="currentView === 'back'">
          <!-- Head -->
          <ellipse cx="110" cy="28" rx="22" ry="26"
            class="fill-dark-surface stroke-dark-border"
            stroke-width="1.5" />

          <!-- Neck -->
          <path d="M96 54 L96 64 L124 64 L124 54"
            class="fill-dark-surface stroke-dark-border"
            stroke-width="1.5" />

          <!-- Full body silhouette (same as front) -->
          <path d="
            M 56 64
            C 46 72, 36 82, 30 94
            C 24 106, 20 120, 20 134 L 20 160
            C 20 170, 18 175, 24 178
            L 52 192 C 56 194, 60 196, 60 220
            C 60 240, 56 270, 56 300
            C 56 310, 58 320, 60 334
            C 62 344, 64 350, 68 356 L 72 362
            M 164 64
            C 174 72, 184 82, 190 94
            C 196 106, 200 120, 200 134 L 200 160
            C 200 170, 202 175, 196 178
            L 168 192 C 164 194, 160 196, 160 220
            C 160 240, 164 270, 164 300
            C 164 310, 162 320, 160 334
            C 158 344, 156 350, 152 356 L 148 362
          "
            class="fill-dark-surface/60 stroke-dark-border"
            stroke-width="1" />

          <!-- Back (traps + lats) -->
          <g @click="$emit('select-zone', 'back')" class="cursor-pointer group">
            <!-- Upper back -->
            <path d="
              M 62 68 C 78 62, 90 62, 100 66
              L 100 82 C 92 84, 82 84, 70 82 C 62 80, 58 76, 58 72 Z
            "
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="
              M 158 68 C 142 62, 130 62, 120 66
              L 120 82 C 128 84, 138 84, 150 82 C 158 80, 162 76, 162 72 Z
            "
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />

            <!-- Lats -->
            <path d="M 52 78 C 48 92, 46 110, 48 130 L 62 130 C 60 108, 62 92, 66 82 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 168 78 C 172 92, 174 110, 172 130 L 158 130 C 160 108, 158 92, 154 82 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
          </g>

          <!-- Back label -->
          <text x="110" y="98" text-anchor="middle"
            class="fill-accent text-[11px] font-bold tracking-wider pointer-events-none opacity-80">BACK</text>

          <!-- Glutes -->
          <g @click="$emit('select-zone', 'glutes')" class="cursor-pointer group">
            <path d="M 62 176 C 70 172, 78 172, 90 174 C 100 176, 106 180, 106 188 C 106 196, 100 200, 90 200 C 76 200, 64 196, 58 188 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 158 176 C 150 172, 142 172, 130 174 C 120 176, 114 180, 114 188 C 114 196, 120 200, 130 200 C 144 200, 156 196, 162 188 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
          </g>
          <text x="110" y="192" text-anchor="middle"
            class="fill-accent text-[10px] font-bold tracking-wider pointer-events-none opacity-80">GLUTES</text>

          <!-- Hamstrings -->
          <g @click="$emit('select-zone', 'hamstrings')" class="cursor-pointer group">
            <path d="M 46 204 C 42 210, 40 220, 42 240 L 42 265 C 44 272, 48 274, 54 274 L 68 274 C 74 274, 78 272, 78 265 L 78 240 C 78 220, 76 210, 72 204 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 174 204 C 178 210, 180 220, 178 240 L 178 265 C 176 272, 172 274, 166 274 L 152 274 C 146 274, 142 272, 142 265 L 142 240 C 142 220, 144 210, 148 204 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <text x="110" y="244" text-anchor="middle"
              class="fill-accent text-[9px] font-semibold tracking-wide pointer-events-none opacity-80">HAMSTRINGS</text>
          </g>

          <!-- Calves (back view) -->
          <g @click="$emit('select-zone', 'calves')" class="cursor-pointer group">
            <path d="M 52 282 C 48 290, 48 300, 50 318 C 52 330, 56 336, 60 336 L 70 336 C 74 336, 76 330, 76 318 C 76 300, 74 290, 70 282 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
            <path d="M 168 282 C 172 290, 172 300, 170 318 C 168 330, 164 336, 160 336 L 150 336 C 146 336, 144 330, 144 318 C 144 300, 146 290, 150 282 Z"
              class="fill-accent/15 stroke-accent/30 group-hover:fill-accent/30 group-hover:stroke-accent/60 group-active:fill-accent/45 transition-all duration-200"
              stroke-width="1.5" />
          </g>
        </g>
      </svg>
    </div>

    <p class="text-[10px] text-text-muted mt-3 mb-1">Tap a highlighted zone to see exercises</p>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const currentView = ref<'front' | 'back'>('front')
const views = [
  { label: 'Front', value: 'front' as const },
  { label: 'Back', value: 'back' as const },
]

defineEmits<{
  'select-zone': [slug: string]
}>()
</script>
