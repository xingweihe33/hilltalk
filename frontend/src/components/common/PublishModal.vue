<script setup>
import { ref, computed } from 'vue'
import { X, ImagePlus, ShieldCheck } from '@lucide/vue'
import { useAppStore } from '../../store/app'
import { submitContent, uploadImage } from '../../api'

const emit = defineEmits(['close'])
const app = useAppStore()
const type = ref('post')
const title = ref('')
const content = ref('')
const tags = ref('')
const channel = ref('校园生活')
const objectType = ref('course')
const sending = ref(false)
const imageFile = ref(null)
const fileInput = ref(null)
const valid = computed(() => title.value.trim().length >= 4 && content.value.trim().length >= 10)
async function submit() {
  if (!valid.value) return app.notify('标题至少 4 字，正文至少 10 字', 'error')
  sending.value = true
  try {
    let image = ''
    if (type.value === 'post' && imageFile.value) image = (await uploadImage('post', imageFile.value)).publicUrl
    await submitContent({ type: type.value, objectType: objectType.value, channel: channel.value, title: title.value, content: content.value, tags: tags.value, image })
    emit('close')
    window.dispatchEvent(new CustomEvent('hilltalk:content-created', { detail: { type: type.value } }))
    app.notify(type.value === 'post' ? '帖子已发布并写入数据库' : '提名已提交审核')
  } catch (error) { app.notify(error.message || '提交失败，请稍后再试', 'error') }
  finally { sending.value = false }
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <section class="modal-card" role="dialog" aria-modal="true" aria-labelledby="publish-title">
      <header><div><span class="eyebrow">分享校园此刻</span><h2 id="publish-title">发布内容</h2></div><button class="icon-button" @click="emit('close')"><X :size="21"/></button></header>
      <div class="segment-control">
        <button :class="{ active: type === 'post' }" @click="type = 'post'">发布帖子</button>
        <button :class="{ active: type === 'nominate' }" @click="type = 'nominate'">提名评价对象</button>
      </div>
      <label v-if="type === 'post'">频道<select v-model="channel"><option>校园生活</option><option>学习互助</option><option>失物招领</option></select></label>
      <label v-else>对象类型<select v-model="objectType"><option value="course">课程</option><option value="food">菜品</option></select></label>
      <label>标题<input v-model="title" :placeholder="type === 'post' ? '一句话说清你想分享的事' : '课程或菜品的规范名称'" maxlength="50"></label>
      <label>正文<textarea v-model="content" placeholder="补充详细信息，让讨论更有价值……" rows="6" maxlength="800"></textarea><small>{{ content.length }}/800</small></label>
      <label>标签<input v-model="tags" placeholder="多个标签用空格分隔"></label>
      <div v-if="type === 'post'" class="upload-row"><input ref="fileInput" type="file" accept="image/jpeg,image/png,image/gif" hidden @change="imageFile = $event.target.files[0] || null"><button class="ghost-button" type="button" @click="fileInput.click()"><ImagePlus :size="18"/>{{ imageFile ? imageFile.name : '添加图片' }}</button><span><ShieldCheck :size="16"/>图片将重编码并清除元数据</span></div>
      <footer><button class="ghost-button" @click="emit('close')">取消</button><button class="primary-button" :disabled="sending" @click="submit">{{ sending ? '提交中…' : '确认发布' }}</button></footer>
    </section>
  </div>
</template>
