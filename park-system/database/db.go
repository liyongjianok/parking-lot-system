package database

import (
	"fmt"
	"log"
	"park-system/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var dsn = "root:root123456@tcp(127.0.0.1:3306)/park_system?charset=utf8mb4&parseTime=True&loc=Local"
var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("数据库连接失败: ", err)
	}

	fmt.Println("数据库连接成功")

	// 核心：自动迁移功能
	// 这里将 Struct 映射为数据库表，如果表不存在会自动创建，字段变动会自动修改
	err = DB.AutoMigrate(&model.RegisteredVehicle{}, &model.ParkingRecord{}, &model.FeeRule{}, &model.SysUser{})
	if err != nil {
		log.Fatal("数据表迁移失败: ", err)
	}
	fmt.Println("数据表迁移完成")
}
