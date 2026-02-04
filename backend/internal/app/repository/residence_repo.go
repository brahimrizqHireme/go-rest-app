package repository

import (
	"context"
	"errors"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/inputs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ResidenceRepositoryInterface interface {
	Create(ctx context.Context, r *domain.Residence) error
	GetByID(ctx context.Context, id string) (*domain.Residence, error)
	List(ctx context.Context, input *inputs.ListResidencesInput) ([]domain.Residence, int, error)
	Update(ctx context.Context, r *domain.Residence) error
	Delete(ctx context.Context, id string) error
}

type ResidenceRepository struct {
	db *gorm.DB
}

func NewResidenceRepository(db *gorm.DB) ResidenceRepositoryInterface {
	return &ResidenceRepository{db: db}
}

func (r *ResidenceRepository) Create(ctx context.Context, res *domain.Residence) error {
	if res.ID == "" {
		res.ID = uuid.NewString()
	}
	return r.db.WithContext(ctx).Create(res).Error
}

func (r *ResidenceRepository) GetByID(ctx context.Context, id string) (*domain.Residence, error) {
	var res domain.Residence
	err := r.db.WithContext(ctx).
		Preload("Accommodations.Photos").
		First(&res, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &res, nil
}

func (r *ResidenceRepository) List(ctx context.Context, input *inputs.ListResidencesInput) ([]domain.Residence, int, error) {
	var residences []domain.Residence
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Residence{})

	if input.Filters.Type != nil {
		query = query.Joins("JOIN accommodations ON accommodations.residence_id = residences.id").
			Where("accommodations.type = ?", *input.Filters.Type).
			Distinct()
	}

	if input.Filters.Name != nil {
		query = query.Where("residences.name LIKE ?", "%"+*input.Filters.Name+"%")
	}
	if input.Filters.Destination != nil {
		query = query.Where("residences.destination LIKE ?", "%"+*input.Filters.Destination+"%")
	}

	if input.Filters.Description != nil {
		query = query.Where("residences.description LIKE ?", "%"+*input.Filters.Description+"%")
	}

	if input.Filters.MinPrice != nil {
		query = query.Where("residences.price >= ?", *input.Filters.MinPrice)
	}
	if input.Filters.MaxPrice != nil {
		query = query.Where("residences.price <= ?", *input.Filters.MaxPrice)
	}
	if input.Filters.Status != nil {
		query = query.Where("residences.status = ?", *input.Filters.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderClause := input.SortBy + " " + input.SortOrder

	err := query.
		Preload("Accommodations.Photos").
		Order(orderClause).
		Limit(input.Limit()).
		Offset(input.Offset()).
		Find(&residences).Error

	if err != nil {
		return nil, 0, err
	}

	return residences, int(total), nil
}

func (r *ResidenceRepository) Update(ctx context.Context, res *domain.Residence) error {
	return r.db.WithContext(ctx).Save(res).Error
}

func (r *ResidenceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Residence{}, "id = ?", id).Error
}
