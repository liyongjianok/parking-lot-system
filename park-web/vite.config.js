import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0', // 允许局域网访问
    port: 5173,      // 前端端口
    proxy: {
      // 当你访问 /api 开头的路径时，Vite 会帮你转发到 http://localhost:8080
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
        // 注意：我们后端路由本身就是 /api/v1/... 所以这里不需要 rewrite 去掉 /api
      }
    }
  }
})