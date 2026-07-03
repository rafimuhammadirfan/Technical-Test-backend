package service

import (
	"Skilltest_erajaya/internal/messaging"
	"Skilltest_erajaya/internal/model"
	"Skilltest_erajaya/internal/repository"
	"context"
	"errors"
	"fmt"
	"log"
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
	log.Printf("[Purchase Service] Received request for SKU: %s, Qty: %d", sku, qty)
	stock, err := s.redisRepo.GetStock(ctx, sku)
	if err != nil {
		log.Printf("[Purchase Service] Error getting stock from Redis for SKU %s: %v", sku, err)
		return err
	}
	log.Printf("[Purchase Service] Current stock in Redis for SKU %s: %d", sku, stock)

	if stock < qty {
		log.Printf("[Purchase Service] Insufficient stock in Redis for SKU %s: requested %d, available %d", sku, qty, stock)
		return errors.New("stock habis")
	}

	newStock, err := s.redisRepo.DecreaseStock(ctx, sku, qty)
	if err != nil {
		log.Printf("[Purchase Service] Error decreasing stock in Redis for SKU %s: %v", sku, err)
		return err
	}
	log.Printf("[Purchase Service] Decreased stock in Redis for SKU %s. Remaining: %d", sku, newStock)

	if newStock < 0 {
		log.Printf("[Purchase Service] Stock fell below 0 (negative) for SKU %s. Rolling back...", sku)
		_ = s.redisRepo.RestoreStock(ctx, sku, qty)
		return errors.New("stock habis")
	}

	log.Printf("[Purchase Service] Publishing purchase message to ActiveMQ for SKU: %s, Qty: %d", sku, qty)
	err = s.mqClient.PublishPurchase(sku, qty)
	if err != nil {
		log.Printf("[Purchase Service] Failed to send message to ActiveMQ for SKU %s: %v. Rolling back Redis stock.", sku, err)
		_ = s.redisRepo.RestoreStock(ctx, sku, qty)
		return fmt.Errorf("failed to queue purchase message: %w", err)
	}

	log.Printf("[Purchase Service] Purchase request successfully queued for SKU: %s", sku)
	return nil
}

func (s *ProductService) HandlePurchaseMessage(sku string, qty int) error {
	ctx := context.Background()
	log.Printf("[ProductService] Background worker reducing database stock for SKU=%s, Qty=%d", sku, qty)

	err := s.productrepo.Purchase(ctx, sku, qty)
	if err != nil {
		log.Printf("[ProductService] ERROR reducing stock in database: %v. Rolling back Redis reservation.", err)
		// Rollback Redis stock change if DB decrement fails (e.g. database error or out of sync)
		_ = s.redisRepo.RestoreStock(ctx, sku, qty)
		return err
	}

	log.Printf("[ProductService] Successfully reduced database stock for SKU=%s, Qty=%d", sku, qty)
	return nil
}

// StartConsumer starts listening to ActiveMQ queue
func (s *ProductService) StartConsumer(ctx context.Context) {
	s.mqClient.StartConsumer(ctx, s.HandlePurchaseMessage)
}
