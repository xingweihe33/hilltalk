<script setup>
import { onMounted, ref } from 'vue'
import { Check, ClipboardCheck, FileWarning, History, Inbox, RefreshCw, X } from '@lucide/vue'
import { fetchAdminQueue, moderateAdminItem } from '../api'
import { useAppStore } from '../store/app'

const app = useAppStore()
const tab = ref('reviews')
const items = ref([])
const loading = ref(false)
const tabs = [
  { key: 'reviews', label: '待审评价', icon: ClipboardCheck },
  { key: 'nominations', label: '对象提名', icon: Inbox },
  { key: 'reports', label: '用户举报', icon: FileWarning },
  { key: 'actions', label: '操作记录', icon: History },
]

async function load(key = tab.value) {
  tab.value = key; loading.value = true
  try { items.value = await fetchAdminQueue(key) }
  catch (error) { items.value = []; app.notify(error.status === 403 ? '当前账号没有管理权限' : error.message, 'error') }
  finally { loading.value = false }
}

async function act(item, status) {
  const reason = window.prompt('请输入处理说明（将写入审计日志）', status === 'approved' ? '内容符合社区规范' : '内容不符合社区规范')
  if (reason === null) return
  try { await moderateAdminItem(tab.value, item.id, { status, reason }); app.notify('处理结果已保存'); await load() }
  catch (error) { app.notify(error.message || '处理失败', 'error') }
}
onMounted(load)
</script>

<template>
  <div class="subpage page-container admin-page">
    <section class="page-heading"><div><span class="eyebrow">MODERATION CONSOLE</span><h1>内容管理</h1><p>所有处理动作都会记录管理员、对象、时间与原因。</p></div><button class="ghost-button" :disabled="loading" @click="load()"><RefreshCw :size="17"/>刷新</button></section>
    <div class="admin-tabs"><button v-for="item in tabs" :key="item.key" :class="{ active: tab === item.key }" @click="load(item.key)"><component :is="item.icon" :size="18"/>{{ item.label }}</button></div>
    <div v-if="loading" class="skeleton-list"><i v-for="n in 3" :key="n"></i></div>
    <div v-else-if="items.length" class="admin-list">
      <article v-for="item in items" :key="item.id">
        <header><span>#{{ item.id }}</span><time>{{ item.createdAt ? new Date(item.createdAt).toLocaleString('zh-CN') : '' }}</time></header>
        <template v-if="tab === 'reviews'"><h2>{{ item.author }} · {{ item.score }} 星</h2><p>{{ item.content }}</p><small>评价对象 ID：{{ item.objectId }}</small><footer><button class="ghost-button danger-text" @click="act(item, 'rejected')"><X :size="16"/>驳回</button><button class="primary-button" @click="act(item, 'approved')"><Check :size="16"/>通过</button></footer></template>
        <template v-else-if="tab === 'nominations'"><h2>{{ item.type === 'course' ? '课程' : '菜品' }} · {{ item.title }}</h2><p>{{ item.content }}</p><footer><button class="ghost-button danger-text" @click="act(item, 'rejected')"><X :size="16"/>驳回</button><button class="primary-button" @click="act(item, 'approved')"><Check :size="16"/>通过并建档</button></footer></template>
        <template v-else-if="tab === 'reports'"><h2>{{ item.reporter }} 举报 {{ item.targetType }} #{{ item.targetId }}</h2><p><b>{{ item.reason }}</b><br>{{ item.details }}</p><footer><button class="ghost-button" @click="act(item, 'dismissed')">驳回举报</button><button class="primary-button" @click="act(item, 'resolved')">标记已处理</button></footer></template>
        <template v-else><h2>{{ item.targetType }} #{{ item.targetId }} · {{ item.action }}</h2><p>{{ item.reason || '未填写处理说明' }}</p><small>管理员 ID：{{ item.adminId }}</small></template>
      </article>
    </div>
    <div v-else class="empty-state"><ClipboardCheck :size="36"/><h3>当前队列为空</h3><p>没有等待处理的内容。</p></div>
  </div>
</template>
