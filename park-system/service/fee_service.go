package service

import (
	"math"
	"park-system/database"
	"park-system/model"
	"time"
)

// CalculateFee 计算停车费
// entryTime: 入场时间
// exitTime: 出场时间
// return: (费用, 应用的规则名称, 错误)
func CalculateFee(entryTime, exitTime time.Time) (float64, string, error) {
	// 1. 获取默认计费规则
	var rule model.FeeRule
	err := database.DB.Where("is_default = ?", true).First(&rule).Error
	if err != nil {
		// 如果没有配置规则，兜底返回 0 元或抛错
		// 这里为了演示，如果没有规则，默认免费
		return 0.0, "无计费规则", nil
	}

	// 2. 计算总时长 (分钟)
	duration := exitTime.Sub(entryTime)
	totalMinutes := int(math.Ceil(duration.Minutes()))

	// 3. 规则判断: 免费时长
	if totalMinutes <= rule.FreeTime {
		return 0.0, rule.Name + "(免费期内)", nil
	}

	// 4. 开始计算
	totalFee := 0.0

	// 4.1 首段计费
	// 即使只是超过免费时长1分钟，也要算首段费用
	totalFee += rule.BasePrice

	// 扣除首段时长
	remainMinutes := totalMinutes - rule.BaseTime

	// 4.2 后续计费
	if remainMinutes > 0 {
		// 向上取整计算单位数
		// 例如：剩余 10 分钟，单位 30 分钟 -> 算 1 个单位
		units := math.Ceil(float64(remainMinutes) / float64(rule.UnitTime))
		totalFee += units * rule.UnitPrice
	}

	// 5. 封顶逻辑 (简化版：假设总时长不超过24小时，或者简单按总价封顶)
	// 复杂的跨天封顶需要更复杂的算法（切割时间段），这里先做简单总价封顶
	if rule.DailyCap > 0 && totalFee > rule.DailyCap {
		totalFee = rule.DailyCap
	}

	return totalFee, rule.Name, nil
}
