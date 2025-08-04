package repository

import (
	"context"

	"github.com/pala83/GO-api/internal/domain"
	"gorm.io/gorm"
)

type GoAppointmentRepo struct {
	db *gorm.DB
}

func NewGoAppointmentRepo(db *gorm.DB) domain.AppointmentRepo {
	return &GoAppointmentRepo{db: db}
}

func (r *GoAppointmentRepo) Create(ctx context.Context, appt *domain.Appointment) error {
	return r.db.WithContext(ctx).Create(appt).Error
}

func (r *GoAppointmentRepo) GetByID(ctx context.Context, id uint) (*domain.Appointment, error) {
	var appt domain.Appointment
	if err := r.db.WithContext(ctx).Preload("Products").First(&appt, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &appt, nil
}

func (r *GoAppointmentRepo) List(ctx context.Context) ([]domain.Appointment, error) {
	var appts []domain.Appointment
	if err := r.db.WithContext(ctx).Preload("Products").Find(&appts).Error; err != nil {
		return nil, err
	}
	return appts, nil
}

func (r *GoAppointmentRepo) Update(ctx context.Context, appt *domain.Appointment) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(appt).Error
}

func (r *GoAppointmentRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Appointment{}, id).Error
}
