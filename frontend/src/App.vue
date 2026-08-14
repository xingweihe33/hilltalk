<script setup>
import { useRoute } from 'vue-router'
import { Bell, Home, MessageCircleMore, Star, Newspaper, Trophy, UserRound, Plus } from '@lucide/vue'
import { useAppStore } from './store/app'
import { useUserStore } from './store/user'
import PublishModal from './components/common/PublishModal.vue'

const route = useRoute()
const app = useAppStore()
const user = useUserStore()
const nav = [
  { to: '/', label: '首页', icon: Home },
  { to: '/forum', label: '论坛', icon: MessageCircleMore },
  { to: '/review', label: '评价', icon: Star },
  { to: '/news', label: '资讯', icon: Newspaper },
  { to: '/ranking', label: '榜单', icon: Trophy },
]
const active = to => to === '/' ? route.path === '/' : route.path.startsWith(to)
</script>

<template>
  <div class="app-shell" :class="{ 'public-shell': route.meta.public }">
    <header v-if="!route.meta.public" class="topbar">
      <div class="topbar-inner">
        <RouterLink to="/" class="brand" aria-label="小山有话说首页">
          <img class="brand-emblem" src="/sdu-emblem.png" alt="">
          <span><b>小山有话说</b><small>HILL TALK</small></span>
        </RouterLink>
        <nav class="desktop-nav" aria-label="主导航">
          <RouterLink v-for="item in nav" :key="item.to" :to="item.to" :class="{ active: active(item.to) }">
            {{ item.label }}
          </RouterLink>
        </nav>
        <div class="top-actions">
          <button class="icon-button notification" aria-label="通知" @click="app.notify('你有 3 条新消息待查看', 'info')">
            <Bell :size="20"/><i>{{ user.notifications }}</i>
          </button>
          <button class="primary-button compact" @click="app.publishOpen = true"><Plus :size="18"/>发布</button>
          <RouterLink to="/user" class="avatar" aria-label="个人中心">{{ user.profile.avatar }}</RouterLink>
        </div>
      </div>
    </header>

    <main><RouterView /></main>

    <nav v-if="!route.meta.public" class="mobile-nav" aria-label="移动端导航">
      <RouterLink v-for="item in nav" :key="item.to" :to="item.to" :class="{ active: active(item.to) }">
        <component :is="item.icon" :size="21"/><span>{{ item.label }}</span>
      </RouterLink>
      <RouterLink to="/user" :class="{ active: route.path === '/user' }"><UserRound :size="21"/><span>我的</span></RouterLink>
    </nav>

    <Transition name="toast">
      <div v-if="app.toast" class="toast" :class="app.toast.type">{{ app.toast.message }}</div>
    </Transition>
    <PublishModal v-if="!route.meta.public && app.publishOpen" @close="app.publishOpen = false" />
  </div>
</template>
