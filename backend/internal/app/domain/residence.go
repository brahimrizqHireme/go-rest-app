package domain

import "time"

type Residence struct {
	ID          string    `json:"id" gorm:"type:char(36);primaryKey"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Destination string    `json:"destination" gorm:"type:varchar(255);not null"`
	Description string    `json:"description" gorm:"type:text"`
	Popularity  int       `json:"popularity" gorm:"default:0"`
	Price       int       `json:"price" gorm:"not null"`
	PromoPrice  *int      `json:"promo_price,omitempty"`
	Status      string    `json:"status" gorm:"type:varchar(50);default:'inactive'"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Accommodations []Accommodation `json:"accommodations" gorm:"foreignKey:ResidenceID;constraint:OnDelete:CASCADE"`
}
