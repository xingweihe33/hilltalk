import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router, { setAuthenticatedGetter } from './router'
import { useUserStore } from './store/user'
import './assets/styles.css'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)

const user = useUserStore(pinia)
await user.restore()
setAuthenticatedGetter(() => user.authenticated)
app.use(router)
window.addEventListener('hilltalk:unauthorized', () => {
  user.clear()
  if (router.currentRoute.value.name !== 'login') router.replace({ name: 'login', query: { expired: '1' } })
})

await router.isReady()
app.mount('#app')
