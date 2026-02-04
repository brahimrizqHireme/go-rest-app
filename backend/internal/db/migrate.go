package db

import (
	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Residence{},
		&domain.Accommodation{},
		&domain.Photo{},
	)
}
