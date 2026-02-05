package controller

import (
	"net/http"
	"park-system/database"
	"park-system/model"
	"park-system/utils"

	"github.com/gin-gonic/gin"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}

	var user model.SysUser
	// 简单明文比对 (生产环境建议用 bcrypt 加密)
	err := database.DB.Where("username = ? AND password = ?", req.Username, req.Password).First(&user).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		return
	}

	// 生成 Token
	token, _ := utils.GenerateToken(user.Username)

	c.JSON(http.StatusOK, gin.H{
		"message":  "登录成功",
		"token":    token,
		"username": user.Username,
	})
}
