<script setup>
import { ref, watch } from 'vue'
import { Heart, MessageCircle, Bookmark, BadgeCheck, MoreHorizontal } from '@lucide/vue'
import { createReport, togglePostLike } from '../../api'
import { useAppStore } from '../../store/app'
const props = defineProps({ post: { type: Object, required: true } })
const emit = defineEmits(['comment'])
const app = useAppStore()
const liked = ref(Boolean(props.post.liked))
const likes = ref(props.post.likes || 0)
const liking = ref(false)
watch(() => [props.post.liked, props.post.likes], ([nextLiked, nextLikes]) => { liked.value = Boolean(nextLiked); likes.value = nextLikes || 0 })
async function toggleLike() {
  if (liking.value) return
  liking.value = true
  try {
    const value = await togglePostLike(props.post.id)
    liked.value = value.liked
    likes.value = value.likes
  } catch (error) {
    app.notify(error.message || '点赞失败，请稍后再试', 'error')
  } finally { liking.value = false }
}
async function reportPost() {
  const reason = window.prompt('请简要说明举报原因')
  if (!reason) return
  try { await createReport({ targetType: 'post', targetId: props.post.id, reason, details: '' }); app.notify('举报已提交，管理员会尽快处理') }
  catch (error) { app.notify(error.message || '举报提交失败', 'error') }
}
</script>

<template>
  <article class="post-card" :class="{ official: post.official }">
    <div class="post-meta">
      <span class="channel" :class="{ official: post.official }"><BadgeCheck v-if="post.official" :size="14"/>{{ post.channel }}</span>
      <span v-if="post.demo" class="demo-label">演示内容</span>
      <span>{{ post.time }}</span><button class="more-button" aria-label="举报内容" @click="reportPost"><MoreHorizontal :size="18"/></button>
    </div>
    <h3>{{ post.title }}</h3>
    <p>{{ post.excerpt }}</p>
    <img v-if="post.image" :src="post.image" alt="暖色校园建筑与学生插画" class="post-image">
    <div class="tag-row"><span v-for="tag in post.tags" :key="tag"># {{ tag }}</span></div>
    <footer>
      <span class="post-author"><i>{{ post.author.slice(0, 1) }}</i>{{ post.author }}</span>
      <div>
        <button :class="{ liked }" :disabled="liking" @click="toggleLike"><Heart :size="18" :fill="liked ? 'currentColor' : 'none'"/>{{ likes }}</button>
        <button @click="emit('comment', post)"><MessageCircle :size="18"/>{{ post.comments }}</button>
        <button aria-label="收藏"><Bookmark :size="18"/></button>
      </div>
    </footer>
  </article>
</template>
