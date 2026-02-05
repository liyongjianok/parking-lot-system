package controller

import (
	"math"
	"net/http"
	"park-system/database"
	"park-system/model"
	"park-system/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// EntryReq 入场请求参数
type EntryReq struct {
	PlateNumber string `json:"plate_number" binding:"required"`
	GateID      string `json:"gate_id" binding:"required"`
}

// ExitReq 出场请求参数
type ExitReq struct {
	PlateNumber string `json:"plate_number" binding:"required"`
	GateID      string `json:"gate_id" binding:"required"`
}

// VehicleEntry 车辆入场逻辑 (这部分逻辑没问题，保持原样)
func VehicleEntry(c *gin.Context) {
	var req EntryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 1. 检查车辆是否已在场 (防止重复入场)
	var count int64
	database.DB.Model(&model.ParkingRecord{}).
		Where("plate_number = ? AND status = 0", req.PlateNumber).
		Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "该车辆已在场，请勿重复入场"})
		return
	}

	// 2. 查询车辆档案 (判断身份)
	var vehicle model.RegisteredVehicle
	// 这里使用 Find 而不是 First，因为如果是临时车可能查不到记录，不能算报错
	result := database.DB.Where("plate_number = ?", req.PlateNumber).Find(&vehicle)

	vehicleType := "临时车"
	allowEntry := true
	denyReason := ""

	if result.RowsAffected > 0 {
		// 档案存在
		if vehicle.Category == model.VehicleTypeBlack {
			allowEntry = false
			denyReason = "黑名单车辆禁止入内"
		} else if vehicle.Category == model.VehicleTypeMonthly {
			// 检查月租是否过期
			now := time.Now()
			if vehicle.EndDate != nil && vehicle.EndDate.Before(now) {
				vehicleType = "月租车(已过期)"
				// 过期逻辑：视作临时车处理，允许入场但需要收费
			} else {
				vehicleType = "月租车"
			}
		} else if vehicle.Category == model.VehicleTypeWhite {
			vehicleType = "白名单(免费)"
		}
	}

	if !allowEntry {
		c.JSON(http.StatusForbidden, gin.H{"error": denyReason})
		return
	}

	// 3. 创建入场记录
	record := model.ParkingRecord{
		PlateNumber: req.PlateNumber,
		EntryTime:   time.Now(),
		EntryGate:   req.GateID,
		Status:      0, // 在场
	}

	if err := database.DB.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "入场记录保存失败"})
		return
	}

	// 4. 返回结果 (告诉硬件是否抬杆)
	c.JSON(http.StatusOK, gin.H{
		"message":      "欢迎光临",
		"lift_gate":    true, // 指令：抬杆
		"vehicle_type": vehicleType,
		"entry_time":   record.EntryTime,
	})
}

// VehicleExit 车辆出场逻辑 (已修复冲突)
func VehicleExit(c *gin.Context) {
	var req ExitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 1. 查找在场记录
	var record model.ParkingRecord
	err := database.DB.Where("plate_number = ? AND status = 0", req.PlateNumber).
		First(&record).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到入场记录或车辆已出场"})
		return
	}

	// 2. 准备基础数据
	exitTime := time.Now()
	// 计算时长(用于前端展示)
	duration := exitTime.Sub(record.EntryTime)
	minutes := int(math.Ceil(duration.Minutes()))

	// 3. 查询车辆档案 (只查一次)
	var vehicle model.RegisteredVehicle
	database.DB.Where("plate_number = ?", req.PlateNumber).Find(&vehicle)

	// 4. 核心计费逻辑
	var finalFee float64 = 0.0
	var ruleName string = "临时车计费"

	isVip := false

	// 判断 VIP / 免费身份
	if vehicle.ID > 0 {
		if vehicle.Category == model.VehicleTypeWhite {
			isVip = true
			ruleName = "白名单免费"
		} else if vehicle.Category == model.VehicleTypeMonthly {
			if vehicle.EndDate != nil && vehicle.EndDate.After(exitTime) {
				isVip = true
				ruleName = "月租车有效期内"
			}
		}
	}

	// 只有非 VIP 车辆才调用 Service 计算费用
	if !isVip {
		var calcErr error
		// 调用 Service 计算费用
		finalFee, ruleName, calcErr = service.CalculateFee(record.EntryTime, exitTime)
		if calcErr != nil {
			// 容错处理：如果算费出错，暂定为0人工处理
			finalFee = 0
			ruleName = "计费异常(系统默认免费)"
		}
	} else {
		// VIP 费用强制为 0
		finalFee = 0
	}

	// 5. 判断结果
	if finalFee > 0 {
		// 需要缴费，不更新数据库状态，直接返回订单信息
		c.JSON(http.StatusOK, gin.H{
			"message":      "请缴费",
			"lift_gate":    false, // 不抬杆
			"need_pay":     true,
			"amount":       finalFee,
			"duration_min": minutes,
			"rule_name":    ruleName, // 告诉用户是按什么标准算的
			"entry_time":   record.EntryTime,
		})
		return
	}

	// 6. 费用为0 (VIP 或 免费期内)，直接放行并更新数据库
	record.ExitTime = &exitTime
	record.ExitGate = req.GateID
	record.Status = 1 // 标记为已出场
	record.TotalAmount = 0
	database.DB.Save(&record)

	c.JSON(http.StatusOK, gin.H{
		"message":      "一路顺风",
		"lift_gate":    true,
		"rule_name":    ruleName,
		"amount":       0,
		"duration_min": minutes,
	})
}

// GetRecordList 获取进出记录列表
func GetRecordList(c *gin.Context) {
	var records []model.ParkingRecord

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	offset := (page - 1) * pageSize

	query := database.DB.Model(&model.ParkingRecord{})

	if plate := c.Query("plate_number"); plate != "" {
		query = query.Where("plate_number LIKE ?", "%"+plate+"%")
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	// --- 修改这里：Order("id desc") ---
	// 以前是 entry_time desc，现在改成 ID 倒序，这样最新的记录（ID最大的）就在最上面
	query.Limit(pageSize).Offset(offset).Order("id desc").Find(&records)

	c.JSON(http.StatusOK, gin.H{
		"data":      records,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// PayExit 模拟支付完成并强制出场
func PayExit(c *gin.Context) {
	var req ExitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 1. 查找在场记录
	var record model.ParkingRecord
	err := database.DB.Where("plate_number = ? AND status = 0", req.PlateNumber).
		First(&record).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到在场记录"})
		return
	}

	// 2. 准备出场时间
	exitTime := time.Now()

	// 3. --- 新增：重新计算费用并保存 ---
	// 为了确保数据准确，我们需要在“支付”这一刻再次计算金额存入数据库
	var vehicle model.RegisteredVehicle
	database.DB.Where("plate_number = ?", req.PlateNumber).Find(&vehicle)

	var finalFee float64 = 0.0
	isVip := false

	// 判断 VIP
	if vehicle.ID > 0 {
		if vehicle.Category == model.VehicleTypeWhite {
			isVip = true
		} else if vehicle.Category == model.VehicleTypeMonthly {
			if vehicle.EndDate != nil && vehicle.EndDate.After(exitTime) {
				isVip = true
			}
		}
	}

	// 计算费用
	if !isVip {
		// 这里再次调用算费服务，确保入库的金额是准确的
		fee, _, _ := service.CalculateFee(record.EntryTime, exitTime)
		finalFee = fee
	}
	// --------------------------------

	// 4. 更新数据库
	record.ExitTime = &exitTime
	record.ExitGate = req.GateID
	record.Status = 1
	record.TotalAmount = finalFee // <--- 这里把钱存进去了！

	database.DB.Save(&record)

	c.JSON(http.StatusOK, gin.H{"message": "支付成功，已抬杆"})
}
