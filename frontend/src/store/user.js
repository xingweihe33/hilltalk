import { defineStore } from 'pinia'
import { fetchMe, login as loginRequest, logout as logoutRequest, updateMe, updatePrivacy as updatePrivacyRequest } from '../api'

const emptyProfile = () => ({ nickname: '', avatar: '山', college: '', major: '', grade: '', bio: '' })
const emptyStats = () => ({ posts: 0, reviews: 0, likes: 0, following: 0 })

export const useUserStore = defineStore('user', {
  state: () => ({
    signedIn: false,
    ready: false,
    profile: emptyProfile(),
    privacy: { college: false, major: false, grade: false },
    stats: emptyStats(),
    notifications: 0,
    role: 'user',
  }),
  getters: {
    authenticated: state => state.signedIn,
  },
  actions: {
    applyMe(me) {
      this.profile = { ...emptyProfile(), ...(me.profile || {}) }
      this.privacy = { college: false, major: false, grade: false, ...(me.privacy || {}) }
      this.stats = { ...emptyStats(), ...(me.stats || {}) }
      this.notifications = me.notifications || 0
      this.role = me.role || 'user'
    },
    clear() {
      this.signedIn = false
      this.profile = emptyProfile()
      this.privacy = { college: false, major: false, grade: false }
      this.stats = emptyStats()
      this.notifications = 0
      this.role = 'user'
    },
    async restore() {
      try {
        this.applyMe(await fetchMe())
        this.signedIn = true
        return true
      } catch {
        this.clear()
        return false
      } finally {
        this.ready = true
      }
    },
    async login(username, password) {
      const session = await loginRequest(username, password)
      this.signedIn = true
      this.applyMe(await fetchMe())
      this.ready = true
    },
    async logout() {
      try { await logoutRequest() } finally { this.clear() }
    },
    async updateProfile(payload) {
      const me = await updateMe(payload)
      this.applyMe(me)
    },
    async updatePrivacy(key, value) {
      const next = { ...this.privacy, [key]: value }
      this.privacy = { ...this.privacy, ...(await updatePrivacyRequest(next)) }
    },
  },
})
