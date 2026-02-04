package repository

import (
	"context"
	"errors"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/inputs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccommodationRepositoryInterface interface {
	Create(ctx context.Context, a *domain.Accommodation) error
	GetByID(ctx context.Context, residenceID, id string) (*domain.Accommodation, error)
	List(ctx context.Context, residenceID string, input *inputs.ListAccommodationsInput) ([]domain.Accommodation, int, error)
	Update(ctx context.Context, a *domain.Accommodation) error
	Delete(ctx context.Context, residenceID, id string) error
}

type AccommodationRepository struct {
	db *gorm.DB
}

func NewAccommodationRepository(db *gorm.DB) AccommodationRepositoryInterface {
	return &AccommodationRepository{db: db}
}

func (r *AccommodationRepository) Create(ctx context.Context, a *domain.Accommodation) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	for i := range a.Photos {
		if a.Photos[i].ID == "" {
			a.Photos[i].ID = uuid.NewString()
		}
	}
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *AccommodationRepository) GetByID(ctx context.Context, residenceID, id string) (*domain.Accommodation, error) {
	var accommodation domain.Accommodation
	err := r.db.WithContext(ctx).
		Preload("Photos").
		Where("id = ? AND residence_id = ?", id, residenceID).
		First(&accommodation).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &accommodation, nil
}

func (r *AccommodationRepository) List(
	ctx context.Context,
	residenceID string,
	input *inputs.ListAccommodationsInput,
) ([]domain.Accommodation, int, error) {
	var accommodations []domain.Accommodation
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Accommodation{}).Where("residence_id = ?", residenceID)

	query.Statement.Order("max_capacity DESC")

	if input.Filters.Type != nil {
		query = query.Where("type = ?", *input.Filters.Type)
	}
	if input.Filters.MinRooms != nil {
		query = query.Where("rooms >= ?", *input.Filters.MinRooms)
	}
	if input.Filters.MaxRooms != nil {
		query = query.Where("rooms <= ?", *input.Filters.MaxRooms)
	}
	if input.Filters.MinBeds != nil {
		query = query.Where("beds >= ?", *input.Filters.MinBeds)
	}
	if input.Filters.MaxBeds != nil {
		query = query.Where("beds <= ?", *input.Filters.MaxBeds)
	}
	if input.Filters.MinCapacity != nil {
		query = query.Where("max_capacity >= ?", *input.Filters.MinCapacity)
	}
	if input.Filters.MaxCapacity != nil {
		query = query.Where("max_capacity <= ?", *input.Filters.MaxCapacity)
	}
	if input.Filters.HasWifi != nil {
		query = query.Where("has_wifi = ?", *input.Filters.HasWifi)
	}
	if input.Filters.HasParking != nil {
		query = query.Where("has_parking = ?", *input.Filters.HasParking)
	}
	if input.Filters.HasPool != nil {
		query = query.Where("has_pool = ?", *input.Filters.HasPool)
	}

	if input.Filters.PetFriendly != nil {
		query = query.Where("pet_friendly = ?", *input.Filters.PetFriendly)
	}
	if input.Filters.HasMountainView != nil {
		query = query.Where("has_mountain_view = ?", *input.Filters.HasMountainView)
	}
	if input.Filters.MinSurface != nil {
		query = query.Where("surface >= ?", *input.Filters.MinSurface)
	}
	if input.Filters.MaxSurface != nil {
		query = query.Where("surface <= ?", *input.Filters.MaxSurface)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Preload("Photos").
		Order("created_at DESC").
		Limit(input.Limit()).
		Offset(input.Offset()).
		Find(&accommodations).Error

	if err != nil {
		return nil, 0, err
	}

	return accommodations, int(total), nil
}

func (r *AccommodationRepository) Update(ctx context.Context, a *domain.Accommodation) error {
	return r.db.WithContext(ctx).Save(a).Error
}

func (r *AccommodationRepository) Delete(ctx context.Context, residenceID, id string) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND residence_id = ?", id, residenceID).
		Delete(&domain.Accommodation{}).Error
}
