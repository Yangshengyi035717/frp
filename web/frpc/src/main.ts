import { createApp } from 'vue'
import { createPinia } from 'pinia'
import 'element-plus/theme-chalk/dark/css-vars.css'
import { mountDashboard } from '@shared/mountDashboard'
import App from './App.vue'
import router from './router'

import './assets/css/var.css'
import './assets/css/dark.css'

mountDashboard('Client', () => createApp(App).use(createPinia()).use(router))
