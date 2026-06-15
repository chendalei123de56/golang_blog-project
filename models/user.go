package models

// User 用户模型
type User struct {
	ID       uint   `gorm:"primarykey" json:"id"`
	Username string `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Password string `gorm:"type:varchar(255);not null" json:"-"`
	Email    string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
}

// TableName 自定义表名
func (User) TableName() string {
	return "users"
}
