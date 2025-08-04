package services

import (
	"context"
	"errors"

	"github.com/pala83/GO-api/internal/domain"
)

type ProductService struct {
	prodRepo domain.ProductRepo
}

func NewProductService(p domain.ProductRepo) *ProductService {
	return &ProductService{
		prodRepo: p,
	}
}

func (s *ProductService) Create(ctx context.Context, prod *domain.Product) error {
	// 1. Validar que el producto tenga un nombre
	if prod.Name == "" {
		return errors.New("el nombre del producto es obligatorio")
	}
	// 2. Validar que el precio sea positivo
	if prod.Price <= 0 {
		return errors.New("el precio del producto debe ser positivo")
	}
	// 3. Verificar que no exista un producto con el mismo nombre
	existing, err := s.prodRepo.List(ctx)
	if err != nil {
		return err
	}
	for _, existingProd := range existing {
		if existingProd.Name == prod.Name {
			return errors.New("ya existe un producto con este nombre")
		}
	}
	// 4. Crear el producto
	return s.prodRepo.Create(ctx, prod)
}

func (s *ProductService) GetByID(ctx context.Context, id uint) (*domain.Product, error) {
	return s.prodRepo.GetByID(ctx, id)
}

func (s *ProductService) ListAll(ctx context.Context) ([]domain.Product, error) {
	return s.prodRepo.List(ctx)
}

func (s *ProductService) Update(ctx context.Context, id uint, updateProd *domain.Product) error {
	// 1. Validar que el producto tenga un nombre
	if updateProd.Name == "" {
		return errors.New("el nombre del producto es obligatorio")
	}
	// 2. Validar que el precio sea positivo
	if updateProd.Price <= 0 {
		return errors.New("el precio del producto debe ser positivo")
	}
	// 3. Verificar que el producto no exista
	existing, err := s.prodRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	// 4. Verificar que no exista otro producto con el mismo nombre
	allProducts, err := s.prodRepo.List(ctx)
	if err != nil {
		return err
	}
	for _, p := range allProducts {
		if p.Name == updateProd.Name && p.ID != existing.ID {
			return errors.New("ya existe otro producto con el mismo nombre")
		}
	}
	// 5. Mantener el ID original
	updateProd.ID = existing.ID

	return s.prodRepo.Update(ctx, updateProd)
}

func (s *ProductService) Delete(ctx context.Context, id uint) error {
	// 1. Verificar que el producto existe
	_, err := s.prodRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	// 2. Eliminar el producto
	return s.prodRepo.Delete(ctx, id)
}
