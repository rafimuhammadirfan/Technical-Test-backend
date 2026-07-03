package service

import (
	"Skilltest_erajaya/internal/messaging"
	"Skilltest_erajaya/internal/model"
	"Skilltest_erajaya/internal/repository"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type ProductService struct {
	productrepo *repository.ProductRepository
	redisRepo   *repository.RedisRepository
	mqClient    *messaging.ActiveMQClient
}

func NewProductService(
	productrepo *repository.ProductRepository,
	redisRepo *repository.RedisRepository,
	mqClient *messaging.ActiveMQClient,
) *ProductService {
	return &ProductService{
		productrepo: productrepo,
		redisRepo:   redisRepo,
		mqClient:    mqClient,
	}
}

func (s *ProductService) Create(ctx context.Context, req *model.CreateProductRequest) error {
	existing, err := s.productrepo.ExistsByIDOrSKU(ctx, req.ID, req.SKU)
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

	err = s.productrepo.Create(ctx, product)
	if err != nil {
		return err
	}
	_ = s.redisRepo.SetStock(ctx, product.SKU, product.Qty)
	return nil
}

func (s *ProductService) GetAll(ctx context.Context) ([]model.Product, error) {
	return s.productrepo.GetAll(ctx)
}

func (s *ProductService) GetBySKU(ctx context.Context, sku string) (*model.Product, error) {
	return s.productrepo.GetBySKU(ctx, sku)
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

	err := s.productrepo.Update(ctx, product)
	if err != nil {
		return err
	}
	_ = s.redisRepo.SetStock(ctx, product.SKU, product.Qty)
	return nil
}

func (s *ProductService) Delete(ctx context.Context, sku string) error {
	err := s.productrepo.Delete(ctx, sku)
	if err != nil {
		return err
	}

	_ = s.redisRepo.DeleteStock(ctx, sku)
	return nil
}

func (s *ProductService) SyncStockToRedis(ctx context.Context) error {
	products, err := s.productrepo.GetStock(ctx)
	if err != nil {
		return err
	}
	for _, product := range products {
		err := s.redisRepo.SetStock(ctx, product.SKU, product.Qty)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *ProductService) Purchase(ctx context.Context, sku string, qty int) error {
	slog.InfoContext(ctx, "[Purchase Service] Received request", slog.String("sku", sku), slog.Int("qty", qty))
	stock, err := s.redisRepo.GetStock(ctx, sku)
	if err != nil {
		slog.ErrorContext(ctx, "[Purchase Service] Error getting stock from Redis", slog.String("sku", sku), slog.Any("error", err))
		return err
	}
	slog.InfoContext(ctx, "[Purchase Service] Current stock in Redis", slog.String("sku", sku), slog.Int("stock", stock))

	if stock < qty {
		slog.WarnContext(ctx, "[Purchase Service] Insufficient stock in Redis", slog.String("sku", sku), slog.Int("requested", qty), slog.Int("available", stock))
		return errors.New("stock habis")
	}

	newStock, err := s.redisRepo.DecreaseStock(ctx, sku, qty)
	if err != nil {
		slog.ErrorContext(ctx, "[Purchase Service] Error decreasing stock in Redis", slog.String("sku", sku), slog.Any("error", err))
		return err
	}
	slog.InfoContext(ctx, "[Purchase Service] Decreased stock in Redis", slog.String("sku", sku), slog.Int("remaining", newStock))

	if newStock < 0 {
		slog.WarnContext(ctx, "[Purchase Service] Stock fell below 0 (negative). Rolling back...", slog.String("sku", sku))
		_ = s.redisRepo.RestoreStock(ctx, sku, qty)
		return errors.New("stock habis")
	}

	slog.InfoContext(ctx, "[Purchase Service] Publishing purchase message to ActiveMQ", slog.String("sku", sku), slog.Int("qty", qty))
	err = s.mqClient.PublishPurchase(ctx, sku, qty)
	if err != nil {
		slog.ErrorContext(ctx, "[Purchase Service] Failed to send message to ActiveMQ. Rolling back Redis stock.", slog.String("sku", sku), slog.Any("error", err))
		_ = s.redisRepo.RestoreStock(ctx, sku, qty)
		return fmt.Errorf("failed to queue purchase message: %w", err)
	}

	slog.InfoContext(ctx, "[Purchase Service] Purchase request successfully queued", slog.String("sku", sku))
	return nil
}

func (s *ProductService) HandlePurchaseMessage(ctx context.Context, sku string, qty int) error {
	slog.InfoContext(ctx, "[ProductService] Background worker reducing database stock", slog.String("sku", sku), slog.Int("qty", qty))

	err := s.productrepo.Purchase(ctx, sku, qty)
	if err != nil {
		slog.ErrorContext(ctx, "[ProductService] ERROR reducing stock in database. Rolling back Redis reservation.", slog.Any("error", err))
		// Rollback Redis stock change if DB decrement fails (e.g. database error or out of sync)
		_ = s.redisRepo.RestoreStock(ctx, sku, qty)
		return err
	}

	slog.InfoContext(ctx, "[ProductService] Successfully reduced database stock", slog.String("sku", sku), slog.Int("qty", qty))
	return nil
}

// StartConsumer starts listening to ActiveMQ queue
func (s *ProductService) StartConsumer(ctx context.Context) {
	s.mqClient.StartConsumer(ctx, s.HandlePurchaseMessage)
}
