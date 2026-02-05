import { createRouter, createWebHistory } from 'vue-router'
import Layout from '../layout/index.vue'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/login/Login.vue')
  },
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard', 
        name: 'Dashboard',
        component: () => import('../views/dashboard/Dashboard.vue'),
        meta: { title: '数据概览' }
      },
      {
        path: 'vehicle',
        name: 'Vehicle',
        component: () => import('../views/vehicle/VehicleList.vue')
      },
      {
        path: 'parking',
        name: 'Parking',
        component: () => import('../views/parking/ParkingRecord.vue') 
      },
      {
        path: 'rule',
        name: 'Rule',
        component: () => import('../views/rule/RuleList.vue') 
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// --- 全局前置守卫 ---
router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('park_token')
  
  // 如果去的是登录页，直接放行
  if (to.path === '/login') {
    next()
  } else {
    // 如果去的不是登录页，检查有没有 token
    if (token) {
      next() // 有 token，放行
    } else {
      next('/login') // 没 token，踢回登录页
    }
  }
})

export default router