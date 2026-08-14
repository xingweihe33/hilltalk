<script setup>
import { ref, computed, onMounted } from 'vue'
import { Search, ExternalLink, Radio, Sparkles, Info } from '@lucide/vue'
import { fetchNews } from '../../api'
import { useAppStore } from '../../store/app'
const app = useAppStore(); const newsItems = ref([]); const active = ref('全部'); const query = ref(''); const categories = ['全部', '教务', '学术', '活动', '后勤', '就业']
const filtered = computed(() => newsItems.value.filter(n => (active.value === '全部' || n.type === active.value) && (!query.value || `${n.title}${n.summary}`.includes(query.value))))
onMounted(async () => { try { newsItems.value = await fetchNews() } catch (error) { app.notify(error.message || '资讯加载失败', 'error') } })
</script>

<template>
  <div class="subpage page-container">
    <section class="page-heading"><div><span class="eyebrow">CAMPUS NEWS</span><h1>校内资讯</h1><p>重要通知、学术活动与校园生活，不让关键信息被错过。</p></div><div class="source-pill"><Radio :size="17"/>每日更新</div></section>
    <div class="news-feature"><div><span><Sparkles :size="16"/>为你推荐</span><h2>2026—2027学年第一学期<br>本科生选课提示</h2><p>根据你的年级与学院信息推荐 · 来源：本科生院</p><button>查看详情 <ExternalLink :size="16"/></button></div><div class="date-art"><b>17</b><span>JUL<br>2026</span></div></div>
    <div class="forum-toolbar"><div class="tab-row"><button v-for="c in categories" :key="c" :class="{ active: active === c }" @click="active = c">{{ c }}</button></div><div class="search-box compact-search"><Search :size="18"/><input v-model="query" placeholder="搜索资讯"></div></div>
    <div class="news-list"><article v-for="item in filtered" :key="item.id"><time><b>{{ item.date.split('-')[1] }}</b><span>{{ item.date.split('-')[0] }}月</span></time><div><div class="news-tags"><span>{{ item.type }}</span><em v-if="item.hot">热门</em><em v-if="item.demo">演示内容</em></div><h2>{{ item.title }}</h2><p>{{ item.summary }}</p><small>{{ item.source }}</small></div><button class="icon-button"><ExternalLink :size="18"/></button></article></div>
    <div class="compliance-note"><Info :size="18"/><p><b>信息来源说明：</b>当前演示内容采用公开信息人工录入。正式接入自动同步前，将确认来源网站 robots.txt、版权声明并取得必要授权。</p></div>
  </div>
</template>
