package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `gorm:"not null;min:2" json:"name,omitempty"`
	Username string `gorm:"unique;not null;min:3" json:"username,omitempty"`
	Email    string `gorm:"unique;not null;min:5" json:"email,omitempty"`
	Password string `gorm:"not null;min:6" json:"password,omitempty"`
}
