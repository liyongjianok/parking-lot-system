import request from './request'

// 1. 查询列表
export function getVehicleList(params) {
  return request({
    url: '/vehicles',
    method: 'get',
    params // 会自动拼接成 ?page=1&plate_number=...
  })
}

// 2. 新增车辆
export function addVehicle(data) {
  return request({
    url: '/vehicles',
    method: 'post',
    data
  })
}

// 3. 修改车辆
export function updateVehicle(id, data) {
  return request({
    url: `/vehicles/${id}`,
    method: 'put',
    data
  })
}

// 4. 删除车辆
export function deleteVehicle(id) {
  return request({
    url: `/vehicles/${id}`,
    method: 'delete'
  })
}