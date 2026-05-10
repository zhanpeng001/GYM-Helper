import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import './style.css'

import MusclesView from './views/MusclesView.vue'
import CatalogView from './views/CatalogView.vue'
import ExerciseDetail from './views/ExerciseDetail.vue'

const routes = [
  { path: '/', name: 'muscles', component: MusclesView },
  { path: '/catalog', name: 'catalog', component: CatalogView },
  { path: '/exercise/:slug', name: 'exercise-detail', component: ExerciseDetail },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

const app = createApp(App)
app.use(router)
app.mount('#app')
