package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(dns string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dns), &gorm.Config{
		TranslateError: true,
	})
}
