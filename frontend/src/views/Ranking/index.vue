<script setup>
import { ref, watch } from 'vue'
import { Trophy, Utensils, MessageSquareText, Sparkles } from '@lucide/vue'
import { fetchRankings } from '../../api'
import { useAppStore } from '../../store/app'
const period = ref('semester'); const type = ref('critic')
const app = useAppStore(); const list = ref([]); const loading = ref(false)
async function load() { loading.value = true; try { list.value = await fetchRankings(type.value, period.value) } catch (error) { app.notify(error.message || '榜单加载失败', 'error') } finally { loading.value = false } }
watch([type, period], load, { immediate: true })
</script>

<template>
  <div class="subpage page-container ranking-page">
    <section class="page-heading"><div><span class="eyebrow">HILL TALK HONORS</span><h1>校园荣誉榜</h1><p>认真表达的人，值得被更多人看见。</p></div><div class="segment-control"><button :class="{ active: period === 'semester' }" @click="period = 'semester'">本学期</button><button :class="{ active: period === 'all' }" @click="period = 'all'">总榜</button></div></section>
    <div class="rank-type"><button :class="{ active: type === 'critic' }" @click="type = 'critic'"><MessageSquareText/>山大评论家<small>有效评价总数</small></button><button :class="{ active: type === 'foodie' }" @click="type = 'foodie'"><Utensils/>山大美食家<small>菜品评价总数</small></button></div>
    <div v-if="loading" class="skeleton-list"><i v-for="n in 3" :key="n"></i></div><section v-else-if="list.length" class="podium">
      <article v-for="(person, idx) in list.slice(0, 3)" :key="person[0]" :class="`place-${idx + 1}`"><div class="medal"><Trophy :size="idx === 0 ? 34 : 26"/><i>{{ idx + 1 }}</i></div><span class="big-avatar">{{ person[0].slice(0, 1) }}</span><h3>{{ person[0] }}</h3><p>{{ person[1] }}</p><strong>{{ person[2] }}<small> 条有效评价</small></strong><em>获赞 {{ person[3] }}%</em></article>
    </section>
    <section v-if="list.length" class="rank-table"><header><span>排名</span><span>同学</span><span>有效评价</span><span>质量指数</span></header><div v-for="(person, idx) in list.slice(3)" :key="person[0]"><b>{{ idx + 4 }}</b><span><i>{{ person[0].slice(0, 1) }}</i><em><strong>{{ person[0] }}</strong><small>{{ person[1] }}</small></em></span><strong>{{ person[2] }}</strong><em>{{ person[3] }}%</em></div></section>
    <div v-else-if="!loading" class="empty-state"><Trophy :size="34"/><h3>榜单正在等待第一位贡献者</h3><p>提交有效评价后，你的正式数据会出现在这里。</p></div>
    <div class="quality-note"><Sparkles :size="20"/><p><b>关于质量指数</b><br>除评价数量外，还会参考字数、配图、获赞与“有效评价”标记，鼓励真实、有帮助的分享。</p></div>
  </div>
</template>
