package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	Username string  `json:"username" gorm:"unique;not null"`
	Password string  `json:"password" gorm:"not null"`
	Email    string  `json:"email" gorm:"size:255"`
	Role     string  `json:"role" gorm:"default:user"`
	Habits   []Habit `json:"habits,omitempty" gorm:"foreignKey:UserID"`
}
