package model

import (
	"time"

	"gorm.io/gorm"
)

// ParkingRecord 车辆进出记录
type ParkingRecord struct {
	// 1. 自定义 ID 和基础字段的 JSON 标签
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // 不返回删除时间

	// 2. 为业务字段添加 json 标签
	PlateNumber string `gorm:"type:varchar(20);index;not null;comment:车牌号" json:"plate_number"`

	// 入场信息
	EntryTime time.Time `gorm:"not null;comment:入场时间" json:"entry_time"`
	EntryGate string    `gorm:"type:varchar(64);comment:入场通道" json:"entry_gate"`

	// 出场信息
	ExitTime *time.Time `gorm:"comment:出场时间" json:"exit_time"`
	ExitGate string     `gorm:"type:varchar(64);comment:出场通道" json:"exit_gate"`

	// 状态与计费
	Status      int     `gorm:"type:tinyint;default:0;comment:状态:0在场,1已出场" json:"status"`
	TotalAmount float64 `gorm:"type:decimal(10,2);default:0.00;comment:预估费用" json:"total_amount"`
}
