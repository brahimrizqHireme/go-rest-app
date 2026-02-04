package domain

import "time"

type Photo struct {
	ID              string    `json:"id" gorm:"type:char(36);primaryKey"`
	AccommodationID string    `json:"-" gorm:"type:char(36);not null;index"`
	URL             string    `json:"url" gorm:"type:text;not null"`
	CreatedAt       time.Time `json:"created_at"`

	Accommodation *Accommodation `json:"-" gorm:"foreignKey:AccommodationID"`
}
