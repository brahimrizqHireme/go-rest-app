package responses

import (
	"time"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
)

type ResidenceListItem struct {
	ID             string              `json:"id"`
	Name           string              `json:"name"`
	Destination    string              `json:"destination"`
	Description    string              `json:"description"`
	Popularity     int                 `json:"popularity"`
	Price          int                 `json:"price"`
	PromoPrice     *int                `json:"promo_price,omitempty"`
	Status         string              `json:"status"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
	Accommodations []AccommodationData `json:"accommodations"`
}

func NewResidenceListItem(r domain.Residence) ResidenceListItem {
	accommodations := make([]AccommodationData, len(r.Accommodations))
	for i, a := range r.Accommodations {
		accommodations[i] = AccommodationData{
			ID:   a.ID,
			Name: a.Name,
			Type: a.Type,
		}
	}

	return ResidenceListItem{
		ID:             r.ID,
		Name:           r.Name,
		Destination:    r.Destination,
		Description:    r.Description,
		Popularity:     r.Popularity,
		Price:          r.Price,
		PromoPrice:     r.PromoPrice,
		Status:         r.Status,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
		Accommodations: accommodations,
	}
}

func NewResidenceList(residences []domain.Residence) []ResidenceListItem {
	result := make([]ResidenceListItem, len(residences))
	for i, r := range residences {
		result[i] = NewResidenceListItem(r)
	}
	return result
}

type ResidenceDetail struct {
	ID             string                  `json:"id"`
	Name           string                  `json:"name"`
	Destination    string                  `json:"destination"`
	Description    string                  `json:"description"`
	Popularity     int                     `json:"popularity"`
	Price          int                     `json:"price"`
	PromoPrice     *int                    `json:"promo_price,omitempty"`
	Status         string                  `json:"status"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
	Accommodations []AccommodationListItem `json:"accommodations"`
}

func NewResidenceDetail(r domain.Residence) ResidenceDetail {
	accommodations := make([]AccommodationListItem, len(r.Accommodations))
	for i, a := range r.Accommodations {
		accommodations[i] = NewAccommodationListItem(a)
	}

	return ResidenceDetail{
		ID:             r.ID,
		Name:           r.Name,
		Destination:    r.Destination,
		Description:    r.Description,
		Popularity:     r.Popularity,
		Price:          r.Price,
		PromoPrice:     r.PromoPrice,
		Status:         r.Status,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
		Accommodations: accommodations,
	}
}
