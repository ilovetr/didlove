package repository

import (
	"fmt"

	"didlove-backend/internal/config"
	"didlove-backend/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.DBName, cfg.Port, cfg.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.User{},
		&model.AppLock{},
		&model.SexRecord{},
		&model.MasturbationRecord{},
		&model.Partner{},
		&model.Subscription{},
		&model.SubscriptionPlan{},
		&model.Order{},
		&model.RiskReport{},
		&model.RiskNotification{},
		&model.AdminUser{},
		&model.AdminRole{},
		&model.AuditLog{},
		&model.GuidePage{},
		&model.SocialApp{},
	); err != nil {
		return nil, err
	}

	return db, nil
}

func InitRedis(cfg config.RedisConfig) (*RedisClient, error) {
	// Redis初始化逻辑
	return &RedisClient{}, nil
}

type RedisClient struct {
	// redis.Client
}
