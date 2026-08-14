<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowRight, Eye, EyeOff, LockKeyhole, ShieldCheck, UserRound } from '@lucide/vue'
import { useUserStore } from '../store/user'

const route = useRoute()
const router = useRouter()
const user = useUserStore()
const username = ref('202300450154')
const password = ref('')
const showPassword = ref(false)
const sending = ref(false)
const error = ref(route.query.expired ? '登录状态已失效，请重新登录。' : '')
const valid = computed(() => username.value.trim() && password.value)

async function submit() {
  if (!valid.value || sending.value) return
  sending.value = true
  error.value = ''
  try {
    await user.login(username.value.trim(), password.value)
    const target = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/') ? route.query.redirect : '/'
    await router.replace(target)
  } catch (reason) {
    error.value = reason.status === 401 ? '账号或密码错误，请重新输入。' : (reason.message || '登录失败，请稍后再试。')
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <main class="login-page">
    <section class="login-story" aria-label="小山有话说介绍">
      <div class="login-story-inner">
        <span class="login-kicker">SHANDONG UNIVERSITY COMMUNITY</span>
        <h1>听见山大，<br><em>也让山大听见你。</em></h1>
        <p>校园讨论、真实评价与校内资讯，在这里汇成每一位山大人的共同记忆。</p>
        <div class="login-trial-note"><ShieldCheck :size="18"/><span><b>试运行数据将正式保留</b>本账号发布、评论、点赞及评价均写入数据库。</span></div>
      </div>
    </section>

    <section class="login-panel">
      <form class="login-card" @submit.prevent="submit">
        <header><img src="/sdu-emblem.png" alt="山东大学校徽"><div><span>小山有话说</span><small>HILL TALK</small></div></header>
        <div class="login-heading"><span class="eyebrow">WELCOME BACK</span><h2>账号登录</h2><p>CAS 接入前使用本地试运行账号核验完整流程。</p></div>
        <label><span>账号</span><div class="login-input"><UserRound :size="19"/><input v-model="username" autocomplete="username" inputmode="numeric" placeholder="请输入学号" autofocus></div></label>
        <label><span>密码</span><div class="login-input"><LockKeyhole :size="19"/><input v-model="password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" placeholder="请输入密码"><button type="button" :aria-label="showPassword ? '隐藏密码' : '显示密码'" @click="showPassword = !showPassword"><EyeOff v-if="showPassword" :size="18"/><Eye v-else :size="18"/></button></div></label>
        <p v-if="error" class="login-error" role="alert">{{ error }}</p>
        <button class="login-submit" type="submit" :disabled="!valid || sending"><span>{{ sending ? '正在核验…' : '登录并进入' }}</span><ArrowRight :size="18"/></button>
        <p class="login-account-hint">试运行账号：202300450154</p>
      </form>
      <footer>小山有话说 · 山东大学校园社区试运行环境</footer>
    </section>
  </main>
</template>
