package v1

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/inputs"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/repository"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/responses"
	"github.com/brahimrizqHireme/go-rest-api/internal/utils"
	"gorm.io/gorm"
)

type AccommodationHandler struct {
	repo          repository.AccommodationRepositoryInterface
	residenceRepo repository.ResidenceRepositoryInterface
}

func NewAccommodationHandler(db *gorm.DB) *AccommodationHandler {
	return &AccommodationHandler{
		repo:          repository.NewAccommodationRepository(db),
		residenceRepo: repository.NewResidenceRepository(db),
	}
}

func (h *AccommodationHandler) checkResidenceExists(ctx context.Context, w http.ResponseWriter, residenceID string) bool {
	if _, err := h.residenceRepo.GetByID(ctx, residenceID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(w, "residence not found")
			return false
		}
		utils.InternalError(w, "failed to verify residence")
		return false
	}
	return true
}

func (h *AccommodationHandler) Create() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		residenceID := r.PathValue("residenceId")
		if residenceID == "" {
			utils.BadRequest(w, "residence_id is required")
			return
		}

		if !h.checkResidenceExists(r.Context(), w, residenceID) {
			return
		}

		var input inputs.CreateAccommodationInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			utils.BadRequest(w, "invalid body")
			return
		}

		if err := input.Validate(); err != nil {
			utils.WriteValidationError(w, err)
			return
		}

		accommodation := input.ToDomain(residenceID)

		if err := h.repo.Create(r.Context(), accommodation); err != nil {
			utils.InternalError(w, "failed to create accommodation")
			return
		}

		utils.Created(w, responses.NewAccommodationDetail(*accommodation))
	})
}

func (h *AccommodationHandler) GetByID() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		residenceID := r.PathValue("residenceId")
		id := r.PathValue("id")

		if residenceID == "" || id == "" {
			utils.BadRequest(w, "residence_id and id are required")
			return
		}

		if !h.checkResidenceExists(r.Context(), w, residenceID) {
			return
		}

		accommodation, err := h.repo.GetByID(r.Context(), residenceID, id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.NotFound(w, "accommodation not found")
				return
			}
			utils.InternalError(w, "failed to get accommodation")
			return
		}

		utils.Success(w, responses.NewAccommodationDetail(*accommodation))
	})
}

func (h *AccommodationHandler) List() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		residenceID := r.PathValue("residenceId")
		if residenceID == "" {
			utils.BadRequest(w, "residence_id is required")
			return
		}

		if !h.checkResidenceExists(r.Context(), w, residenceID) {
			return
		}

		input := inputs.NewListAccommodationsInput(r)

		accommodations, total, err := h.repo.List(r.Context(), residenceID, input)
		if err != nil {
			utils.InternalError(w, "failed to list accommodations")
			return
		}

		response := utils.NewPaginatedResponse(responses.NewAccommodationList(accommodations), input.Page, input.PerPage, total)
		utils.Success(w, response)
	})
}

func (h *AccommodationHandler) Update() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		residenceID := r.PathValue("residenceId")
		id := r.PathValue("id")

		if residenceID == "" || id == "" {
			utils.BadRequest(w, "residence_id and id are required")
			return
		}

		accommodation, err := h.repo.GetByID(r.Context(), residenceID, id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.NotFound(w, "accommodation not found")
				return
			}
			utils.InternalError(w, "failed to get accommodation")
			return
		}

		var input inputs.UpdateAccommodationInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			utils.BadRequest(w, "invalid body")
			return
		}

		if err := input.Validate(); err != nil {
			utils.WriteValidationError(w, err)
			return
		}

		if input.Type != nil {
			accommodation.Type = *input.Type
		}
		if input.Name != nil {
			accommodation.Name = *input.Name
		}
		if input.Stock != nil {
			accommodation.Stock = *input.Stock
		}
		if input.MaxCapacity != nil {
			accommodation.MaxCapacity = *input.MaxCapacity
		}
		if input.Rooms != nil {
			accommodation.Rooms = input.Rooms
		}
		if input.Bathrooms != nil {
			accommodation.Bathrooms = input.Bathrooms
		}
		if input.Beds != nil {
			accommodation.Beds = input.Beds
		}
		if input.HasWifi != nil {
			accommodation.HasWifi = input.HasWifi
		}
		if input.HasParking != nil {
			accommodation.HasParking = input.HasParking
		}
		if input.HasPool != nil {
			accommodation.HasPool = input.HasPool
		}

		if input.PetFriendly != nil {
			accommodation.PetFriendly = input.PetFriendly
		}
		if input.Surface != nil {
			accommodation.Surface = input.Surface
		}
		if input.HasMountainView != nil {
			accommodation.HasMountainView = input.HasMountainView
		}

		if input.Options != nil {
			if input.Options.HasKitchen != nil {
				accommodation.Options.HasKitchen = input.Options.HasKitchen
			}
			if input.Options.HasDishwasher != nil {
				accommodation.Options.HasDishwasher = input.Options.HasDishwasher
			}
			if input.Options.HasOven != nil {
				accommodation.Options.HasOven = input.Options.HasOven
			}
			if input.Options.HasCoffeeMaker != nil {
				accommodation.Options.HasCoffeeMaker = input.Options.HasCoffeeMaker
			}
			if input.Options.HasTV != nil {
				accommodation.Options.HasTV = input.Options.HasTV
			}
			if input.Options.HasMontainView != nil {
				accommodation.Options.HasMontainView = input.Options.HasMontainView
			}
			if input.Options.HasHeating != nil {
				accommodation.Options.HasHeating = input.Options.HasHeating
			}
			if input.Options.HasBalcony != nil {
				accommodation.Options.HasBalcony = input.Options.HasBalcony
			}
			if input.Options.HasGarden != nil {
				accommodation.Options.HasGarden = input.Options.HasGarden
			}
			if input.Options.HasBreakfast != nil {
				accommodation.Options.HasBreakfast = input.Options.HasBreakfast
			}
			if input.Options.CheckInTime != nil {
				accommodation.Options.CheckInTime = input.Options.CheckInTime
			}
			if input.Options.CheckOutTime != nil {
				accommodation.Options.CheckOutTime = input.Options.CheckOutTime
			}
			if input.Options.HouseRules != nil {
				accommodation.Options.HouseRules = input.Options.HouseRules
			}
		}

		if err := h.repo.Update(r.Context(), accommodation); err != nil {
			utils.InternalError(w, "failed to update accommodation")
			return
		}

		utils.Success(w, responses.NewAccommodationDetail(*accommodation))
	})
}

func (h *AccommodationHandler) Delete() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		residenceID := r.PathValue("residenceId")
		id := r.PathValue("id")

		if residenceID == "" || id == "" {
			utils.BadRequest(w, "residence_id and id are required")
			return
		}

		if !h.checkResidenceExists(r.Context(), w, residenceID) {
			return
		}

		if _, err := h.repo.GetByID(r.Context(), residenceID, id); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.NotFound(w, "accommodation not found")
				return
			}
			utils.InternalError(w, "failed to verify accommodation")
			return
		}

		if err := h.repo.Delete(r.Context(), residenceID, id); err != nil {
			utils.InternalError(w, "failed to delete accommodation")
			return
		}

		utils.NoContent(w)
	})
}
