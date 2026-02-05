/**
 * GB 3648-2018 机动车号牌校验正则
 * 涵盖：蓝牌、黄牌、新能源(绿牌)、军警、使馆、港澳车等
 */
export const PLATE_REGEX = /^([京津沪渝冀豫云辽黑湘皖鲁新苏浙赣鄂桂甘晋蒙陕吉闽贵粤青藏川宁琼使领][A-Z][A-HJ-NP-Z0-9]{4,5}[A-HJ-NP-Z0-9挂学警港澳])$|^([A-Z]{2}[0-9]{5})$|^([0-9]{6}使)$/

/**
 * 校验车牌是否合法
 * @param {string} plate 
 * @returns boolean
 */
export function validatePlate(plate) {
  if (!plate) return false
  return PLATE_REGEX.test(plate)
}

/**
 * 根据车牌规则判断颜色
 * @param {string} plate 
 * @returns string 'blue' | 'green' | 'yellow' | 'white' | 'black' | 'temp'
 */
export function getPlateColor(plate) {
  if (!plate) return 'blue' // 默认

  // 1. 临时车牌 / 无牌自定义 (非标准格式统称为临时)
  if (!PLATE_REGEX.test(plate)) {
    return 'temp'
  }

  // 2. 新能源 (绿牌)：通常是 8 位，且包含 D/F
  // 小型新能源：第3位是D/F；大型新能源：第8位是D/F
  if (plate.length === 8) {
    return 'green'
  }

  // 3. 黄牌：大型车、挂车、教练车 (最后一位是 挂/学) 或 摩托车
  if (plate.includes('学') || plate.includes('挂') || plate.length > 7) { 
    // 注意：部分黄牌也是7位，但在简单逻辑下，教/挂是核心特征
    // 这里简单判定，如果包含特定汉字归为黄牌
    return 'yellow'
  }

  // 4. 白牌：警车、军车
  if (plate.includes('警') || /^[A-Z]{2}/.test(plate)) {
    return 'white'
  }

  // 5. 黑牌：使领馆、港澳
  if (plate.includes('使') || plate.includes('领') || plate.includes('港') || plate.includes('澳')) {
    return 'black'
  }

  // 6. 默认为蓝牌
  return 'blue'
}