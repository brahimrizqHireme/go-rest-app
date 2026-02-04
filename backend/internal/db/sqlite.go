package db

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type SQLiteConfig struct {
	DSN      string
	LogLevel logger.LogLevel
}

func DefaultTestConfig() SQLiteConfig {
	return SQLiteConfig{
		DSN:      ":memory:",
		LogLevel: logger.Silent,
	}
}

func OpenSQLite(config SQLiteConfig) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(config.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(config.LogLevel),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func OpenTestDB() (*gorm.DB, error) {
	db, err := OpenSQLite(DefaultTestConfig())
	if err != nil {
		return nil, err
	}

	db.Exec("PRAGMA foreign_keys = ON")

	if err := Migrate(db); err != nil {
		return nil, err
	}

	return db, nil
}

func CleanTestDB(db *gorm.DB) error {
	db.Exec("PRAGMA foreign_keys = OFF")
	defer db.Exec("PRAGMA foreign_keys = ON")

	if err := db.Exec("DELETE FROM photos").Error; err != nil {
		return err
	}
	if err := db.Exec("DELETE FROM accommodations").Error; err != nil {
		return err
	}
	if err := db.Exec("DELETE FROM residences").Error; err != nil {
		return err
	}

	return nil
}

func CloseDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
