const API_BASE = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '')

function cookie(name) {
  const prefix = `${encodeURIComponent(name)}=`
  const value = document.cookie.split('; ').find(item => item.startsWith(prefix))
  return value ? decodeURIComponent(value.slice(prefix.length)) : ''
}

function queryString(params = {}) {
  const query = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') query.set(key, value)
  })
  const value = query.toString()
  return value ? `?${value}` : ''
}

async function request(path, options = {}) {
  const headers = new Headers(options.headers || {})
  if (options.body && !(options.body instanceof FormData)) headers.set('Content-Type', 'application/json')
  const method = (options.method || 'GET').toUpperCase()
  if (!['GET', 'HEAD', 'OPTIONS'].includes(method)) {
    const csrf = cookie('hilltalk_csrf')
    if (csrf) headers.set('X-CSRF-Token', csrf)
  }
  const response = await fetch(`${API_BASE}${path}`, { ...options, headers, credentials: 'include' })
  if (response.status === 204) return null

  const contentType = response.headers.get('content-type') || ''
  const data = contentType.includes('application/json') ? await response.json() : await response.text()
  if (!response.ok) {
    if (response.status === 401 && path !== '/auth/login') {
      window.dispatchEvent(new CustomEvent('hilltalk:unauthorized'))
    }
    const error = new Error(data?.message || `请求失败（${response.status}）`)
    error.status = response.status
    error.code = data?.code
    error.details = data?.details
    throw error
  }
  return data
}

const json = body => JSON.stringify(body)

export async function login(username, password) {
  return request('/auth/login', { method: 'POST', body: json({ username, password }) })
}

export async function logout() {
  return request('/auth/logout', { method: 'POST' })
}
export const logoutAll = () => request('/auth/logout-all', { method: 'POST' })
export const changePassword = payload => request('/auth/change-password', { method: 'POST', body: json(payload) })

export const fetchMe = () => request('/users/me')
export const updateMe = payload => request('/users/me', { method: 'PATCH', body: json(payload) })
export const updatePrivacy = payload => request('/users/me/privacy', { method: 'PATCH', body: json(payload) })

export const fetchForumPosts = (query = '', channel = '') => request(`/posts${queryString({ query, channel })}`)
export const fetchPostComments = postId => request(`/posts/${postId}/comments`)
export const createPostComment = (postId, content) => request(`/posts/${postId}/comments`, { method: 'POST', body: json({ content }) })
export const togglePostLike = postId => request(`/posts/${postId}/like`, { method: 'POST' })

export const fetchReviewObjects = (type = '', query = '') => request(`/review-objects${queryString({ type, query })}`)
export const createReview = (objectId, payload) => request(`/review-objects/${objectId}/reviews`, { method: 'POST', body: json(payload) })
export const fetchNews = (type = '', query = '') => request(`/news${queryString({ type, query })}`)
export const fetchRankings = (type = 'critic', period = 'semester') => request(`/rankings${queryString({ type, period })}`)
export const submitContent = payload => request('/content', { method: 'POST', body: json(payload) })
export const presignUpload = payload => request('/uploads/presign', { method: 'POST', body: json(payload) })
export function uploadImage(kind, file) { const body = new FormData(); body.append('kind', kind); body.append('file', file); return request('/uploads/image', { method: 'POST', body }) }
export const createReport = payload => request('/reports', { method: 'POST', body: json(payload) })
export const fetchAdminQueue = kind => request(`/admin/${kind}`)
export const moderateAdminItem = (kind, id, payload) => request(`/admin/${kind}/${id}`, { method: 'PATCH', body: json(payload) })
export const moderateTarget = (target, id, payload) => request(`/admin/${target}/${id}`, { method: 'PATCH', body: json(payload) })
