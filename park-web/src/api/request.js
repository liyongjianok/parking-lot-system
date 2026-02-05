import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '../router' // 引入路由以便跳转

const service = axios.create({
  baseURL: '/api/v1',
  timeout: 5000
})

// --- 请求拦截器 ---
service.interceptors.request.use(
  config => {
    // 每次发送请求之前，从 localStorage 拿 token
    const token = localStorage.getItem('park_token')
    if (token) {
      // 按照 JWT 标准，放在 Header 里: Authorization: Bearer <token>
      config.headers['Authorization'] = 'Bearer ' + token
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// --- 响应拦截器 ---
service.interceptors.response.use(
  response => {
    return response.data
  },
  error => {
    // 如果后端返回 401 (未授权)，说明 token 过期或无效
    if (error.response && error.response.status === 401) {
      ElMessage.error('登录已过期，请重新登录')
      localStorage.removeItem('park_token') // 清除脏 token
      router.push('/login') // 强制跳回登录页
    } else {
      const msg = error.response?.data?.error || '请求失败'
      ElMessage.error(msg)
    }
    return Promise.reject(error)
  }
)

export default service