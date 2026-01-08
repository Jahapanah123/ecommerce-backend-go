package models

import "time"

type CartItem struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	ProductID int64     `db:"product_id"`
	Quantity  int32     `db:"quantity"`
	CreatedAt time.Time `db:"created_at"`
}

type CartItemWithProduct struct {
	ProductID int64   `db:"product_id"`
	Quantity  int32   `db:"quantity"`
	Name      string  `db:"name"`
	Price     float64 `db:"price"`
}
