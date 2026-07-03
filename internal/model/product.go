package model

type Product struct {
	ID    string  `json:"id"`
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}

type CreateProductRequest struct {
	ID    string  `json:"id" binding:"required"`
	SKU   string  `json:"sku" binding:"required"`
	Name  string  `json:"name" binding:"required"`
	Qty   int     `json:"qty" binding:"gte=0"`
	Price float64 `json:"price" binding:"gt=0"`
}

type UpdateProductRequest struct {
	ID    string  `json:"id" binding:"required"`
	SKU   string  `json:"sku" binding:"required"`
	Name  string  `json:"name" binding:"required"`
	Qty   int     `json:"qty" binding:"gte=0"`
	Price float64 `json:"price" binding:"gt=0"`
}

type DeleteProductRequest struct {
	ID string `json:"id" binding:"required"`
}

type PurchaseRequest struct {
	Qty int `json:"qty" binding:"gt=0"`
}

type PurchaseMessage struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}
