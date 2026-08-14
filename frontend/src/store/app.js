import { defineStore } from 'pinia'

export const useAppStore = defineStore('app', {
  state: () => ({ toast: null, publishOpen: false, search: '' }),
  actions: {
    notify(message, type = 'success') {
      this.toast = { message, type }
      window.clearTimeout(this._timer)
      this._timer = window.setTimeout(() => { this.toast = null }, 2600)
    },
  },
})
