package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email" gorm:"uniqueIndex"`
	Age       int    `json:"age" binding:"gte=0"`
	IsActive  bool   `json:"is_active"`
}
