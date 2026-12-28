import { createApp, type App } from 'vue'
import LoginPage from './components/LoginPage.vue'
import { canSignOut } from './session'

// Installing the router starts navigation (and frpc's Store checks). Wait until
// the server confirms access, leaving the original hash route untouched.
export function mountDashboard(product: 'Client' | 'Server', createDashboard: () => App) {
  const gate = createApp(LoginPage, {
    product,
    onReady(required: boolean) {
      gate.unmount()
      if (required) {
        // Discard in-memory configuration and pending UI when access expires.
        window.addEventListener('frp:unauthorized', () => window.location.reload(), { once: true })
      }
      createDashboard().provide(canSignOut, required).mount('#app')
    },
  })
  gate.mount('#app')
}
