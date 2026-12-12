package config

import (
	"github.com/abed/blog/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func (cfg Config) ConnectDB() *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DSN))
	if err != nil {
		panic("Error in connecting to the DB")
	}
	db.AutoMigrate(&models.Category{}, &models.Blog{})
	return db
}
