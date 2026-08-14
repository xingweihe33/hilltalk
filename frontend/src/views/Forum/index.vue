<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Search, SlidersHorizontal, PenLine, TrendingUp, ShieldCheck, X, Send } from '@lucide/vue'
import { createPostComment, fetchForumPosts, fetchPostComments } from '../../api'
import PostCard from '../../components/forum/PostCard.vue'
import { useAppStore } from '../../store/app'
const app = useAppStore()
const route = useRoute(); const router = useRouter()
const query = ref('')
const activeChannel = ref('全部')
const loading = ref(true)
const posts = ref([])
const channels = ['全部', '官方通知', '校园生活', '学习互助', '失物招领']
const selectedPost = ref(null); const comments = ref([]); const commentText = ref(''); const commentsLoading = ref(false); const sending = ref(false)
async function loadPosts() {
  loading.value = true
  try { posts.value = await fetchForumPosts() } catch (error) { app.notify(error.message || '帖子加载失败', 'error') }
  finally { loading.value = false }
}
async function openComments(post) {
  selectedPost.value = post; commentsLoading.value = true; commentText.value = ''
  router.replace({ query: { ...route.query, post: post.id } })
  try { comments.value = await fetchPostComments(post.id) } catch (error) { app.notify(error.message || '评论加载失败', 'error') }
  finally { commentsLoading.value = false }
}
function closeComments() { selectedPost.value = null; comments.value = []; const next = { ...route.query }; delete next.post; router.replace({ query: next }) }
async function submitComment() {
  if (commentText.value.trim().length < 2 || sending.value) return app.notify('评论至少需要 2 个字', 'error')
  sending.value = true
  try {
    const created = await createPostComment(selectedPost.value.id, commentText.value)
    comments.value.push(created); commentText.value = ''; selectedPost.value.comments += 1
    const source = posts.value.find(item => item.id === selectedPost.value.id); if (source) source.comments = selectedPost.value.comments
    app.notify('评论已写入数据库')
  } catch (error) { app.notify(error.message || '评论提交失败', 'error') }
  finally { sending.value = false }
}
const contentCreated = event => { if (event.detail?.type === 'post') loadPosts() }
onMounted(async () => { await loadPosts(); window.addEventListener('hilltalk:content-created', contentCreated); const post = posts.value.find(item => String(item.id) === String(route.query.post)); if (post) openComments(post) })
onUnmounted(() => window.removeEventListener('hilltalk:content-created', contentCreated))
const filtered = computed(() => posts.value.filter(p => (activeChannel.value === '全部' || p.channel === activeChannel.value) && (!query.value || `${p.title}${p.excerpt}${p.tags}`.includes(query.value))))
</script>

<template>
  <div class="subpage page-container">
    <section class="page-heading"><div><span class="eyebrow">CAMPUS FORUM</span><h1>校园论坛</h1><p>自由表达，也认真倾听每一种校园声音。</p></div><button class="primary-button" @click="app.publishOpen = true"><PenLine :size="18"/>发布帖子</button></section>
    <div class="forum-toolbar"><div class="search-box"><Search :size="19"/><input v-model="query" placeholder="搜索标题、内容或标签"></div><button class="ghost-button"><SlidersHorizontal :size="18"/>筛选</button></div>
    <div class="tab-row"><button v-for="channel in channels" :key="channel" :class="{ active: activeChannel === channel }" @click="activeChannel = channel">{{ channel }}</button></div>
    <div class="content-layout">
      <div class="main-column">
        <div v-if="loading" class="skeleton-list"><i v-for="n in 3" :key="n"></i></div>
        <div v-else-if="filtered.length" class="post-list"><PostCard v-for="post in filtered" :key="post.id" :post="post" @comment="openComments"/></div>
        <div v-else class="empty-state"><Search :size="34"/><h3>没有找到相关讨论</h3><p>换个关键词或频道试试吧。</p></div>
      </div>
      <aside class="side-column">
        <section class="side-card"><span class="eyebrow">TRENDING</span><h2><TrendingUp :size="19"/> 热门话题</h2><div class="topic-list"><span><b># 期末复习搭子</b><em>2.4k 讨论</em></span><span><b># 山大夏日限定</b><em>1.8k 讨论</em></span><span><b># 选课避坑指南</b><em>968 讨论</em></span><span><b># 食堂新品测评</b><em>732 讨论</em></span></div></section>
        <section class="side-card safety-card"><ShieldCheck/><h3>友善交流公约</h3><p>尊重差异，保护隐私。异常频率操作会触发人机验证与临时限流。</p></section>
      </aside>
    </div>
    <div v-if="selectedPost" class="modal-backdrop" @click.self="closeComments"><section class="modal-card comment-modal"><header><div><span class="eyebrow">CAMPUS CONVERSATION</span><h2>{{ selectedPost.title }}</h2></div><button class="icon-button" @click="closeComments"><X :size="21"/></button></header><div v-if="commentsLoading" class="comment-loading">正在读取评论…</div><div v-else-if="comments.length" class="comment-list"><article v-for="comment in comments" :key="comment.id"><i>{{ comment.author.slice(0, 1) }}</i><div><header><b>{{ comment.author }}</b><time>{{ new Date(comment.createdAt).toLocaleString('zh-CN') }}</time></header><p>{{ comment.content }}</p></div></article></div><div v-else class="comment-empty">还没有评论，来留下第一句话吧。</div><footer class="comment-compose"><textarea v-model="commentText" rows="2" maxlength="500" placeholder="友善交流，认真回应……" @keydown.ctrl.enter="submitComment"></textarea><button class="primary-button" :disabled="sending" @click="submitComment"><Send :size="17"/>{{ sending ? '发送中…' : '发表评论' }}</button></footer></section></div>
  </div>
</template>
