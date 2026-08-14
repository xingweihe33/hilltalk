<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ArrowRight, BookOpen, Utensils, Newspaper, MessageCircleMore, Sparkles, MapPin, CalendarDays } from '@lucide/vue'
import { fetchForumPosts, fetchReviewObjects, fetchNews } from '../api'
import PostCard from '../components/forum/PostCard.vue'
import ReviewCard from '../components/review/ReviewCard.vue'
import { useAppStore } from '../store/app'
const app = useAppStore()
const forumPosts = ref([])
const reviewObjects = reactive({ course: [], food: [] })
const newsItems = ref([])
async function load() {
  try {
    const [posts, courses, food, news] = await Promise.all([fetchForumPosts(), fetchReviewObjects('course'), fetchReviewObjects('food'), fetchNews()])
    forumPosts.value = posts
    reviewObjects.course = courses
    reviewObjects.food = food
    newsItems.value = news
  } catch (error) { app.notify(error.message || '首页数据加载失败', 'error') }
}
onMounted(load)
</script>

<template>
  <div class="home-page">
    <section class="hero">
      <div class="hero-image" aria-hidden="true"></div>
      <div class="hero-shade"></div>
      <div class="page-container hero-content">
        <span class="hero-kicker"><Sparkles :size="15"/>山东大学校园社区</span>
        <h1>听见山大，<br><em>也让山大听见你。</em></h1>
        <p>分享校园见闻，寻找真实评价，不错过每一条与你有关的消息。</p>
        <div class="hero-actions"><button class="primary-button light" @click="app.publishOpen = true">分享此刻 <ArrowRight :size="18"/></button><RouterLink to="/forum" class="hero-link">逛逛校园论坛</RouterLink></div>
        <div class="hero-weather"><span>济南 · 31°C 晴</span><i></i><span>今日宜：去图书馆吹空调</span></div>
      </div>
    </section>

    <div class="page-container home-content">
      <section class="quick-grid" aria-label="快捷入口">
        <RouterLink to="/forum"><i class="red"><MessageCircleMore/></i><div><b>校园论坛</b><span>看看大家在聊什么</span></div><ArrowRight/></RouterLink>
        <RouterLink to="/review"><i class="gold"><BookOpen/></i><div><b>课程评价</b><span>选课前先听听过来人</span></div><ArrowRight/></RouterLink>
        <RouterLink to="/review?tab=food"><i class="green"><Utensils/></i><div><b>校园美食</b><span>今天吃点不一样的</span></div><ArrowRight/></RouterLink>
        <RouterLink to="/news"><i class="blue"><Newspaper/></i><div><b>校内资讯</b><span>重要消息一站掌握</span></div><ArrowRight/></RouterLink>
      </section>

      <div class="content-layout">
        <div class="main-column">
          <section class="content-section">
            <header class="section-title"><div><span class="eyebrow">CAMPUS TALK</span><h2>此刻，大家在聊</h2></div><RouterLink to="/forum">全部讨论 <ArrowRight :size="16"/></RouterLink></header>
            <div class="post-list"><PostCard v-for="post in forumPosts.slice(0, 3)" :key="post.id" :post="post" @comment="$router.push({ path: '/forum', query: { post: $event.id } })"/></div>
          </section>
        </div>
        <aside class="side-column">
          <section class="side-card notice-card">
            <header><span class="eyebrow">JUST IN</span><h2>校园新鲜事</h2></header>
            <RouterLink v-for="item in newsItems.slice(0, 4)" :key="item.id" to="/news" class="mini-news"><time>{{ item.date }}</time><div><span>{{ item.type }}</span><h3>{{ item.title }}</h3></div></RouterLink>
            <RouterLink to="/news" class="text-link">查看全部资讯 <ArrowRight :size="15"/></RouterLink>
          </section>
          <section class="side-card today-card">
            <span class="eyebrow">TODAY ON CAMPUS</span><h2>今天在校园</h2>
            <div><CalendarDays :size="19"/><p><b>18:30</b> 青年学术沙龙</p></div><div><MapPin :size="19"/><p><b>中心校区</b> 知新楼 A 座</p></div>
          </section>
        </aside>
      </div>

      <section class="content-section featured-reviews">
        <header class="section-title"><div><span class="eyebrow">WORTH TRYING</span><h2>本周值得一试</h2></div><RouterLink to="/review">发现更多 <ArrowRight :size="16"/></RouterLink></header>
        <div class="review-grid"><ReviewCard v-if="reviewObjects.course[0]" :item="reviewObjects.course[0]" @review="$router.push('/review')"/><ReviewCard v-if="reviewObjects.food[0]" :item="reviewObjects.food[0]" @review="$router.push('/review?tab=food')"/></div>
      </section>
    </div>
  </div>
</template>
