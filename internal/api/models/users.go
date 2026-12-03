package models

import (
	_ "ariga.io/atlas-provider-gorm/gormschema"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `gorm:"not null;check:char_length(name) >= 2" json:"name"`
	Username string `gorm:"not null;uniqueIndex:idx_users_username,where:deleted_at IS NULL;check:char_length(username) >= 3" json:"username"`
	Email    string `gorm:"not null;uniqueIndex:idx_users_email,where:deleted_at IS NULL" json:"email"`
	Password string `gorm:"not null" json:"-"`
}
