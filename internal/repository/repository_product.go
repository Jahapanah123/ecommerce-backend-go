package repository

import (
	"context"
	"ecommerce/internal/models"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (p *ProductRepository) CreateProduct(name string, price float64, stock int) (*models.Product, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
	INSERT INTO products(name, price, stock)
	VALUES ($1, $2, $3)
	RETURNING id, name , price, stock, created_at, updated_at
	`
	var product models.Product

	err := p.db.QueryRow(ctx, query, name, price, stock).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Stock,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (p *ProductRepository) GetAllProducts() ([]models.Product, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
	SELECT id, name, price, stock, created_at, updated_at
	FROM products
	ORDER BY created_at DESC;
	`

	rows, err := p.db.Query(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []models.Product

	for rows.Next() {
		var singleProduct models.Product

		err = rows.Scan(
			&singleProduct.ID,
			&singleProduct.Name,
			&singleProduct.Price,
			&singleProduct.Stock,
			&singleProduct.CreatedAt,
			&singleProduct.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, singleProduct)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func (p *ProductRepository) GetProductByID(id int) (*models.Product, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		SELECT id, name, price, stock, created_at, updated_at
		FROM products
		WHERE id = $1
	`
	var product models.Product

	err := p.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Stock,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("No Product Found")
		}
		return nil, err
	}
	return &product, nil
}

func (p *ProductRepository) UpdateProduct(id int, name string, price float64, stock int) (*models.Product, error) {

	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
		UPDATE products
	SET name = $1, price = $2, stock = $3, updated_at = CURRENT_TIMESTAMP
	WHERE id = $4
	RETURNING id, name, price, stock, created_at, updated_at
	`
	var product models.Product
	err := p.db.QueryRow(ctx, query, name, price, stock, id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Stock,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("No product found")
		}
		return nil, err
	}
	return &product, nil
}

func (p *ProductRepository) DeleteProduct(id int) error {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
	DELETE FROM products
	WHERE id = $1
	`
	result, err := p.db.Exec(ctx, query, id) // Exec does not return pgx.ErrNoRows.

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("No product found")
	}
	return nil
}
