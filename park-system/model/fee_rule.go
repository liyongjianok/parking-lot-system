package model

import "gorm.io/gorm"

// FeeRule 计费规则
type FeeRule struct {
	gorm.Model

	Name      string `gorm:"type:varchar(64);not null;comment:规则名称"`
	IsDefault bool   `gorm:"default:false;comment:是否为默认规则"` // 简化逻辑：系统中应只有一个默认规则

	// 基础规则
	FreeTime int `gorm:"default:15;comment:免费时长(分钟)"`

	// 首段计费 (例如：前 60 分钟 5 元)
	BaseTime  int     `gorm:"default:60;comment:首段时长(分钟)"`
	BasePrice float64 `gorm:"type:decimal(10,2);default:5.00;comment:首段价格"`

	// 后续计费 (例如：之后每 30 分钟 2 元)
	UnitTime  int     `gorm:"default:60;comment:后续单位时长(分钟)"`
	UnitPrice float64 `gorm:"type:decimal(10,2);default:5.00;comment:后续单位价格"`

	// 封顶
	DailyCap float64 `gorm:"type:decimal(10,2);default:0.00;comment:24小时封顶金额(0为不封顶)"`
}
