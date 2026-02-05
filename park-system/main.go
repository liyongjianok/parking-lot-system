package main

import (
	"park-system/controller"
	"park-system/database"
	"park-system/middleware" // 引入中间件包

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		// 1. 公开路由 (不需要登录就能访问)
		api.POST("/login", controller.Login)

		// 2. 受保护路由 (需要 JWT 中间件)
		protected := api.Group("/")
		protected.Use(middleware.JWTAuth()) // 挂载安检门
		{
			// 车辆路由
			protected.POST("/vehicles", controller.CreateVehicle)
			protected.GET("/vehicles", controller.GetVehicleList)
			protected.PUT("/vehicles/:id", controller.UpdateVehicle)
			protected.DELETE("/vehicles/:id", controller.DeleteVehicle)

			// 停车路由
			parking := protected.Group("/parking")
			{
				parking.POST("/entry", controller.VehicleEntry)
				parking.POST("/exit", controller.VehicleExit)
				parking.GET("/records", controller.GetRecordList)
				parking.POST("/pay", controller.PayExit)
			}

			// 规则路由
			protected.POST("/rules", controller.AddRule)
			protected.GET("/rules", controller.GetRules)

			// 统计路由
			protected.GET("/statistics", controller.GetStatistics)
		}
	}

	r.Run(":8080")
}
