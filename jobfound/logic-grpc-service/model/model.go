package model

import (
	"time"
)

// User 用户模型（对应数据库 users 表）
type User struct {
	ID         int64  `gorm:"primaryKey"`
	Username   string `gorm:"unique;not null"`
	Password   string `gorm:"not null"`
	Role       int8   `gorm:"default:2"` // 1=HR, 2=候选人
	Email      *string
	Phone      *string
	RealName   *string
	Education  *string
	School     *string
	Experience *string
	Skills     *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Job 岗位模型
type Job struct {
	ID           int64  `gorm:"primaryKey"`
	HrID         int64  `gorm:"not null"`
	Title        string `gorm:"not null"`
	Description  *string
	Requirements *string
	Location     *string
	SalaryMin    *int32
	SalaryMax    *int32
	Status       int8 `gorm:"default:1"` // 1=在招, 2=已下架
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Resume 简历模型
type Resume struct {
	ID         int64  `gorm:"primaryKey"`
	UserID     int64  `gorm:"not null"`
	FileName   string `gorm:"not null"`
	FilePath   string `gorm:"not null"`
	FileSize   *int32
	FileType   *string
	UploadedAt time.Time
}

// Delivery 投递记录模型
type Delivery struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64 `gorm:"not null"`
	JobID     int64 `gorm:"not null"`
	ResumeID  int64 `gorm:"not null"`
	Status    int8  `gorm:"default:1"` // 1=已投递,2=已查看,3=已邀请,4=已拒绝
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AIConversation AI对话历史模型
type AIConversation struct {
	ID        int64  `gorm:"primaryKey"`
	HrID      int64  `gorm:"not null"`
	Role      string `gorm:"not null"` // user/assistant
	Content   string `gorm:"not null"`
	CreatedAt time.Time
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

func (Job) TableName() string {
	return "jobs"
}

func (Resume) TableName() string {
	return "resumes"
}

func (Delivery) TableName() string {
	return "deliveries"
}

func (AIConversation) TableName() string {
	return "ai_conversations"
}
