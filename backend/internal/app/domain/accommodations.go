package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type Accommodation struct {
	ID          string    `json:"id" gorm:"type:char(36);primaryKey"`
	ResidenceID string    `json:"residence_id" gorm:"type:char(36);not null;index"`
	Type        string    `json:"type" gorm:"type:varchar(50);not null"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Stock       int       `json:"stock" gorm:"default:0"`
	MaxCapacity int       `json:"max_capacity" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Rooms           *int  `json:"rooms" gorm:"index"`
	Bathrooms       *int  `json:"bathrooms" gorm:"index"`
	Beds            *int  `json:"beds" gorm:"index"`
	Surface         *int  `json:"surface" gorm:"index"`
	HasWifi         *bool `json:"has_wifi" gorm:"index"`
	HasParking      *bool `json:"has_parking" gorm:"index"`
	HasPool         *bool `json:"has_pool" gorm:"index"`
	PetFriendly     *bool `json:"pet_friendly" gorm:"index"`
	HasMountainView *bool `json:"has_mountain_view" gorm:"index"`

	Options AccommodationOptions `json:"options" gorm:"type:json"`

	Residence *Residence `json:"residence,omitempty" gorm:"foreignKey:ResidenceID"`
	Photos    []Photo    `json:"photos" gorm:"foreignKey:AccommodationID;constraint:OnDelete:CASCADE"`
}

type AccommodationOptions struct {
	HasKitchen     *bool `json:"has_kitchen,omitempty"`
	HasDishwasher  *bool `json:"has_dishwasher,omitempty"`
	HasOven        *bool `json:"has_oven,omitempty"`
	HasCoffeeMaker *bool `json:"has_coffee_maker,omitempty"`

	HasTV          *bool `json:"has_tv,omitempty"`
	HasMontainView *bool `json:"has_montain_view,omitempty"`

	HasHeating *bool `json:"has_heating,omitempty"`
	HasBalcony *bool `json:"has_balcony,omitempty"`
	HasGarden  *bool `json:"has_garden,omitempty"`

	HasBreakfast *bool `json:"has_breakfast,omitempty"`

	CheckInTime  *string `json:"check_in_time,omitempty"`
	CheckOutTime *string `json:"check_out_time,omitempty"`
	HouseRules   *string `json:"house_rules,omitempty"`
}

func (o *AccommodationOptions) Scan(value any) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, o)
}

func (o AccommodationOptions) Value() (driver.Value, error) {
	return json.Marshal(o)
}
