package inputs

import (
	"net/http"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/brahimrizqHireme/go-rest-api/internal/utils"
)

type CreateAccommodationInput struct {
	Type        string   `json:"type" validate:"required,oneof=cottage special"`
	Name        string   `json:"name" validate:"required,min=3,max=255"`
	Stock       int      `json:"stock" validate:"gte=0"`
	MaxCapacity int      `json:"max_capacity" validate:"required,gt=0"`
	Photos      []string `json:"photos" validate:"required,min=1,dive,url"`

	Rooms           *int  `json:"rooms" validate:"omitempty,gte=0"`
	Bathrooms       *int  `json:"bathrooms" validate:"omitempty,gte=0"`
	Beds            *int  `json:"beds" validate:"omitempty,gte=0"`
	Surface         *int  `json:"surface" validate:"required,gte=0"`
	HasWifi         *bool `json:"has_wifi"`
	HasParking      *bool `json:"has_parking"`
	HasPool         *bool `json:"has_pool"`
	PetFriendly     *bool `json:"pet_friendly"`
	HasMountainView *bool `json:"has_mountain_view"`

	Options *AccommodationOptionsInput `json:"options" validate:"omitempty"`
}

type AccommodationOptionsInput struct {
	HasKitchen     *bool `json:"has_kitchen"`
	HasDishwasher  *bool `json:"has_dishwasher"`
	HasOven        *bool `json:"has_oven"`
	HasCoffeeMaker *bool `json:"has_coffee_maker"`

	HasTV          *bool `json:"has_tv"`
	HasMontainView *bool `json:"has_montain_view"`

	HasHeating *bool `json:"has_heating"`
	HasBalcony *bool `json:"has_balcony"`
	HasGarden  *bool `json:"has_garden"`

	HasBreakfast *bool `json:"has_breakfast"`

	CheckInTime  *string `json:"check_in_time" validate:"omitempty,datetime=15:04"`
	CheckOutTime *string `json:"check_out_time" validate:"omitempty,datetime=15:04"`
	HouseRules   *string `json:"house_rules" validate:"omitempty,max=1000"`
}

func (i *CreateAccommodationInput) Validate() error {
	return validate.Struct(i)
}

func (i *CreateAccommodationInput) ToDomain(residenceID string) *domain.Accommodation {
	accommodation := &domain.Accommodation{
		ResidenceID:     residenceID,
		Type:            i.Type,
		Name:            i.Name,
		Stock:           i.Stock,
		MaxCapacity:     i.MaxCapacity,
		Rooms:           i.Rooms,
		Bathrooms:       i.Bathrooms,
		Beds:            i.Beds,
		Surface:         i.Surface,
		HasWifi:         i.HasWifi,
		HasParking:      i.HasParking,
		HasPool:         i.HasPool,
		PetFriendly:     i.PetFriendly,
		HasMountainView: i.HasMountainView,
	}

	for _, url := range i.Photos {
		accommodation.Photos = append(accommodation.Photos, domain.Photo{
			URL: url,
		})
	}

	if i.Options != nil {
		accommodation.Options = domain.AccommodationOptions{
			HasKitchen:     i.Options.HasKitchen,
			HasDishwasher:  i.Options.HasDishwasher,
			HasOven:        i.Options.HasOven,
			HasCoffeeMaker: i.Options.HasCoffeeMaker,
			HasTV:          i.Options.HasTV,
			HasMontainView: i.Options.HasMontainView,
			HasHeating:     i.Options.HasHeating,
			HasBalcony:     i.Options.HasBalcony,
			HasGarden:      i.Options.HasGarden,
			HasBreakfast:   i.Options.HasBreakfast,
			CheckInTime:    i.Options.CheckInTime,
			CheckOutTime:   i.Options.CheckOutTime,
			HouseRules:     i.Options.HouseRules,
		}
	}

	return accommodation
}

type UpdateAccommodationInput struct {
	Type        *string `json:"type" validate:"omitempty,oneof=cottage special"`
	Name        *string `json:"name" validate:"omitempty,min=3,max=255"`
	Stock       *int    `json:"stock" validate:"omitempty,gte=0"`
	MaxCapacity *int    `json:"max_capacity" validate:"omitempty,gt=0"`

	Rooms           *int  `json:"rooms" validate:"omitempty,gte=0"`
	Bathrooms       *int  `json:"bathrooms" validate:"omitempty,gte=0"`
	Beds            *int  `json:"beds" validate:"omitempty,gte=0"`
	Surface         *int  `json:"surface" validate:"omitempty,gte=0"`
	HasWifi         *bool `json:"has_wifi"`
	HasParking      *bool `json:"has_parking"`
	HasPool         *bool `json:"has_pool"`
	PetFriendly     *bool `json:"pet_friendly"`
	HasMountainView *bool `json:"has_mountain_view"`

	Options *AccommodationOptionsInput `json:"options" validate:"omitempty"`
}

func (i *UpdateAccommodationInput) Validate() error {
	return validate.Struct(i)
}

type AccommodationFilters struct {
	Type            *string `json:"type,omitempty"`
	MinRooms        *int    `json:"min_rooms,omitempty"`
	MaxRooms        *int    `json:"max_rooms,omitempty"`
	MinBeds         *int    `json:"min_beds,omitempty"`
	MaxBeds         *int    `json:"max_beds,omitempty"`
	MinCapacity     *int    `json:"min_capacity,omitempty"`
	MaxCapacity     *int    `json:"max_capacity,omitempty"`
	MinSurface      *int    `json:"min_surface,omitempty"`
	MaxSurface      *int    `json:"max_surface,omitempty"`
	HasWifi         *bool   `json:"has_wifi,omitempty"`
	HasParking      *bool   `json:"has_parking,omitempty"`
	HasPool         *bool   `json:"has_pool,omitempty"`
	PetFriendly     *bool   `json:"pet_friendly,omitempty"`
	HasMountainView *bool   `json:"has_mountain_view,omitempty"`
}

type ListAccommodationsInput struct {
	utils.Pagination
	Filters AccommodationFilters
}

func NewListAccommodationsInput(r *http.Request) *ListAccommodationsInput {
	filters := utils.ParseFilters(r)

	return &ListAccommodationsInput{
		Pagination: utils.ParsePagination(r),
		Filters: AccommodationFilters{
			Type:            filters.GetString("type"),
			MinRooms:        filters.GetInt("min_rooms"),
			MaxRooms:        filters.GetInt("max_rooms"),
			MinBeds:         filters.GetInt("min_beds"),
			MaxBeds:         filters.GetInt("max_beds"),
			MinCapacity:     filters.GetInt("min_capacity"),
			MaxCapacity:     filters.GetInt("max_capacity"),
			MinSurface:      filters.GetInt("min_surface"),
			MaxSurface:      filters.GetInt("max_surface"),
			HasWifi:         filters.GetBool("has_wifi"),
			HasParking:      filters.GetBool("has_parking"),
			HasPool:         filters.GetBool("has_pool"),
			PetFriendly:     filters.GetBool("pet_friendly"),
			HasMountainView: filters.GetBool("has_mountain_view"),
		},
	}
}
