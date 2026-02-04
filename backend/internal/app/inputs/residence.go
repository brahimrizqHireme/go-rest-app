package inputs

import (
	"net/http"

	"github.com/brahimrizqHireme/go-rest-api/internal/utils"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type CreateResidenceInput struct {
	Name        string `json:"name" validate:"required,min=3,max=100"`
	Destination string `json:"destination" validate:"required,min=2,max=100"`
	Description string `json:"description" validate:"max=500"`
	Popularity  int    `json:"popularity" validate:"gte=0"`
	Price       int    `json:"price" validate:"required,gt=0"`
	PromoPrice  *int   `json:"promo_price" validate:"omitempty,gt=0"`
}

func (i *CreateResidenceInput) Validate() error {
	return validate.Struct(i)
}

type UpdateResidenceInput struct {
	Name        *string `json:"name" validate:"omitempty,min=3,max=100"`
	Destination *string `json:"destination" validate:"omitempty,min=2,max=100"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	Popularity  *int    `json:"popularity" validate:"omitempty,gte=0"`
	Price       *int    `json:"price" validate:"omitempty,gt=0"`
	PromoPrice  *int    `json:"promo_price" validate:"omitempty,gt=0"`
	Status      *string `json:"status" validate:"omitempty,oneof=active inactive"`
}

func (i *UpdateResidenceInput) Validate() error {
	return validate.Struct(i)
}

type ResidenceFilters struct {
	Name        *string `json:"name,omitempty"`
	Destination *string `json:"destination,omitempty"`
	Description *string `json:"description,omitempty"`
	MinPrice    *int    `json:"min_price,omitempty"`
	MaxPrice    *int    `json:"max_price,omitempty"`
	Type        *string `json:"type,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type ListResidencesInput struct {
	utils.Pagination
	Filters   ResidenceFilters
	SortBy    string
	SortOrder string
}

func NewListResidencesInput(r *http.Request) *ListResidencesInput {
	filters := utils.ParseFilters(r)

	sortBy := "popularity"
	if sb := filters.GetString("sort_by"); sb != nil {
		switch *sb {
		case "popularity", "price", "stock":
			sortBy = *sb
		}
	}

	sortOrder := "desc"
	if so := filters.GetString("sort_order"); so != nil {
		switch *so {
		case "asc", "desc":
			sortOrder = *so
		}
	}

	return &ListResidencesInput{
		Pagination: utils.ParsePagination(r),
		SortBy:     sortBy,
		SortOrder:  sortOrder,
		Filters: ResidenceFilters{
			Name:        filters.GetString("name"),
			Destination: filters.GetString("destination"),
			Description: filters.GetString("description"),
			MinPrice:    filters.GetInt("min_price"),
			MaxPrice:    filters.GetInt("max_price"),
			Type:        filters.GetString("type"),
			Status:      filters.GetString("status"),
		},
	}
}
