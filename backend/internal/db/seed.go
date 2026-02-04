package db

import (
	"encoding/json"
	"log"

	"github.com/brahimrizqHireme/go-rest-api/data"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	if err := seedResidences(db); err != nil {
		return err
	}

	if err := seedAccommodations(db); err != nil {
		return err
	}

	if err := seedPhotos(db); err != nil {
		return err
	}

	return nil
}

func seedResidences(db *gorm.DB) error {
	var count int64
	db.Model(&domain.Residence{}).Count(&count)
	if count > 0 {
		log.Println("Residences table already has data, skipping seed")
		return nil
	}

	fileData, err := data.SeedFiles.ReadFile("seeds/residences.json")
	if err != nil {
		return err
	}

	var residences []domain.Residence
	if err := json.Unmarshal(fileData, &residences); err != nil {
		return err
	}

	if err := db.Create(&residences).Error; err != nil {
		return err
	}

	log.Printf("Seeded %d residences", len(residences))
	return nil
}

func seedAccommodations(db *gorm.DB) error {
	var count int64
	db.Model(&domain.Accommodation{}).Count(&count)
	if count > 0 {
		log.Println("Accommodations table already has data, skipping seed")
		return nil
	}

	fileData, err := data.SeedFiles.ReadFile("seeds/accommodations.json")
	if err != nil {
		return err
	}

	var accommodations []domain.Accommodation
	if err := json.Unmarshal(fileData, &accommodations); err != nil {
		return err
	}

	if err := db.Create(&accommodations).Error; err != nil {
		return err
	}

	log.Printf("Seeded %d accommodations", len(accommodations))
	return nil
}

type photoSeed struct {
	ID              string `json:"id"`
	AccommodationID string `json:"accommodation_id"`
	URL             string `json:"url"`
}

func seedPhotos(db *gorm.DB) error {
	var count int64
	db.Model(&domain.Photo{}).Count(&count)
	if count > 0 {
		log.Println("Photos table already has data, skipping seed")
		return nil
	}

	fileData, err := data.SeedFiles.ReadFile("seeds/photos.json")
	if err != nil {
		return err
	}

	var seedData []photoSeed
	if err := json.Unmarshal(fileData, &seedData); err != nil {
		return err
	}

	photos := make([]domain.Photo, len(seedData))
	for i, s := range seedData {
		photos[i] = domain.Photo{
			ID:              s.ID,
			AccommodationID: s.AccommodationID,
			URL:             s.URL,
		}
	}

	if err := db.Create(&photos).Error; err != nil {
		return err
	}

	log.Printf("Seeded %d photos", len(photos))
	return nil
}
