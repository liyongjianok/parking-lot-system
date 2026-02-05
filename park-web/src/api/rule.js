import request from './request'

// 获取规则列表
export function getRuleList() {
  return request({
    url: '/rules',
    method: 'get'
  })
}

// 添加新规则
export function addRule(data) {
  return request({
    url: '/rules',
    method: 'post',
    data
  })
}