package entity

import (
	"gorm.io/gorm"
	"time"
)

// Memo 备忘录实体，对应数据库 memos 表
// gorm.Model 内嵌了 ID, CreatedAt, UpdatedAt, DeletedAt 字段
type Memo struct {
	gorm.Model
	Title   string `gorm:"type:varchar(255);not null" json:"title"`
	Content string `gorm:"type:text;not null" json:"content"`
	StartTime *time.Time `gorm:"type:datetime" json:"start_time"`
	EndTime   *time.Time `gorm:"type:datetime" json:"end_time"`
	Status  string    `gorm:"type:varchar(50);not null;default:'pending'" json:"status"` // pending, approved
	UserID  uint   `gorm:"index;not null" json:"user_id"`                 // 关联用户
}
