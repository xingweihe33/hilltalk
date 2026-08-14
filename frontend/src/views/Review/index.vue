<script setup>
import { ref, watch, watchEffect } from 'vue'
import { useRoute } from 'vue-router'
import { Search, Plus, X, Send, ShieldCheck } from '@lucide/vue'
import { createReview, fetchReviewObjects } from '../../api'
import ReviewCard from '../../components/review/ReviewCard.vue'
import RatingStars from '../../components/common/RatingStars.vue'
import { useAppStore } from '../../store/app'
const route = useRoute(); const app = useAppStore()
const tab = ref(route.query.tab === 'food' ? 'food' : 'course'); const query = ref(''); const selected = ref(null); const score = ref(5); const text = ref(''); const items = ref([]); const loading = ref(false); const sending = ref(false)
watchEffect(() => { if (route.query.tab === 'food') tab.value = 'food' })
async function load() { loading.value = true; try { items.value = await fetchReviewObjects(tab.value, query.value) } catch (error) { app.notify(error.message || '评价对象加载失败', 'error') } finally { loading.value = false } }
let timer
watch([tab, query], () => { clearTimeout(timer); timer = setTimeout(load, 220) }, { immediate: true })
async function submit() {
  if (text.value.trim().length < 15) return app.notify('评价至少写满 15 个字，更有参考价值', 'error')
  sending.value = true
  try { await createReview(selected.value.id, { score: score.value, metrics: {}, content: text.value, images: [] }); selected.value = null; text.value = ''; score.value = 5; await load(); app.notify('评价已写入数据库并进入审核') }
  catch (error) { app.notify(error.message || '评价提交失败', 'error') }
  finally { sending.value = false }
}
</script>

<template>
  <div class="subpage page-container">
    <section class="page-heading"><div><span class="eyebrow">REAL REVIEWS</span><h1>真实评价，帮你做选择</h1><p>来自同学的多维体验，不用再靠运气选课、点餐。</p></div><button class="ghost-button" @click="app.publishOpen = true"><Plus :size="18"/>提名新对象</button></section>
    <div class="review-hero-bar"><div class="segment-control large"><button :class="{ active: tab === 'course' }" @click="tab = 'course'">课程评价</button><button :class="{ active: tab === 'food' }" @click="tab = 'food'">食堂美食</button></div><div class="search-box"><Search :size="18"/><input v-model="query" :placeholder="tab === 'course' ? '搜索课程或教师' : '搜索菜品或餐厅'"></div></div>
    <div v-if="loading" class="skeleton-list"><i v-for="n in 3" :key="n"></i></div><div v-else class="review-grid three"><ReviewCard v-for="item in items" :key="item.id" :item="item" @review="selected = $event"/></div>
    <section class="nomination-note"><ShieldCheck :size="21"/><div><b>每一个评价对象都经过审核</b><p>用户提名将进行名称规范化与去重，避免“高数”“高等数学”等重复条目影响评分。</p></div></section>
    <div v-if="selected" class="modal-backdrop" @click.self="selected = null"><section class="modal-card review-modal"><header><div><span class="eyebrow">SHARE EXPERIENCE</span><h2>评价 {{ selected.name }}</h2></div><button class="icon-button" @click="selected = null"><X :size="21"/></button></header><label>总体评分<RatingStars :score="score" interactive @update:score="score = $event"/></label><label>评价内容<textarea v-model="text" rows="5" maxlength="500" placeholder="说说真实体验：课堂收获、作业量，或口味、分量……"></textarea><small>{{ text.length }}/500（至少15字）</small></label><footer><button class="ghost-button" @click="selected = null">取消</button><button class="primary-button" :disabled="sending" @click="submit"><Send :size="17"/>{{ sending ? '提交中…' : '提交评价' }}</button></footer></section></div>
  </div>
</template>
