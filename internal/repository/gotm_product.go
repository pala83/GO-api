package repository

import (
	"context"

	"github.com/pala83/GO-api/internal/domain"
	"gorm.io/gorm"
)

type GoProductRepo struct {
	db *gorm.DB
}

func NewGoProductRepo(db *gorm.DB) domain.ProductRepo {
	return &GoProductRepo{db: db}
}

func (r *GoProductRepo) Create(ctx context.Context, appt *domain.Product) error {
	return r.db.WithContext(ctx).Create(appt).Error
}

func (r *GoProductRepo) GetByID(ctx context.Context, id uint) (*domain.Product, error) {
	var appt domain.Product
	if err := r.db.WithContext(ctx).Preload("Products").First(&appt, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &appt, nil
}

func (r *GoProductRepo) List(ctx context.Context) ([]domain.Product, error) {
	var appts []domain.Product
	if err := r.db.WithContext(ctx).Preload("Products").Find(&appts).Error; err != nil {
		return nil, err
	}
	return appts, nil
}

func (r *GoProductRepo) Update(ctx context.Context, appt *domain.Product) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(appt).Error
}

func (r *GoProductRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Product{}, id).Error
}
