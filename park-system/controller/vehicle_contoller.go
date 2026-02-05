package controller

import (
	"net/http"
	"park-system/database"
	"park-system/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateVehicle 注册车辆
func CreateVehicle(c *gin.Context) {
	var vehicle model.RegisteredVehicle
	// 绑定 JSON 数据
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 写入数据库
	result := database.DB.Create(&vehicle)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "车辆注册失败，车牌可能已存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "注册成功", "data": vehicle})
}

// GetVehicleList 获取车辆列表 (支持分页和车牌搜索)
func GetVehicleList(c *gin.Context) {
	var vehicles []model.RegisteredVehicle

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	offset := (page - 1) * pageSize

	// 构建查询
	query := database.DB.Model(&model.RegisteredVehicle{})

	// 模糊搜索车牌
	if plate := c.Query("plate_number"); plate != "" {
		query = query.Where("plate_number LIKE ?", "%"+plate+"%")
	}

	// 筛选类型 (例如只查月租车 category=2)
	if cat := c.Query("category"); cat != "" {
		query = query.Where("category = ?", cat)
	}

	var total int64
	query.Count(&total) // 统计总数

	// 执行查询
	query.Limit(pageSize).Offset(offset).Order("id desc").Find(&vehicles)

	c.JSON(http.StatusOK, gin.H{
		"data":      vehicles,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// UpdateVehicle 更新车辆信息
func UpdateVehicle(c *gin.Context) {
	id := c.Param("id")
	var vehicle model.RegisteredVehicle

	// 先查询是否存在
	if err := database.DB.First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "车辆不存在"})
		return
	}

	var updateData model.RegisteredVehicle
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新指定字段
	database.DB.Model(&vehicle).Updates(updateData)
	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "data": vehicle})
}

// DeleteVehicle 删除/注销车辆 (软删除)
func DeleteVehicle(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&model.RegisteredVehicle{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "车辆已注销"})
}
