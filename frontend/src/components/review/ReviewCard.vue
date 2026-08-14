<script setup>
import { ChevronRight, MessageSquareText } from '@lucide/vue'
import RatingStars from '../common/RatingStars.vue'
defineProps({ item: { type: Object, required: true } })
defineEmits(['review'])
</script>

<template>
  <article class="review-card">
    <div class="review-card-head"><div class="object-icon">{{ item.name.slice(0, 1) }}</div><div><h3>{{ item.name }} <small v-if="item.demo" class="demo-label">演示评分</small></h3><p>{{ item.sub }}</p></div><button class="icon-button"><ChevronRight :size="19"/></button></div>
    <div class="score-block"><strong>{{ item.score }}</strong><div><RatingStars :score="item.score"/><small>{{ item.count }} 条真实评价</small></div></div>
    <div class="metric-list"><div v-for="(value, key) in item.metrics" :key="key"><span>{{ key }}</span><i><b :style="{ width: `${value / 5 * 100}%` }"></b></i><em>{{ value }}</em></div></div>
    <div class="tag-row"><span v-for="badge in item.badges" :key="badge">{{ badge }}</span></div>
    <button class="review-action" @click="$emit('review', item)"><MessageSquareText :size="17"/>写评价</button>
  </article>
</template>
