package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	ID       int
	Name     string
	Email    string `gorm:"unique"`
	Password string

	createdAt time.Time
	updatedAt time.Time
}
