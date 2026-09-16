import DockerView from '@/views/DockerView.vue'
import HomeView from '@/views/HomeView.vue'
import LoginView from '@/views/LoginView.vue'
import SettingsView from '@/views/SettingsView.vue'
import { createRouter, createWebHistory } from 'vue-router'

export enum Layout {
  Blank = 'blank',
  Default = 'default',
}

const routes = [
  { path: '/login', meta: { layout: Layout.Blank }, component: LoginView },
  { path: '/', component: HomeView },
  { path: '/settings', component: SettingsView },
  { path: '/docker', component: DockerView },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

export default router
