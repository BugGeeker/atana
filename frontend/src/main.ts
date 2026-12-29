import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import GeekUI from './components/geek-ui'
import router from './router'
import { useAuthStore } from './stores/auth'
import './styles/site.scss'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)
app.use(GeekUI)
app.use(router)

window.addEventListener('atana:unauthorized', () => {
  const auth = useAuthStore(pinia)
  auth.logout()
  if (router.currentRoute.value.path !== '/login') {
    void router.push({ path: '/login', query: { redirect: router.currentRoute.value.fullPath } })
  }
})

app.mount('#app')
