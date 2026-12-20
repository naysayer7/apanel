import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router/index.ts'

import App from './App.vue'

import 'normalize.css/normalize.css'
import './assets/vars.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)

router.isReady().then(() => app.mount('#app'))
