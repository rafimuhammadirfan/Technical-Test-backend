package router

import (
	"Skilltest_erajaya/internal/config"
	"Skilltest_erajaya/internal/handler"
	"Skilltest_erajaya/internal/messaging"
	"Skilltest_erajaya/internal/repository"
	"Skilltest_erajaya/internal/service"
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {
	// Initialize ActiveMQ client
	mqClient, err := messaging.NewActiveMQClient(cfg)
	if err != nil {
		log.Fatalf("failed to connect to ActiveMQ: %v", err)
	}

	productRepo := repository.NewProductRepository(db)
	redisRepo := repository.NewRedisRepository(cfg.NewRedisClient())
	productService := service.NewProductService(productRepo, redisRepo, mqClient)

	// Sync stock from database to Redis on startup
	if err := productService.SyncStockToRedis(context.Background()); err != nil {
		log.Fatal(err)
	}

	// Start ActiveMQ background consumer
	productService.StartConsumer(context.Background())

	productHandler := handler.NewProductHandler(productService)

	// Initialize router
	r := gin.Default()
	routes := r.Group("/products")
	{
		routes.POST("/", productHandler.Create)
		routes.GET("/", productHandler.GetAll)
		routes.GET("/:sku", productHandler.GetBySKU)
		routes.PUT("/:sku", productHandler.Update)
		routes.DELETE("/:sku", productHandler.Delete)
		routes.POST("/:sku/purchase", productHandler.Purchase)
	}

	return r
}
