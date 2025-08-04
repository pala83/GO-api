package services

import (
	"context"
	"errors"
	"time"

	"github.com/pala83/GO-api/internal/domain"
)

type AppointmentService struct {
	apptRepo domain.AppointmentRepo
	prodRepo domain.ProductRepo
}

func NewAppointmentService(apptRepo domain.AppointmentRepo, prodRepo domain.ProductRepo) *AppointmentService {
	return &AppointmentService{
		apptRepo: apptRepo,
		prodRepo: prodRepo,
	}
}

func (s *AppointmentService) Schedule(ctx context.Context, appt *domain.Appointment) error {
	// 1. Validar que la cita sea en el futuro
	if appt.StartTime.Before(time.Now()) {
		return errors.New("la cita no puede ser en el pasado")
	}
	// 2. Validar que el tiempo de fin sea posterior al inicio
	if !appt.EndTime.After(appt.StartTime) {
		return errors.New("la hora de fin debe ser posterior a la hora de inicio")
	}
	// 3. Evitar solapamientos de turnos
	existingAppts, err := s.apptRepo.List(ctx)
	if err != nil {
		return err
	}

	for _, existing := range existingAppts {
		if s.appointmentsOverlap(appt, &existing) {
			return errors.New("la cita se solapa con otra existente")
		}
	}
	// 4. Validar la existencia de productos
	for i, prod := range appt.Products {
		existingProd, err := s.prodRepo.GetByID(ctx, prod.ID)
		if err != nil {
			if err == domain.ErrNotFound {
				return errors.New("producto no encontrado")
			}
			return err
		}
		if existingProd == nil {
			return errors.New("producto no existe")
		}
		// Actualizar los datos completos del producto
		appt.Products[i] = *existingProd
	}
	// 5. Crear un turno
	return s.apptRepo.Create(ctx, appt)
}

func (s *AppointmentService) GetByID(ctx context.Context, id uint) (*domain.Appointment, error) {
	return s.apptRepo.GetByID(ctx, id)
}

func (s *AppointmentService) ListAll(ctx context.Context) ([]domain.Appointment, error) {
	return s.apptRepo.List(ctx)
}

func (s *AppointmentService) Update(ctx context.Context, id uint, updateAppt *domain.Appointment) error {
	// Verificar que la cita existe
	existing, err := s.apptRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	// Mantener el ID original
	updateAppt.ID = existing.ID
	// Validar los horarios
	if updateAppt.StartTime.Before(time.Now()) {
		return errors.New("la cita no puede ser en el pasado")
	}
	if !updateAppt.EndTime.After(updateAppt.StartTime) {
		return errors.New("la hora de fin debe ser posterior a la hora de inicio")
	}
	// Evitar solapamientos de turnos
	existingAppts, err := s.apptRepo.List(ctx)
	if err != nil {
		return err
	}
	for _, existing := range existingAppts {
		if existing.ID != id && s.appointmentsOverlap(updateAppt, &existing) {
			return errors.New("la cita se solapa con otra existente")
		}
	}
	// Validar la existencia de productos
	for i, prod := range updateAppt.Products {
		existingProd, err := s.prodRepo.GetByID(ctx, prod.ID)
		if err != nil {
			if err == domain.ErrNotFound {
				return errors.New("producto no encontrado")
			}
			return err
		}
		if existingProd == nil {
			return errors.New("producto no existe")
		}
		// Actualizar los datos completos del producto
		updateAppt.Products[i] = *existingProd
	}
	return s.apptRepo.Update(ctx, updateAppt)
}

func (s *AppointmentService) Cancel(ctx context.Context, id uint) error {
	// Verificar que la cita existe
	_, err := s.apptRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	// Cancelar la cita
	return s.apptRepo.Delete(ctx, id)
}

func (s *AppointmentService) GetTotalPrice(ctx context.Context, id uint) (float64, error) {
	appt, err := s.apptRepo.GetByID(ctx, id)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, prod := range appt.Products {
		total += prod.Price
	}
	return total, nil
}

func (s *AppointmentService) appointmentsOverlap(appt1, appt2 *domain.Appointment) bool {
	return appt1.StartTime.Before(appt2.EndTime) && appt2.StartTime.Before(appt1.EndTime)
}
