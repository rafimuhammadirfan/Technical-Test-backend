package router

import (
	"Skilltest_erajaya/internal/config"
	"Skilltest_erajaya/internal/handler"
	"Skilltest_erajaya/internal/logger"
	"Skilltest_erajaya/internal/messaging"
	"Skilltest_erajaya/internal/middleware"
	"Skilltest_erajaya/internal/repository"
	"Skilltest_erajaya/internal/service"
	"context"
	"fmt"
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
	r := gin.New()
	r.Use(middleware.TraceMiddleware())
	
	// Custom Gin logger formatter to include trace ID
	r.Use(gin.LoggerWithFormatter(func(params gin.LogFormatterParams) string {
		traceID := ""
		if tid, exists := params.Keys[string(logger.TraceIDKey)]; exists {
			traceID = tid.(string)
		}
		return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %-7s %#v | trace_id: %s\n",
			params.TimeStamp.Format("2006/01/02 - 15:04:05"),
			params.StatusCode,
			params.Latency,
			params.ClientIP,
			params.Method,
			params.Path,
			traceID,
		)
	}))
	
	r.Use(gin.Recovery())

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
