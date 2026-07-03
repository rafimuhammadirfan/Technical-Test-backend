package repository

import (
	"context"
	"errors"

	"Skilltest_erajaya/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, product *model.Product) error {
	query := "INSERT INTO products (id, sku, name, qty, price) VALUES ($1, $2, $3, $4, $5)"
	_, err := r.db.Exec(ctx, query, product.ID, product.SKU, product.Name, product.Qty, product.Price)
	return err
}

func (r *ProductRepository) GetAll(ctx context.Context) ([]model.Product, error) {
	query := "SELECT * FROM products"
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var product model.Product
		err := rows.Scan(&product.ID, &product.SKU, &product.Name, &product.Qty, &product.Price)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil

}

func (r *ProductRepository) GetBySKU(ctx context.Context, sku string) (*model.Product, error) {
	query := "SELECT * FROM products WHERE sku = $1"
	var product model.Product
	err := r.db.QueryRow(ctx, query, sku).Scan(&product.SKU, &product.Name, &product.Qty, &product.Price)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *model.Product) error {
	query := "UPDATE products SET name = $1, qty = $2, price = $3 WHERE sku = $4"
	_, err := r.db.Exec(ctx, query, product.Name, product.Qty, product.Price, product.SKU)
	return err
}

func (r *ProductRepository) Delete(ctx context.Context, sku string) error {
	query := "DELETE FROM products WHERE sku = $1"
	_, err := r.db.Exec(ctx, query, sku)
	return err
}

func (r *ProductRepository) ExistsByIDOrSKU(ctx context.Context, id string, sku string) (*model.Product, error) {
	var product model.Product

	err := r.db.QueryRow(ctx, `
		SELECT id, sku
		FROM products
		WHERE id = $1 OR sku = $2
	`, id, sku).Scan(&product.ID, &product.SKU)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepository) Purchase(ctx context.Context, sku string, qty int) error {
	query := "UPDATE products SET qty = qty - $1 WHERE sku = $2 AND qty >= $1"
	result, err := r.db.Exec(ctx, query, qty, sku)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("insufficient quantity")
	}
	return nil
}

func (r *ProductRepository) GetStock(ctx context.Context) ([]model.Product, error) {
	query := "SELECT sku, qty FROM products"
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var product model.Product
		err := rows.Scan(&product.SKU, &product.Qty)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}
