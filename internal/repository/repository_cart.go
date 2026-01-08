package repository

import (
	"context"
	"ecommerce/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CartRepository struct {
	db *pgxpool.Pool
}

func NewCartRepository(db *pgxpool.Pool) *CartRepository {
	return &CartRepository{db: db}
}

func (c *CartRepository) AddToCart(UserID, productID int64, quantity int32) (*models.CartItem, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
	INSERT INTO cart_items(user_id, product_id, quantity)
	VALUES($1, $2, $3)
	ON CONFLICT (user_id, product_id)
	DO UPDATE SET quantity = cart_items.quantity + $3
	RETURNING user_id, product_id, quantity, created_at
	`
	var item models.CartItem

	err := c.db.QueryRow(ctx, query, UserID, productID, quantity).Scan(
		&item.UserID,
		&item.ProductID,
		&item.Quantity,
		&item.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (c *CartRepository) GetCartWithProduct(userID int64) ([]models.CartItemWithProduct, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
	SELECT c.product_id, c.quantity, p.name, p.price
	FROM cart_items c
	INNER JOIN products p ON c.product_id = p.id
	WHERE c.user_id = $1
	`

	rows, err := c.db.Query(ctx, query, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var items []models.CartItemWithProduct

	for rows.Next() {

		var item models.CartItemWithProduct

		err := rows.Scan(
			&item.ProductID,
			&item.Quantity,
			&item.Name,
			&item.Price,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
