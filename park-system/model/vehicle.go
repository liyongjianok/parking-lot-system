package model

import (
	"time"

	"gorm.io/gorm"
)

// VehicleType 枚举
const (
	VehicleTypeTemp    = 1 // 临时车
	VehicleTypeMonthly = 2 // 月租车
	VehicleTypeWhite   = 3 // 白名单(免费)
	VehicleTypeBlack   = 4 // 黑名单(禁入)
)

// RegisteredVehicle 对应数据库 registered_vehicles 表
type RegisteredVehicle struct {
	// 1. 显式定义 ID 和基础字段，确保 JSON 返回小写
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 2. 核心字段
	PlateNumber string `gorm:"type:varchar(20);uniqueIndex;not null;comment:车牌号" json:"plate_number"`
	OwnerName   string `gorm:"type:varchar(64);comment:车主姓名" json:"owner_name"`
	OwnerPhone  string `gorm:"type:varchar(20);comment:联系方式" json:"owner_phone"`

	// 3. 业务字段
	Category    int   `gorm:"type:tinyint;default:1;comment:类别:1临时,2月租,3白名单,4黑名单" json:"category"`
	FixedSpotID *uint `gorm:"comment:绑定的固定车位ID" json:"fixed_spot_id"`

	// 4. 有效期 (针对月租车)
	StartDate *time.Time `gorm:"type:date;comment:有效期开始" json:"start_date"`
	EndDate   *time.Time `gorm:"type:date;comment:有效期结束" json:"end_date"`

	Remark string `gorm:"type:varchar(255);comment:备注" json:"remark"`
}
