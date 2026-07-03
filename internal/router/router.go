package router

import (
	"Skilltest_erajaya/internal/config"
	"Skilltest_erajaya/internal/handler"
	"Skilltest_erajaya/internal/repository"
	"Skilltest_erajaya/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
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
	}

	return r
}
