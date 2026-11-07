import CronView from '@/views/CronView.vue'
import DockerView from '@/views/DockerView.vue'
import ContainersView from '@/views/docker/ContainersView.vue'
import ContainerDetailsView from '@/views/docker/ContainerDetailsView.vue'
import ImagesView from '@/views/docker/ImagesView.vue'
import ImageDetailsView from '@/views/docker/ImageDetailsView.vue'
import VolumesView from '@/views/docker/VolumesView.vue'
import VolumeDetailsView from '@/views/docker/VolumeDetailsView.vue'
import NetworksView from '@/views/docker/NetworksView.vue'
import NetworkDetailsView from '@/views/docker/NetworkDetailsView.vue'
import FilesView from '@/views/FilesView.vue'
import LoginView from '@/views/LoginView.vue'
import NetworkView from '@/views/NetworkView.vue'
import ProcessesView from '@/views/ProcessesView.vue'
import SensorsView from '@/views/SensorsView.vue'
import SettingsView from '@/views/SettingsView.vue'
import SystemdView from '@/views/SystemdView.vue'
import SystemdServiceView from '@/views/SystemdServiceView.vue'
import { createRouter, createWebHistory } from 'vue-router'

export enum Layout {
  Blank = 'blank',
  Default = 'default',
}

const routes = [
  { path: '/login', meta: { layout: Layout.Blank }, component: LoginView },
  // There is no home page, the processes page includes the system overview
  { path: '/', redirect: '/processes' },
  { path: '/settings', component: SettingsView },
  { path: '/network', component: NetworkView },
  { path: '/sensors', component: SensorsView },
  { path: '/processes', component: ProcessesView },
  { path: '/systemd', component: SystemdView },
  { path: '/systemd/:scope(system|user)/:name', component: SystemdServiceView },
  { path: '/cron', component: CronView },
  { path: '/files', component: FilesView },
  {
    path: '/docker',
    component: DockerView,
    children: [
      { path: '', redirect: '/docker/containers' },
      { path: 'containers', component: ContainersView },
      { path: 'containers/:id', component: ContainerDetailsView },
      { path: 'images', component: ImagesView },
      { path: 'images/:id', component: ImageDetailsView },
      { path: 'volumes', component: VolumesView },
      { path: 'volumes/:name', component: VolumeDetailsView },
      { path: 'networks', component: NetworksView },
      { path: 'networks/:id', component: NetworkDetailsView },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

export default router
