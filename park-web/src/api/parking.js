import request from './request'

// 获取记录列表
export function getParkingList(params) {
  return request({
    url: '/parking/records', // 对应刚才后端加的路由
    method: 'get',
    params
  })
}

// 模拟车辆入场
export function vehicleEntry(data) {
  return request({
    url: '/parking/entry',
    method: 'post',
    data
  })
}

// 模拟车辆出场
export function vehicleExit(data) {
  return request({
    url: '/parking/exit',
    method: 'post',
    data
  })
}

// 新增：支付并出场
export function payExit(data) {
  return request({
    url: '/parking/pay',
    method: 'post',
    data
  })
}