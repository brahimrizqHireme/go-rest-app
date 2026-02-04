package app

import (
	"net/http"

	v1 "github.com/brahimrizqHireme/go-rest-api/internal/app/handlers/v1"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /api/v1/health", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("up"))
	}))

	// Residences
	residenceHandler := v1.NewResidenceHandler(db)
	mux.Handle("POST /api/v1/residences", residenceHandler.Create())
	mux.Handle("GET /api/v1/residences", residenceHandler.List())
	mux.Handle("GET /api/v1/residences/{id}", residenceHandler.GetByID())
	mux.Handle("PATCH /api/v1/residences/{id}", residenceHandler.Update())
	mux.Handle("DELETE /api/v1/residences/{id}", residenceHandler.Delete())

	// Accommodations
	accommodationHandler := v1.NewAccommodationHandler(db)
	mux.Handle("POST /api/v1/residences/{residenceId}/accommodations", accommodationHandler.Create())
	mux.Handle("GET /api/v1/residences/{residenceId}/accommodations", accommodationHandler.List())
	mux.Handle("GET /api/v1/residences/{residenceId}/accommodations/{id}", accommodationHandler.GetByID())
	mux.Handle("PATCH /api/v1/residences/{residenceId}/accommodations/{id}", accommodationHandler.Update())
	mux.Handle("DELETE /api/v1/residences/{residenceId}/accommodations/{id}", accommodationHandler.Delete())

	return Chain(
		mux,
		Recover,
		Logger,
	)
}
