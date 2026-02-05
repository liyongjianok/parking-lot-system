package controller

import (
	"net/http"
	"park-system/database"
	"park-system/model"

	"github.com/gin-gonic/gin"
)

// AddRule 添加/配置计费规则
func AddRule(c *gin.Context) {
	var rule model.FeeRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果新规则设为默认，先把其他规则的默认状态取消
	if rule.IsDefault {
		database.DB.Model(&model.FeeRule{}).Where("1=1").Update("is_default", false)
	}

	if err := database.DB.Create(&rule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "规则创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "规则配置成功", "data": rule})
}

// GetRules 获取规则列表
func GetRules(c *gin.Context) {
	var rules []model.FeeRule
	database.DB.Find(&rules)
	c.JSON(http.StatusOK, gin.H{"data": rules})
}
