package users

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	Name string `gorm:"type:varchar(150);not null" json:"name"`

	Email string `gorm:"type:varchar(255);unique;not null" json:"email"`

	Username string `gorm:"type:varchar(50);unique;not null" json:"username"`

	PasswordHash string `gorm:"column:password_hash;not null" json:"-"`

	Role string `gorm:"type:varchar(30);default:USER;not null" json:"role"`

	IsActive bool `gorm:"default:true;not null" json:"is_active"`

	LastLoginAt *time.Time `json:"last_login_at"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
