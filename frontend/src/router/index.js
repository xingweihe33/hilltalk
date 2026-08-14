import { createRouter, createWebHistory } from 'vue-router'
let authenticated = () => false
export const setAuthenticatedGetter = getter => { authenticated = getter }

const routes = [
  { path: '/login', name: 'login', component: () => import('../views/Login.vue'), meta: { public: true } },
  { path: '/', name: 'home', component: () => import('../views/Home.vue') },
  { path: '/forum', name: 'forum', component: () => import('../views/Forum/index.vue') },
  { path: '/review', name: 'review', component: () => import('../views/Review/index.vue') },
  { path: '/news', name: 'news', component: () => import('../views/News/index.vue') },
  { path: '/ranking', name: 'ranking', component: () => import('../views/Ranking/index.vue') },
  { path: '/user', name: 'user', component: () => import('../views/User/index.vue') },
  { path: '/admin', name: 'admin', component: () => import('../views/Admin.vue') },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0, behavior: 'smooth' }),
})

router.beforeEach(to => {
  const signedIn = authenticated()
  if (!to.meta.public && !signedIn) return { name: 'login', query: { redirect: to.fullPath } }
  if (to.name === 'login' && signedIn) return { name: 'home' }
})

export default router
