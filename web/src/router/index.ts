import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', name: 'Home', component: () => import('../views/Home.vue') },
  { path: '/awaken', name: 'Awaken', component: () => import('../views/Awaken.vue') },
  { path: '/battle', name: 'Battle', component: () => import('../views/Battle.vue') },
  { path: '/history', name: 'History', component: () => import('../views/History.vue') },
  { path: '/card-detail', name: 'CardDetail', component: () => import('../views/CardDetail.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
