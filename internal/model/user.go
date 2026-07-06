package model

import "time"

// User 表示系统中的用户模型
// 当前版本开始接入 GORM，因此增加 gorm 标签
type User struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`      // 用户 ID，主键，自增
	Username  string    `json:"username" gorm:"size:64;not null;unique"` // 用户名，唯一
	Password  string    `json:"-" gorm:"size:128;not null"`              // 密码，不返回给前端
	Nickname  string    `json:"nickname" gorm:"size:64"`                 // 昵称
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`        // 创建时间
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`        // 更新时间
}

// TableName 指定数据库表名
// 如果不写，GORM 默认也会使用 users
// 这里显式写出来，方便你理解模型和表的对应关系
func (User) TableName() string {
	return "users"
}
