package service

import (
	"Skilltest_erajaya/internal/model"
	"Skilltest_erajaya/internal/repository"
	"context"
	"errors"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, req *model.CreateProductRequest) error {
	existing, err := s.repo.ExistsByIDOrSKU(ctx, req.ID, req.SKU)
	if err != nil {
		return err
	}

	if existing != nil {
		if existing.ID == req.ID {
			return errors.New("product id already exists")
		}
		if existing.SKU == req.SKU {
			return errors.New("product sku already exists")
		}
	}
	if qty := req.Qty; qty < 0 {
		return errors.New("quantity must be greater than or equal to 0")
	}

	product := &model.Product{
		ID:    req.ID,
		SKU:   req.SKU,
		Name:  req.Name,
		Qty:   req.Qty,
		Price: req.Price,
	}

	return s.repo.Create(ctx, product)
}

func (s *ProductService) GetAll(ctx context.Context) ([]model.Product, error) {
	return s.repo.GetAll(ctx)
}

func (s *ProductService) GetBySKU(ctx context.Context, sku string) (*model.Product, error) {
	return s.repo.GetBySKU(ctx, sku)
}

func (s *ProductService) Update(ctx context.Context, req *model.UpdateProductRequest) error {
	if req.Qty < 0 {
		return errors.New("quantity must be greater than or equal to 0")
	}

	product := &model.Product{
		SKU:   req.SKU,
		Name:  req.Name,
		Qty:   req.Qty,
		Price: req.Price,
	}
	return s.repo.Update(ctx, product)
}

func (s *ProductService) Delete(ctx context.Context, sku string) error {
	return s.repo.Delete(ctx, sku)
}

func (s *ProductService) Purchase(ctx context.Context, sku string, qty int) error {
	if qty <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	return s.repo.purchase(ctx, sku, qty)
}
