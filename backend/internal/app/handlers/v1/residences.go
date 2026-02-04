package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/inputs"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/repository"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/responses"
	"github.com/brahimrizqHireme/go-rest-api/internal/utils"
	"gorm.io/gorm"
)

type ResidenceHandler struct {
	repo repository.ResidenceRepositoryInterface
}

func NewResidenceHandler(db *gorm.DB) *ResidenceHandler {
	return &ResidenceHandler{
		repo: repository.NewResidenceRepository(db),
	}
}

func (h *ResidenceHandler) Create() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input inputs.CreateResidenceInput

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			utils.BadRequest(w, "invalid body")
			return
		}

		if err := input.Validate(); err != nil {
			utils.WriteValidationError(w, err)
			return
		}

		residence := &domain.Residence{
			Name:        input.Name,
			Destination: input.Destination,
			Description: input.Description,
			Popularity:  input.Popularity,
			Price:       input.Price,
			PromoPrice:  input.PromoPrice,
		}

		if err := h.repo.Create(r.Context(), residence); err != nil {
			utils.BadRequest(w, "failed to create residence")
			return
		}

		utils.Created(w, responses.NewResidenceDetail(*residence))
	})
}

func (h *ResidenceHandler) GetByID() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			utils.BadRequest(w, "id is required")
			return
		}

		residence, err := h.repo.GetByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.NotFound(w, "residence not found")
				return
			}
			utils.InternalError(w, "failed to get residence")
			return
		}

		utils.Success(w, responses.NewResidenceDetail(*residence))
	})
}

func (h *ResidenceHandler) List() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		input := inputs.NewListResidencesInput(r)

		residences, total, err := h.repo.List(r.Context(), input)
		if err != nil {
			utils.InternalError(w, "failed to list residences")
			return
		}

		response := utils.NewPaginatedResponse(responses.NewResidenceList(residences), input.Page, input.PerPage, total)
		utils.Success(w, response)
	})
}

func (h *ResidenceHandler) Update() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			utils.BadRequest(w, "id is required")
			return
		}

		residence, err := h.repo.GetByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.NotFound(w, "residence not found")
				return
			}
			utils.InternalError(w, "failed to get residence")
			return
		}

		var input inputs.UpdateResidenceInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			utils.BadRequest(w, "invalid body")
			return
		}

		if err := input.Validate(); err != nil {
			utils.WriteValidationError(w, err)
			return
		}

		if input.Name != nil {
			residence.Name = *input.Name
		}
		if input.Destination != nil {
			residence.Destination = *input.Destination
		}
		if input.Description != nil {
			residence.Description = *input.Description
		}

		if input.Popularity != nil {
			residence.Popularity = *input.Popularity
		}
		if input.Price != nil {
			residence.Price = *input.Price
		}
		if input.PromoPrice != nil {
			residence.PromoPrice = input.PromoPrice
		}
		if input.Status != nil {
			residence.Status = *input.Status
		}

		if err := h.repo.Update(r.Context(), residence); err != nil {
			utils.InternalError(w, "failed to update residence")
			return
		}

		utils.Success(w, responses.NewResidenceDetail(*residence))
	})
}

func (h *ResidenceHandler) Delete() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			utils.BadRequest(w, "id is required")
			return
		}

		if _, err := h.repo.GetByID(r.Context(), id); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.NotFound(w, "residence not found")
				return
			}
			utils.InternalError(w, "failed to verify residence")
			return
		}

		if err := h.repo.Delete(r.Context(), id); err != nil {
			utils.InternalError(w, "failed to delete residence")
			return
		}

		utils.NoContent(w)
	})
}
