package database

import (
	"fmt"
	"log"
	"backend/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgres(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name, cfg.DB.SSLMode)
	lvl := logger.Silent
	if cfg.AppEnv == "development" { lvl = logger.Info }
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(lvl)})
	if err != nil { return nil, fmt.Errorf("open: %w", err) }
	sql, _ := db.DB()
	sql.SetMaxOpenConns(25)
	sql.SetMaxIdleConns(10)
	if err := sql.Ping(); err != nil { return nil, fmt.Errorf("ping: %w", err) }
	log.Println("postgres connected")
	return db, nil
}
