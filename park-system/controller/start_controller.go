package controller

import (
	"net/http"
	"park-system/database"
	"park-system/model"
	"time"

	"github.com/gin-gonic/gin"
)

// StatResponse 统计数据返回结构
type StatResponse struct {
	TodayIncome float64   `json:"today_income"`
	MonthIncome float64   `json:"month_income"`
	YearIncome  float64   `json:"year_income"`
	ChartData   []float64 `json:"chart_data"` // 近7天数据
	ChartDate   []string  `json:"chart_date"` // 近7天日期
}

// GetStatistics 获取首页统计数据
func GetStatistics(c *gin.Context) {
	var resp StatResponse
	now := time.Now()

	// 1. 计算今日收入
	// 逻辑：exit_time 在今天 00:00:00 之后，且 status = 1 (已出场)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	database.DB.Model(&model.ParkingRecord{}).
		Where("status = 1 AND exit_time >= ?", todayStart).
		Select("COALESCE(SUM(total_amount), 0)"). // COALESCE 防止返回 null
		Scan(&resp.TodayIncome)

	// 2. 计算本月收入
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	database.DB.Model(&model.ParkingRecord{}).
		Where("status = 1 AND exit_time >= ?", monthStart).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&resp.MonthIncome)

	// 3. 计算本年收入
	yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	database.DB.Model(&model.ParkingRecord{}).
		Where("status = 1 AND exit_time >= ?", yearStart).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&resp.YearIncome)

	// 4. 计算近 7 天趋势 (用于图表)
	// 我们需要倒推7天，每天查一次
	resp.ChartData = make([]float64, 0)
	resp.ChartDate = make([]string, 0)

	for i := 6; i >= 0; i-- {
		dayDate := now.AddDate(0, 0, -i) // 比如：今天, 昨天, 前天...

		// 当天的开始时间 00:00:00
		dayStart := time.Date(dayDate.Year(), dayDate.Month(), dayDate.Day(), 0, 0, 0, 0, dayDate.Location())
		// 当天的结束时间 23:59:59
		dayEnd := dayStart.Add(24 * time.Hour)

		var dayIncome float64
		database.DB.Model(&model.ParkingRecord{}).
			Where("status = 1 AND exit_time >= ? AND exit_time < ?", dayStart, dayEnd).
			Select("COALESCE(SUM(total_amount), 0)").
			Scan(&dayIncome)

		resp.ChartData = append(resp.ChartData, dayIncome)
		resp.ChartDate = append(resp.ChartDate, dayStart.Format("01-02")) // 格式化为 "10-24"
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
