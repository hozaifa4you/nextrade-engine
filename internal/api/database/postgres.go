package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgres(dns string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dns), &gorm.Config{
		Logger:         logger.Default,
		TranslateError: true,
	})
}
