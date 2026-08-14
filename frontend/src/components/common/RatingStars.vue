<script setup>
import { Star } from '@lucide/vue'
defineProps({ score: { type: Number, default: 0 }, interactive: Boolean })
const emit = defineEmits(['update:score'])
</script>

<template>
  <span class="stars" :class="{ interactive }" :aria-label="`评分 ${score} 分`">
    <button v-for="n in 5" :key="n" type="button" :disabled="!interactive" @click="emit('update:score', n)" :aria-label="`${n} 星`">
      <Star :size="17" :fill="n <= Math.round(score) ? 'currentColor' : 'transparent'" />
    </button>
  </span>
</template>
