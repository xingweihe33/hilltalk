<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Settings, Edit3, ShieldCheck, Eye, EyeOff, FileText, Star, Heart, Users, ChevronRight, LogOut, Bell, Bookmark } from '@lucide/vue'
import { useUserStore } from '../../store/user'
import { useAppStore } from '../../store/app'
import { changePassword } from '../../api'
const user = useUserStore(); const app = useAppStore(); const router = useRouter(); const editing = ref(false); const draft = ref({ ...user.profile }); const saving = ref(false); const passwordOpen = ref(false); const passwords = ref({ currentPassword: '', newPassword: '', confirm: '' })
const fields = [{ key: 'college', label: '学院' }, { key: 'major', label: '专业' }, { key: 'grade', label: '年级' }]
async function save() { saving.value = true; try { await user.updateProfile(draft.value); editing.value = false; app.notify('个人资料已写入数据库') } catch (error) { app.notify(error.message || '资料更新失败', 'error') } finally { saving.value = false } }
async function setPrivacy(key, value) { try { await user.updatePrivacy(key, value); app.notify('隐私设置已保存') } catch (error) { app.notify(error.message || '隐私设置保存失败', 'error') } }
async function signOut() { await user.logout(); await router.replace('/login') }
async function savePassword() { if (passwords.value.newPassword.length < 12) return app.notify('新密码至少 12 位', 'error'); if (passwords.value.newPassword !== passwords.value.confirm) return app.notify('两次输入的新密码不一致', 'error'); saving.value = true; try { await changePassword({ currentPassword: passwords.value.currentPassword, newPassword: passwords.value.newPassword }); user.clear(); await router.replace('/login'); app.notify('密码已更新，请重新登录') } catch (error) { app.notify(error.message || '密码修改失败', 'error') } finally { saving.value = false } }
</script>

<template>
  <div class="subpage page-container user-page">
    <section class="profile-hero"><div class="profile-avatar">{{ user.profile.avatar }}</div><div><span class="eyebrow">MY HILL TALK</span><h1>{{ user.profile.nickname }}</h1><p>{{ user.profile.bio }}</p><div class="profile-meta"><span v-if="user.privacy.college">{{ user.profile.college }}</span><span v-if="user.privacy.grade">{{ user.profile.grade }}</span></div></div><button class="ghost-button" @click="editing = !editing"><Edit3 :size="17"/>编辑资料</button></section>
    <section class="stats-grid"><div><FileText/><strong>{{ user.stats.posts }}</strong><span>发布</span></div><div><Star/><strong>{{ user.stats.reviews }}</strong><span>评价</span></div><div><Heart/><strong>{{ user.stats.likes }}</strong><span>获赞</span></div><div><Users/><strong>{{ user.stats.following }}</strong><span>关注</span></div></section>
    <div class="user-layout">
      <section class="settings-card"><header><div><ShieldCheck :size="21"/><span><h2>隐私展示</h2><p>你可以随时控制他人能看到的信息</p></span></div></header><div class="privacy-alert">为避免在小学院内被“年级 + 专业”唯一识别，建议只公开其中一项。</div><label v-for="field in fields" :key="field.key"><span><component :is="user.privacy[field.key] ? Eye : EyeOff" :size="18"/><b>{{ field.label }}</b><small>{{ user.profile[field.key] || '未填写' }}</small></span><input type="checkbox" :checked="user.privacy[field.key]" @change="setPrivacy(field.key, $event.target.checked)"><i></i></label></section>
      <aside class="user-menu"><RouterLink v-if="user.role === 'admin' || user.role === 'moderator'" to="/admin" class="admin-entry"><ShieldCheck/><span><b>内容管理</b><small>审核、举报与操作记录</small></span><ChevronRight/></RouterLink><button><Bell/><span><b>消息通知</b><small>评论、点赞与系统消息</small></span><ChevronRight/></button><button><Bookmark/><span><b>我的收藏</b><small>帖子、课程和美食</small></span><ChevronRight/></button><button @click="passwordOpen = true"><Settings/><span><b>修改密码</b><small>更新后将退出全部登录设备</small></span><ChevronRight/></button><button class="danger" @click="signOut"><LogOut/><span><b>退出登录</b></span></button></aside>
    </div>
    <div v-if="editing" class="modal-backdrop" @click.self="editing = false"><section class="modal-card"><header><h2>编辑个人资料</h2><button class="icon-button" @click="editing = false">×</button></header><label>昵称<input v-model="draft.nickname"></label><label>个性签名<textarea v-model="draft.bio" rows="3"></textarea></label><label>学院<input v-model="draft.college"></label><label>专业<input v-model="draft.major"></label><label>年级<input v-model="draft.grade"></label><footer><button class="ghost-button" @click="editing = false">取消</button><button class="primary-button" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存更改' }}</button></footer></section></div>
    <div v-if="passwordOpen" class="modal-backdrop" @click.self="passwordOpen = false"><section class="modal-card"><header><h2>修改登录密码</h2><button class="icon-button" @click="passwordOpen = false">×</button></header><label>当前密码<input v-model="passwords.currentPassword" type="password" autocomplete="current-password"></label><label>新密码<input v-model="passwords.newPassword" type="password" autocomplete="new-password" placeholder="至少 12 位，不能与账号相同"></label><label>确认新密码<input v-model="passwords.confirm" type="password" autocomplete="new-password"></label><div class="privacy-alert">修改成功后，所有设备上的登录状态都会立即失效。</div><footer><button class="ghost-button" @click="passwordOpen = false">取消</button><button class="primary-button" :disabled="saving" @click="savePassword">{{ saving ? '更新中…' : '更新密码' }}</button></footer></section></div>
  </div>
</template>
