package responses

import (
	"time"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
)

type AccommodationData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type PhotoData struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type ResidenceData struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Destination string `json:"destination"`
}

type AccommodationListItem struct {
	ID          string    `json:"id"`
	ResidenceID string    `json:"residence_id"`
	Type        string    `json:"type"`
	Name        string    `json:"name"`
	Stock       int       `json:"stock"`
	MaxCapacity int       `json:"max_capacity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Rooms           *int  `json:"rooms,omitempty"`
	Bathrooms       *int  `json:"bathrooms,omitempty"`
	Beds            *int  `json:"beds,omitempty"`
	Surface         *int  `json:"surface,omitempty"`
	HasWifi         *bool `json:"has_wifi,omitempty"`
	HasParking      *bool `json:"has_parking,omitempty"`
	HasPool         *bool `json:"has_pool,omitempty"`
	PetFriendly     *bool `json:"pet_friendly,omitempty"`
	HasMountainView *bool `json:"has_mountain_view,omitempty"`

	Photos []PhotoData `json:"photos"`
}

type AccommodationDetail struct {
	ID          string    `json:"id"`
	ResidenceID string    `json:"residence_id"`
	Type        string    `json:"type"`
	Name        string    `json:"name"`
	Stock       int       `json:"stock"`
	MaxCapacity int       `json:"max_capacity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Rooms           *int  `json:"rooms,omitempty"`
	Bathrooms       *int  `json:"bathrooms,omitempty"`
	Beds            *int  `json:"beds,omitempty"`
	Surface         *int  `json:"surface,omitempty"`
	HasWifi         *bool `json:"has_wifi,omitempty"`
	HasParking      *bool `json:"has_parking,omitempty"`
	HasPool         *bool `json:"has_pool,omitempty"`
	PetFriendly     *bool `json:"pet_friendly,omitempty"`
	HasMountainView *bool `json:"has_mountain_view,omitempty"`

	Options domain.AccommodationOptions `json:"options"`

	Residence *ResidenceData `json:"residence,omitempty"`
	Photos    []PhotoData    `json:"photos"`
}

func NewPhotoData(p domain.Photo) PhotoData {
	return PhotoData{
		ID:  p.ID,
		URL: p.URL,
	}
}

func NewPhotoDataList(photos []domain.Photo) []PhotoData {
	result := make([]PhotoData, len(photos))
	for i, p := range photos {
		result[i] = NewPhotoData(p)
	}
	return result
}

func NewResidenceData(r *domain.Residence) *ResidenceData {
	if r == nil {
		return nil
	}
	return &ResidenceData{
		ID:          r.ID,
		Name:        r.Name,
		Destination: r.Destination,
	}
}

func NewAccommodationListItem(a domain.Accommodation) AccommodationListItem {
	return AccommodationListItem{
		ID:              a.ID,
		ResidenceID:     a.ResidenceID,
		Type:            a.Type,
		Name:            a.Name,
		Stock:           a.Stock,
		MaxCapacity:     a.MaxCapacity,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
		Rooms:           a.Rooms,
		Bathrooms:       a.Bathrooms,
		Beds:            a.Beds,
		Surface:         a.Surface,
		HasWifi:         a.HasWifi,
		HasParking:      a.HasParking,
		HasPool:         a.HasPool,
		PetFriendly:     a.PetFriendly,
		HasMountainView: a.HasMountainView,
		Photos:          NewPhotoDataList(a.Photos),
	}
}

func NewAccommodationList(accommodations []domain.Accommodation) []AccommodationListItem {
	result := make([]AccommodationListItem, len(accommodations))
	for i, a := range accommodations {
		result[i] = NewAccommodationListItem(a)
	}
	return result
}

func NewAccommodationDetail(a domain.Accommodation) AccommodationDetail {
	return AccommodationDetail{
		ID:              a.ID,
		ResidenceID:     a.ResidenceID,
		Type:            a.Type,
		Name:            a.Name,
		Stock:           a.Stock,
		MaxCapacity:     a.MaxCapacity,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
		Rooms:           a.Rooms,
		Bathrooms:       a.Bathrooms,
		Beds:            a.Beds,
		Surface:         a.Surface,
		HasWifi:         a.HasWifi,
		HasParking:      a.HasParking,
		HasPool:         a.HasPool,
		PetFriendly:     a.PetFriendly,
		HasMountainView: a.HasMountainView,
		Options:         a.Options,
		Residence:       NewResidenceData(a.Residence),
		Photos:          NewPhotoDataList(a.Photos),
	}
}
